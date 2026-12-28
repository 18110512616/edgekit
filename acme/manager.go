package acme

import (
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/18110512616/edgekit/config"
	"github.com/18110512616/edgekit/thirdlib/gdylib/fileutils"
	"github.com/go-acme/lego/v4/certificate"
	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/lego"
	"github.com/go-acme/lego/v4/providers/dns/cloudflare"
	"github.com/go-acme/lego/v4/registration"
)

const (
	renewBefore = 30 * 24 * time.Hour // 到期前 30 天续签
	checkPeriod = 12 * time.Hour      // 巡检周期
	certFile    = "cert.pem"
	keyFile     = "key.pem"
)

// Manager ACME 证书任务管理器
type Manager struct {
	root  string
	stop  chan struct{}
	mu    sync.Mutex
	busy  map[string]bool
}

var defaultManager *Manager

// SetDefault 设置全局默认管理器
func SetDefault(m *Manager) { defaultManager = m }

// Default 返回全局默认管理器
func Default() *Manager { return defaultManager }

// NewManager 创建管理器；root 为证书/账户落盘根目录
func NewManager(root string) *Manager {
	return &Manager{root: root, stop: make(chan struct{}), busy: make(map[string]bool)}
}

// Start 启动后台巡检与续签协程
func (m *Manager) Start() {
	go m.loop()
}

func (m *Manager) loop() {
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
				m.ensureCert(t)
			}(task)
		}
		return
	}
}

func (m *Manager) reconcile() {
	list := config.GetACMEList()
	for i := range list {
		task := &list[i]
		if !task.Enable {
			continue
		}
		if err := config.CheckACMECertAvalid(task); err != nil {
			m.markStatus(task, "失败", err.Error())
			continue
		}
		if m.tryLock(task.CertKey) {
			go func(t *config.ACMECert) {
				defer m.unlock(t.CertKey)
				m.ensureCert(t)
			}(task)
		}
	}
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

// ensureCert 按现有证书剩余有效期决定申请或续签
func (m *Manager) ensureCert(task *config.ACMECert) {
	dir := filepath.Join(m.root, task.CertKey)
	certPath := filepath.Join(dir, certFile)

	notAfter, hasCert := readCertNotAfter(certPath)
	if hasCert && notAfter.After(time.Now().Add(renewBefore)) {
		m.markStatus(task, "有效", "", notAfter, certPath, filepath.Join(dir, keyFile))
		return
	}

	if err := m.obtain(task, dir); err != nil {
		m.markStatus(task, "失败", err.Error())
	}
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
	cfg.UserAgent = "edgekit/0.0.0"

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
