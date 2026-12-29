//go:build !linux

package firewall

// Reconcile 非 Linux 平台不做任何事
func Reconcile() {}
