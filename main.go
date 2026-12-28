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

	"github.com/18110512616/edgekit/acme"
	"github.com/18110512616/edgekit/config"
	"github.com/18110512616/edgekit/ddns"
	"github.com/18110512616/edgekit/reverseproxy"
)

var (
	listenPort       = flag.Int("p", 16601, "admin web listen port")
	configureFileURL = flag.String("c", "", "configure file path")
)

var (
	version = "0.1.1"
	commit  = "none"
	date    = "2026-12-28T00:00:00Z"
)

func init() {
	time.Local = time.FixedZone("CST", 8*3600)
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
