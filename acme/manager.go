package acme

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/18110512616/mdns/config"
	"github.com/18110512616/mdns/thirdlib/gdylib/fileutils"
	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/certificate"
	"github.com/go-acme/lego/v4/lego"
	"github.com/go-acme/lego/v4/providers/dns/cloudflare"
	"github.com/go-acme/lego/v4/registration"
)

const (
	defaultRenewDays = 30               // 默认到期前 30 天续签
	maxRenewDays     = 90               // 提前续签天数上限
	checkPeriod      = 5 * time.Minute  // 调度粒度
	checkAfterOK     = 6 * time.Hour    // 正常巡检间隔
	retryAfterFail   = 30 * time.Minute // 失败重试间隔
	firstCheckDelay  = 20 * time.Second // 启动后等待网络就绪
	certFile         = "cert.pem"
	keyFile          = "key.pem"
)

// Manager ACME 证书任务管理器
type Manager struct {
	root string
	stop chan struct{}
	mu   sync.Mutex
	busy map[string]bool
	next map[string]time.Time // 每个任务的下次巡检时间
}

var defaultManager *Manager

// SetDefault 设置全局默认管理器
func SetDefault(m *Manager) { defaultManager = m }

// Default 返回全局默认管理器
func Default() *Manager { return defaultManager }

// NewManager 创建管理器；root 为证书/账户落盘根目录
func NewManager(root string) *Manager {
	return &Manager{
		root: root,
		stop: make(chan struct{}),
		busy: make(map[string]bool),
		next: make(map[string]time.Time),
	}
}

// Start 启动后台巡检与续签协程
func (m *Manager) Start() {
	go m.loop()
}

func (m *Manager) loop() {
	select {
	case <-time.After(firstCheckDelay):
	case <-m.stop:
		return
	}
	m.reconcile()

	ticker := time.NewTicker(checkPeriod)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			m.reconcile()
		case <-m.stop:
			return
		}
	}
}

// Stop 停止后台协程
func (m *Manager) Stop() {
	defer func() { _ = recover() }()
	close(m.stop)
}

// IssueNow 立即为指定任务申请/续签证书（手动触发）
func (m *Manager) IssueNow(certKey string) {
	list := config.GetACMEList()
	for i := range list {
		task := &list[i]
		if task.CertKey != certKey {
			continue
		}
		if err := config.CheckACMECertAvalid(task); err != nil {
			m.markStatus(task, "失败", err.Error())
			return
		}
		if m.tryLock(task.CertKey) {
			go func(t *config.ACMECert) {
				defer m.unlock(t.CertKey)
				m.handle(t, true)
			}(task)
		}
		return
	}
}

func (m *Manager) reconcile() {
	list := config.GetACMEList()
	now := time.Now()
	for i := range list {
		task := &list[i]
		if !task.Enable {
			continue
		}
		if err := config.CheckACMECertAvalid(task); err != nil {
			m.markStatus(task, "失败", err.Error())
			continue
		}
		if due, ok := m.nextDue(task.CertKey); ok && now.Before(due) {
			continue
		}
		if m.tryLock(task.CertKey) {
			go func(t *config.ACMECert) {
				defer m.unlock(t.CertKey)
				m.handle(t, false)
			}(task)
		}
	}
}

// handle 执行一次检查/续签，并按结果安排下次巡检
func (m *Manager) handle(task *config.ACMECert, manual bool) {
	renewed, err := m.ensureCert(task)
	if err != nil {
		log.Printf("证书[%s] 处理失败:%s，%s后重试", displayName(task), err.Error(), retryAfterFail)
		m.setNext(task.CertKey, retryAfterFail)
		m.markStatus(task, "失败", err.Error())
		return
	}
	if renewed {
		log.Printf("证书[%s] 签发/续签成功", displayName(task))
	} else if manual {
		log.Printf("证书[%s] 当前无需续签", displayName(task))
	}
	m.setNext(task.CertKey, checkAfterOK)
}

func (m *Manager) tryLock(key string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.busy[key] {
		return false
	}
	m.busy[key] = true
	return true
}

func (m *Manager) unlock(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.busy, key)
}

func (m *Manager) nextDue(key string) (time.Time, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.next[key]
	return t, ok
}

// setNext 记录下次巡检时间，并回写到配置供前端展示
func (m *Manager) setNext(key string, after time.Duration) {
	next := time.Now().Add(after)
	m.mu.Lock()
	m.next[key] = next
	m.mu.Unlock()

	list := config.GetACMEList()
	for i := range list {
		if list[i].CertKey != key {
			continue
		}
		cp := list[i]
		cp.NextCheck = next.Format("2006-01-02 15:04:05")
		_ = config.UpdateACMECert(&cp)
		return
	}
}

// ensureCert 按现有证书剩余有效期决定巡检、续签或首次签发
// 返回 true 表示本次发生了签发/续签
func (m *Manager) ensureCert(task *config.ACMECert) (bool, error) {
	dir := filepath.Join(m.root, task.CertKey)
	certPath := filepath.Join(dir, certFile)
	keyPath := filepath.Join(dir, keyFile)

	renewDays := task.RenewDays
	if renewDays <= 0 {
		renewDays = defaultRenewDays
	}
	if renewDays > maxRenewDays {
		renewDays = maxRenewDays
	}
	renewBefore := time.Duration(renewDays) * 24 * time.Hour

	notAfter, hasCert := readCertNotAfter(certPath)
	now := time.Now()

	// 证书仍然够用：只刷新状态，不碰 ACME 服务
	if hasCert && notAfter.After(now.Add(renewBefore)) {
		m.markStatus(task, "有效", "", notAfter, certPath, keyPath)
		return false, nil
	}

	// 即将到期但关了自动续签：只提示，不动手
	if hasCert && !task.AutoRenew {
		left := int(notAfter.Sub(now).Hours() / 24)
		if left < 0 {
			left = 0
		}
		m.markStatus(task, "待续签",
			fmt.Sprintf("剩余 %d 天，自动续签已关闭", left), notAfter, certPath, keyPath)
		return false, nil
	}

	if err := m.obtain(task, dir); err != nil {
		return false, err
	}
	return true, nil
}

// obtain 申请/续签一张证书并落盘
func (m *Manager) obtain(task *config.ACMECert, dir string) error {
	m.markStatus(task, "申请中", "正在申请证书…")

	account, err := loadAccount(dir, task.Email)
	if err != nil {
		return err
	}

	cfg := lego.NewConfig(account)
	cfg.CADirURL = config.ACMEDirectoryURL(task.Directory)
	cfg.Certificate = lego.CertificateConfig{KeyType: certcrypto.RSA2048, Timeout: 30 * 1000 * 1000 * 1000}
	cfg.UserAgent = "Mdns/0.0.0"

	client, err := lego.NewClient(cfg)
	if err != nil {
		return err
	}

	if account.Registration == nil {
		reg, err := client.Registration.Register(registration.RegisterOptions{TermsOfServiceAgreed: true})
		if err != nil {
			return err
		}
		account.Registration = reg
		if err := account.saveAccount(dir); err != nil {
			return err
		}
	}

	// Cloudflare DNS-01：token 通过环境变量注入 provider
	_ = os.Setenv("CLOUDFLARE_DNS_API_TOKEN", task.DNS.Secret)
	provider, err := cloudflare.NewDNSProvider()
	if err != nil {
		return err
	}
	if err := client.Challenge.SetDNS01Provider(provider); err != nil {
		return err
	}

	res, err := client.Certificate.Obtain(certificate.ObtainRequest{Domains: task.Domains, Bundle: true})
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	certPath := filepath.Join(dir, certFile)
	keyPath := filepath.Join(dir, keyFile)
	if err := fileutils.SaveBytesWithPerm(res.Certificate, certPath, 0o644); err != nil {
		return err
	}
	if err := fileutils.SaveBytesWithPerm(res.PrivateKey, keyPath, 0o600); err != nil {
		return err
	}

	notAfter, _ := readCertNotAfter(certPath)
	m.markStatus(task, "有效", "", notAfter, certPath, keyPath)
	m.markRenewed(task.CertKey)
	return nil
}

// markStatus 回填运行态状态到配置
func (m *Manager) markStatus(task *config.ACMECert, status, msg string, notAfter ...interface{}) {
	cp := *task
	cp.Status = status
	cp.StatusMsg = msg
	if len(notAfter) > 0 {
		if t, ok := notAfter[0].(time.Time); ok && !t.IsZero() {
			cp.NotAfter = t.Format("2006-01-02 15:04:05")
			days := int(time.Until(t).Hours() / 24)
			if days < 0 {
				days = 0
			}
			cp.RemainDays = days
		}
	}
	if len(notAfter) > 1 {
		if p, ok := notAfter[1].(string); ok {
			cp.CertFile = p
		}
	}
	if len(notAfter) > 2 {
		if p, ok := notAfter[2].(string); ok {
			cp.KeyFile = p
		}
	}
	_ = config.UpdateACMECert(&cp)
}

// markRenewed 记录最近一次成功签发/续签时间，并刷新剩余天数
func (m *Manager) markRenewed(key string) {
	list := config.GetACMEList()
	for i := range list {
		if list[i].CertKey != key {
			continue
		}
		cp := list[i]
		cp.LastRenew = time.Now().Format("2006-01-02 15:04:05")
		_ = config.UpdateACMECert(&cp)
		return
	}
}

func displayName(task *config.ACMECert) string {
	if task.CertName != "" {
		return task.CertName
	}
	if len(task.Domains) > 0 {
		return task.Domains[0]
	}
	return task.CertKey
}

// readCertNotAfter 解析证书 PEM，返回 NotAfter；无证书返回零值与 false
func readCertNotAfter(path string) (time.Time, bool) {
	raw, err := fileutils.ReadTextFromFile(path)
	if err != nil {
		return time.Time{}, false
	}
	block, _ := pem.Decode([]byte(raw))
	if block == nil {
		return time.Time{}, false
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return time.Time{}, false
	}
	return cert.NotAfter, true
}
