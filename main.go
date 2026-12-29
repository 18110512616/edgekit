// Copyright 2022 gdy, 272288813@qq.com
// 精简 fork：DDNS / 反向代理 / ACME
package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/18110512616/mdns/acme"
	"github.com/18110512616/mdns/config"
	"github.com/18110512616/mdns/ddns"
	"github.com/18110512616/mdns/firewall"
	"github.com/18110512616/mdns/reverseproxy"
)

var (
	listenPort       = flag.Int("p", 8888, "admin web listen port")
	configureFileURL = flag.String("c", "", "configure file path")
)

var (
	version = "0.1.19"
	commit  = "none"
	date    = "2026-12-28T00:00:00Z"
)

func init() {
	time.Local = time.FixedZone("CST", 8*3600)
}

// flagChanged 判断某个命令行参数是否被显式指定
func flagChanged(name string) bool {
	found := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}

func main() {
	flag.Parse()
	config.InitAppInfo(version, date)

	if err := config.Read(*configureFileURL); err != nil {
		log.Printf("载入默认配置: %s", err.Error())
		config.LoadDefault(*listenPort)
		if len(*configureFileURL) > 0 {
			_ = config.Save()
		}
	}

	gcf := config.GetConfig()

	// 命令行显式指定的 -p 优先于配置文件里的旧端口（init/LuCI 改端口后无需手改配置）
	if flagChanged("p") && *listenPort > 0 && gcf.BaseConfigure.AdminWebListenPort != *listenPort {
		bc := gcf.BaseConfigure
		bc.AdminWebListenPort = *listenPort
		if err := config.SetBaseConfigure(&bc); err != nil {
			log.Printf("保存管理端口失败: %s", err.Error())
		} else {
			gcf.BaseConfigure.AdminWebListenPort = *listenPort
		}
	}

	config.SetRunMode("prod")
	config.SetVersion(version)
	log.Printf("version:%s\tcommit %s\tbuilt at %s", version, commit, date)

	RunAdminWeb(gcf.BaseConfigure.AdminWebListenPort, gcf.BaseConfigure.LogMaxSize)

	config.DDNSTaskListConfigureCheck()
	ddnsConf := config.GetDDNSConfigure()
	if ddnsConf.Enable {
		ddns.Run(time.Duration(ddnsConf.FirstCheckDelay)*time.Second, time.Duration(ddnsConf.Intervals)*time.Second)
	}

	reverseproxy.InitReverseProxyServer()

	// 按当前配置把需要公网访问的端口自动放行到防火墙（OpenWrt fw4）
	firewall.Reconcile()

	acmeManager := acme.NewManager(filepath.Join(config.GetConfigDir(), "acme"))
	acme.SetDefault(acmeManager)
	acmeManager.Start()

	sigs := make(chan os.Signal, 1)
	exit := make(chan bool, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		acmeManager.Stop()
		exit <- true
	}()
	<-exit
}
