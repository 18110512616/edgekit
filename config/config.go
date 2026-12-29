// Copyright 2022 gdy, 272288813@qq.com
// 精简 fork：仅保留 DDNS / 反向代理 / ACME 配置
package config

import (
	"encoding/json"
	"errors"
	"net"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/18110512616/mdns/thirdlib/gdylib/fileutils"
	"github.com/18110512616/mdns/thirdlib/gdylib/stringsp"
)

const defaultAdminAccount = "666"
const defaultAdminPassword = "666"
const defaultAdminListenPort = 8888
const defaultLogSize = 1024
const minLogSize = 512
const maxLogSize = 40960

var errEmptyConfigPath = errors.New("未指定配置文件路径")

var runMode = "prod"
var version = "0.0.0"

func SetVersion(v string) {
	version = v
}

func GetVersion() string {
	return version
}

var loginRandomkey = ""

func GetLoginRandomKey() string {
	return loginRandomkey
}

func FlushLoginRandomKey() {
	loginRandomkey = stringsp.GetRandomString(16)
}

// BaseConfigure 管理后台基础配置
type BaseConfigure struct {
	AdminWebListenPort   int    `json:"AdminWebListenPort"`
	AdminAccount         string `json:"AdminAccount"`
	AdminPassword        string `json:"AdminPassword"`
	AllowInternetaccess  bool   `json:"AllowInternetaccess"`
	AutoOpenFirewallPort bool   `json:"AutoOpenFirewallPort"` // 反向代理监听端口自动加入防火墙放行
	LogMaxSize           int    `json:"LogMaxSize"`
}

// ProgramConfigure 全局配置
type ProgramConfigure struct {
	BaseConfigure        BaseConfigure      `json:"BaseConfigure"`
	DDNSConfigure        DDNSConfigure      `json:"DDNSConfigure"`
	DDNSTaskList         []DDNSTask         `json:"DDNSTaskList"`
	ReverseProxyRuleList []ReverseProxyRule `json:"ReverseProxyRuleList"`
	ACMEList             []ACMECert         `json:"ACMEList"`
}

var programConfigureMutex sync.RWMutex
var programConfigure *ProgramConfigure
var configurePath string

var checkConfigureFileOnce sync.Once
var configureFileSign int8 = -1

func GetAuthAccount() map[string]string {
	programConfigureMutex.RLock()
	defer programConfigureMutex.RUnlock()
	accountInfo := make(map[string]string)
	accountInfo[programConfigure.BaseConfigure.AdminAccount] = programConfigure.BaseConfigure.AdminPassword
	return accountInfo
}

func GetRunMode() string {
	return runMode
}

func SetRunMode(mode string) {
	runMode = mode
}

func SetConfig(p *ProgramConfigure) error {
	programConfigureMutex.Lock()
	defer programConfigureMutex.Unlock()
	programConfigure = p
	return Save()
}

func GetConfig() *ProgramConfigure {
	programConfigureMutex.RLock()
	defer programConfigureMutex.RUnlock()
	conf := *programConfigure
	return &conf
}

func GetConfigureBytes() []byte {
	programConfigureMutex.RLock()
	defer programConfigureMutex.RUnlock()
	if programConfigure == nil {
		return []byte("{}")
	}
	resBytes, err := json.MarshalIndent(*programConfigure, "", "\t")
	if err != nil {
		return []byte("{}")
	}
	return resBytes
}

func GetBaseConfigure() BaseConfigure {
	programConfigureMutex.RLock()
	defer programConfigureMutex.RUnlock()
	return programConfigure.BaseConfigure
}

// GetConfigDir 返回配置文件所在目录；无配置文件时返回当前目录
func GetConfigDir() string {
	programConfigureMutex.RLock()
	defer programConfigureMutex.RUnlock()
	if configurePath == "" {
		return fileutils.GetCurrentDirectory()
	}
	dir := fileutils.GetDirFromPath(configurePath)
	if dir == "" {
		return fileutils.GetCurrentDirectory()
	}
	return dir
}

func GetDDNSConfigure() DDNSConfigure {
	programConfigureMutex.RLock()
	defer programConfigureMutex.RUnlock()
	return programConfigure.DDNSConfigure
}

// SetBaseConfigure 保存基础配置
func SetBaseConfigure(conf *BaseConfigure) error {
	programConfigureMutex.Lock()
	defer programConfigureMutex.Unlock()
	programConfigure.BaseConfigure = *conf

	if conf.LogMaxSize < minLogSize {
		conf.LogMaxSize = minLogSize
	} else if conf.LogMaxSize > maxLogSize {
		conf.LogMaxSize = maxLogSize
	}

	return Save()
}

func SetDDNSConfigure(conf *DDNSConfigure) error {
	programConfigureMutex.Lock()
	defer programConfigureMutex.Unlock()

	if conf.Intervals < 30 {
		conf.Intervals = 30
	}
	if conf.Intervals > 3600 {
		conf.Intervals = 3600
	}
	if conf.FirstCheckDelay < 0 {
		conf.FirstCheckDelay = 0
	}
	if conf.FirstCheckDelay > 3600 {
		conf.FirstCheckDelay = 3600
	}

	programConfigure.DDNSConfigure = *conf
	return Save()
}

func Read(filePath string) (err error) {
	if runtime.GOOS == "windows" && filePath == "" {
		filePath = "lucky.conf"
	}

	pc, err := readProgramConfigure(filePath)
	if err != nil {
		return err
	}

	if pc.BaseConfigure.AdminWebListenPort <= 0 {
		pc.BaseConfigure.AdminWebListenPort = 8888
	}
	if pc.BaseConfigure.LogMaxSize < minLogSize {
		pc.BaseConfigure.LogMaxSize = minLogSize
	} else if pc.BaseConfigure.LogMaxSize > maxLogSize {
		pc.BaseConfigure.LogMaxSize = maxLogSize
	}

	for i := range pc.ACMEList {
		normalizeACME(&pc.ACMEList[i])
	}

	programConfigure = pc
	return nil
}

func LoadDefault(adminWebListenPort int) {
	programConfigure = loadDefaultConfigure(adminWebListenPort)
}

func Save() (err error) {
	if configureFileSign == 0 {
		return nil
	}
	defer func() {
		checkConfigureFileOnce.Do(func() {
			if err == nil {
				configureFileSign = 1
			} else {
				configureFileSign = 0
			}
		})
	}()

	err = saveProgramConfig(programConfigure, configurePath)
	return
}

func readProgramConfigure(filePath string) (conf *ProgramConfigure, err error) {
	if filePath == "" {
		return nil, errEmptyConfigPath
	}

	if !strings.HasPrefix(filePath, "/") {
		filePath = fileutils.GetCurrentDirectory() + "/" + filePath
	}

	configurePath = filePath

	fileContent, err := fileutils.ReadTextFromFile(configurePath)
	if err != nil {
		return nil, err
	}
	var pc ProgramConfigure
	if err = json.Unmarshal([]byte(fileContent), &pc); err != nil {
		return nil, err
	}

	// 兼容旧配置：AutoOpenFirewallPort 是后加的字段，老配置文件里没有这个键，
	// 反序列化后会是 false。这里检测键是否存在，缺失时按新默认值（开启）处理。
	var probe struct {
		BaseConfigure map[string]json.RawMessage `json:"BaseConfigure"`
	}
	if e := json.Unmarshal([]byte(fileContent), &probe); e == nil {
		if _, ok := probe.BaseConfigure["AutoOpenFirewallPort"]; !ok {
			pc.BaseConfigure.AutoOpenFirewallPort = true
		}
	}

	return &pc, nil
}

func loadDefaultConfigure(adminWebListenPort int) *ProgramConfigure {
	baseConfigure := BaseConfigure{
		AdminWebListenPort:   adminWebListenPort,
		AdminAccount:         defaultAdminAccount,
		AdminPassword:        defaultAdminPassword,
		AllowInternetaccess:  false,
		AutoOpenFirewallPort: true,
		LogMaxSize:           defaultLogSize,
	}
	var pc ProgramConfigure
	pc.BaseConfigure = baseConfigure
	if pc.BaseConfigure.AdminWebListenPort <= 0 {
		pc.BaseConfigure.AdminWebListenPort = defaultAdminListenPort
	}
	if pc.DDNSConfigure.Intervals < 30 {
		pc.DDNSConfigure.Intervals = 30
	}
	if pc.DDNSConfigure.FirstCheckDelay <= 0 {
		pc.DDNSConfigure.FirstCheckDelay = 0
	}
	return &pc
}

func saveProgramConfig(programConfigure *ProgramConfigure, filePath string) error {
	resBytes, err := json.MarshalIndent(*programConfigure, "", "\t")
	if err != nil {
		return err
	}
	return fileutils.SaveTextToFile(string(resBytes), filePath)
}

func CheckTCPPortAvalid(port int) bool {
	ln, err := net.Listen("tcp", net.JoinHostPort("", strconv.Itoa(port)))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}
