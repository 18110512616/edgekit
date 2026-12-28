// Package acme 实现轻量 ACME 证书申请/续签（Cloudflare DNS-01）
package acme

import (
	"crypto"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/18110512616/edgekit/thirdlib/gdylib/fileutils"
	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/registration"
)

// accountFile 账户持久化结构（含 PEM 私钥）
type accountFile struct {
	Email        string                 `json:"email"`
	Registration *registration.Resource `json:"registration,omitempty"`
	KeyPEM       string                 `json:"keyPem"`
}

// Account 实现 registration.User
type Account struct {
	Email        string
	Registration *registration.Resource
	key          crypto.PrivateKey
}

func (a *Account) GetEmail() string                 { return a.Email }
func (a *Account) GetPrivateKey() crypto.PrivateKey { return a.key }
func (a *Account) GetRegistration() *registration.Resource {
	return a.Registration
}

// loadAccount 从目录加载账户；不存在则新建账户私钥
func loadAccount(dir, email string) (*Account, error) {
	path := filepath.Join(dir, "account.json")
	raw, err := fileutils.ReadTextFromFile(path)
	if err == nil {
		var af accountFile
		if json.Unmarshal([]byte(raw), &af) == nil && af.KeyPEM != "" {
			key, err := certcrypto.ParsePEMPrivateKey([]byte(af.KeyPEM))
			if err == nil {
				return &Account{Email: af.Email, Registration: af.Registration, key: key}, nil
			}
		}
	}

	key, err := certcrypto.GeneratePrivateKey(certcrypto.RSA2048)
	if err != nil {
		return nil, err
	}
	return &Account{Email: email, key: key}, nil
}

// saveAccount 持久化账户（含私钥与注册信息）
func (a *Account) saveAccount(dir string) error {
	af := accountFile{
		Email:        a.Email,
		Registration: a.Registration,
		KeyPEM:       string(certcrypto.PEMEncode(a.key)),
	}
	raw, err := json.MarshalIndent(af, "", "\t")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return fileutils.SaveBytesWithPerm(raw, filepath.Join(dir, "account.json"), 0o600)
}
