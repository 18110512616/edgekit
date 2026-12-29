package config

import (
	"fmt"
	"strings"
)

// ACMECert 一张 ACME 证书任务（DNS-01，首批 Cloudflare）
type ACMECert struct {
	CertKey   string    `json:"CertKey"`  // 任务随机 Key
	CertName  string    `json:"CertName"` // 显示名
	Enable    bool      `json:"Enable"`
	Email     string    `json:"Email"`     // ACME 账号邮箱
	Directory string    `json:"Directory"` // letsencrypt / zerossl / staging
	Domains   []string  `json:"Domains"`
	DNS       DNSConfig `json:"DNS"` // 复用 DDNS 的 Cloudflare Token 配置

	AutoRenew bool `json:"AutoRenew"` // 到期前自动续签
	RenewDays int  `json:"RenewDays"` // 提前多少天续签，默认 30

	// 运行态（不落盘语义，由后端填充）
	Status     string `json:"Status"` // 空闲/申请中/有效/待续签/失败
	StatusMsg  string `json:"StatusMsg"`
	NotAfter   string `json:"NotAfter"`   // 到期时间
	CertFile   string `json:"CertFile"`   // 证书文件路径
	KeyFile    string `json:"KeyFile"`    // 私钥文件路径
	LastRenew  string `json:"LastRenew"`  // 上次签发/续签时间
	NextCheck  string `json:"NextCheck"`  // 下次巡检时间
	RemainDays int    `json:"RemainDays"` // 剩余天数
}

// ACME 目录预设
const (
	ACMEDirLetsEncrypt = "letsencrypt"
	ACMEDirZeroSSL     = "zerossl"
	ACMEDirStaging     = "staging"
)

// ACMEDirectoryURL 把预设名映射为 ACME 目录地址
func ACMEDirectoryURL(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case ACMEDirZeroSSL:
		return "https://acme.zerossl.com/v2/DV90"
	case ACMEDirStaging:
		return "https://acme-staging-v02.api.letsencrypt.org/directory"
	default:
		return "https://acme-v02.api.letsencrypt.org/directory"
	}
}

// normalizeACME 补默认值：老配置没有 AutoRenew/RenewDays 字段时按开启 + 30 天处理
func normalizeACME(task *ACMECert) {
	if task.RenewDays <= 0 {
		task.RenewDays = 30
		task.AutoRenew = true
	}
	if task.RenewDays > 90 {
		task.RenewDays = 90
	}
}

func CheckACMECertAvalid(task *ACMECert) error {
	normalizeACME(task)
	if strings.TrimSpace(task.Email) == "" {
		return fmt.Errorf("ACME 账号邮箱不能为空")
	}
	if len(task.Domains) <= 0 {
		return fmt.Errorf("域名列表不能为空")
	}
	for _, d := range task.Domains {
		if strings.TrimSpace(d) == "" {
			return fmt.Errorf("存在空域名")
		}
	}
	if strings.TrimSpace(task.DNS.Secret) == "" {
		return fmt.Errorf("Cloudflare API Token 不能为空")
	}
	if strings.TrimSpace(task.DNS.Name) == "" {
		task.DNS.Name = "cloudflare"
	}
	if task.DNS.Name != "cloudflare" {
		return fmt.Errorf("暂仅支持 cloudflare DNS-01")
	}
	return nil
}

// GetACMEList 返回证书任务列表的拷贝
func GetACMEList() []ACMECert {
	programConfigureMutex.RLock()
	defer programConfigureMutex.RUnlock()
	out := make([]ACMECert, len(programConfigure.ACMEList))
	copy(out, programConfigure.ACMEList)
	return out
}

// UpdateACMECert 按 CertKey 更新一条证书任务并落盘
func UpdateACMECert(task *ACMECert) error {
	programConfigureMutex.Lock()
	defer programConfigureMutex.Unlock()
	for i := range programConfigure.ACMEList {
		if programConfigure.ACMEList[i].CertKey == task.CertKey {
			programConfigure.ACMEList[i] = *task
			return Save()
		}
	}
	programConfigure.ACMEList = append(programConfigure.ACMEList, *task)
	return Save()
}

// RemoveACMECert 按 CertKey 删除一条证书任务并落盘
func RemoveACMECert(certKey string) error {
	programConfigureMutex.Lock()
	defer programConfigureMutex.Unlock()
	list := programConfigure.ACMEList
	for i := range list {
		if list[i].CertKey == certKey {
			programConfigure.ACMEList = append(list[:i], list[i+1:]...)
			return Save()
		}
	}
	return nil
}
