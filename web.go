//go:build adminweb
// +build adminweb

package main

import (
	"fmt"
	"github.com/18110512616/edgekit/web"
	"log"
)

func RunAdminWeb(listenPort, logMaxSize int) {
	listen := fmt.Sprintf(":%d", listenPort)
	go web.RunAdminWeb(listen, logMaxSize)
	log.Printf("AdminWeb listen on %s", listen)
}
