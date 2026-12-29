//go:build linux

// Package firewall 负责把 Mdns 需要公网访问的端口自动放行到 OpenWrt fw4 防火墙。
//
// 设计：声明式同步。每次调用 Reconcile() 都按当前配置推导出「应该放行的端口」，
// 与 uci firewall 中以 mdnsauto_ 为前缀的规则对齐，只有真的变化才 commit + fw4 reload，
// 因此可以安全地在启动、规则增删改、设置保存等多个时机重复调用。
package firewall

import (
	"fmt"
	"log"
	"os/exec"
	"strconv"
	"strings"
	"sync"

	"github.com/18110512616/mdns/config"
)

const (
	ucSectionPrefix = "mdnsauto_"  // uci 里自定义 section 名前缀
	ruleNamePrefix  = "mdns-auto-" // 规则 name 字段前缀，便于人肉识别
)

var reconcileMutex sync.Mutex

// ruleTarget 一条需要放行到 WAN 的端口
type ruleTarget struct {
	Port  int
	Proto string
	Desc  string
}

// desiredRules 依据当前配置推导需要放行的端口
func desiredRules() []ruleTarget {
	bc := config.GetBaseConfigure()

	var list []ruleTarget
	if bc.AutoOpenFirewallPort {
		for _, r := range config.GetReverseProxyRuleList() {
			if r == nil || !r.Enable || r.ListenPort <= 0 {
				continue
			}
			// 只监听指定地址（如 127.0.0.1）时不需要对公网放行
			if ip := strings.TrimSpace(r.ListenIP); ip != "" && ip != "0.0.0.0" && ip != "::" {
				continue
			}
			proto := "tcp"
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(r.Network)), "udp") {
				proto = "udp"
			}
			list = append(list, ruleTarget{Port: r.ListenPort, Proto: proto, Desc: "反向代理"})
		}
	}
	// 管理面板端口：只在打开「外网访问」时放行
	if bc.AllowInternetaccess && bc.AdminWebListenPort > 0 {
		list = append(list, ruleTarget{Port: bc.AdminWebListenPort, Proto: "tcp", Desc: "管理面板"})
	}

	// 去重
	seen := make(map[string]struct{}, len(list))
	res := make([]ruleTarget, 0, len(list))
	for _, t := range list {
		key := fmt.Sprintf("%s/%d", t.Proto, t.Port)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		res = append(res, t)
	}
	return res
}

func sectionName(t ruleTarget) string {
	return fmt.Sprintf("%s%d", ucSectionPrefix, t.Port)
}

func uci(args ...string) (string, error) {
	out, err := exec.Command("uci", args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// currentRule uci 里现存的一条自动放行规则
type currentRule struct {
	Port  int
	Proto string
}

// currentRules 读取 uci firewall 中 mdnsauto_* 的现状
func currentRules() (map[string]currentRule, error) {
	out, err := uci("show", "firewall")
	if err != nil {
		return nil, fmt.Errorf("uci show firewall: %s %s", err.Error(), out)
	}

	sections := make(map[string]bool)
	vals := make(map[string]map[string]string)

	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		prefix := "firewall." + ucSectionPrefix
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		body := strings.TrimPrefix(line, "firewall.")
		eq := strings.Index(body, "=")
		if eq <= 0 {
			continue
		}
		left := body[:eq]
		right := strings.Trim(strings.TrimSpace(body[eq+1:]), "'\"")
		if dot := strings.Index(left, "."); dot < 0 {
			sections[left] = true // 形如 mdnsauto_9999=rule
			continue
		} else {
			sec := left[:dot]
			opt := left[dot+1:]
			if vals[sec] == nil {
				vals[sec] = make(map[string]string)
			}
			vals[sec][opt] = right
		}
	}

	res := make(map[string]currentRule, len(sections))
	for sec := range sections {
		r := currentRule{Proto: "tcp"}
		if v := vals[sec]["dest_port"]; v != "" {
			if p, e := strconv.Atoi(strings.Fields(v)[0]); e == nil {
				r.Port = p
			}
		}
		if v := vals[sec]["proto"]; v != "" {
			r.Proto = strings.ToLower(v)
		}
		res[sec] = r
	}
	return res, nil
}

// reloadFirewall 让 uci 里的规则真正进入 nftables；fw4 reload 不会重启网络
func reloadFirewall() error {
	if _, err := exec.LookPath("fw4"); err == nil {
		if out, err := exec.Command("fw4", "reload").CombinedOutput(); err == nil {
			return nil
		} else {
			return fmt.Errorf("fw4 reload: %s %s", err.Error(), strings.TrimSpace(string(out)))
		}
	}
	if out, err := exec.Command("/etc/init.d/firewall", "reload").CombinedOutput(); err != nil {
		return fmt.Errorf("firewall reload: %s %s", err.Error(), strings.TrimSpace(string(out)))
	}
	return nil
}

// Reconcile 让防火墙放行规则与当前配置保持一致（幂等，可重复调用）
func Reconcile() {
	reconcileMutex.Lock()
	defer reconcileMutex.Unlock()

	if _, err := exec.LookPath("uci"); err != nil {
		log.Printf("[firewall] 未检测到 uci，跳过端口自动放行（非 OpenWrt 环境）")
		return
	}
	if _, err := exec.LookPath("fw4"); err != nil {
		log.Printf("[firewall] 未检测到 fw4，跳过端口自动放行")
		return
	}

	cur, err := currentRules()
	if err != nil {
		log.Printf("[firewall] 读取防火墙配置失败: %s", err.Error())
		return
	}

	want := desiredRules()
	wantMap := make(map[string]ruleTarget, len(want))
	for _, t := range want {
		wantMap[sectionName(t)] = t
	}

	changed := false

	// 新增 / 修正
	for sec, t := range wantMap {
		if exist, ok := cur[sec]; ok && exist.Port == t.Port && exist.Proto == t.Proto {
			continue
		}
		steps := [][2]string{
			{"name", ruleNamePrefix + strconv.Itoa(t.Port)},
			{"src", "wan"},
			{"dest_port", strconv.Itoa(t.Port)},
			{"proto", t.Proto},
			{"target", "ACCEPT"},
			{"family", "any"},
			{"enabled", "1"},
		}
		if out, err := uci("set", "firewall."+sec+"=rule"); err != nil {
			log.Printf("[firewall] 写入规则 %s 失败: %s %s", sec, err.Error(), out)
			continue
		}
		ok := true
		for _, kv := range steps {
			if out, err := uci("set", "firewall."+sec+"."+kv[0]+"="+kv[1]); err != nil {
				log.Printf("[firewall] 写入 %s.%s 失败: %s %s", sec, kv[0], err.Error(), out)
				ok = false
				break
			}
		}
		if !ok {
			_, _ = uci("delete", "firewall."+sec)
			continue
		}
		changed = true
		log.Printf("[firewall] 放行 %s/%d（%s）", strings.ToUpper(t.Proto), t.Port, t.Desc)
	}

	// 删除过期的
	for sec, r := range cur {
		if _, ok := wantMap[sec]; ok {
			continue
		}
		if out, err := uci("delete", "firewall."+sec); err != nil {
			log.Printf("[firewall] 删除规则 %s 失败: %s %s", sec, err.Error(), out)
			continue
		}
		changed = true
		log.Printf("[firewall] 撤销放行 %s/%d", strings.ToUpper(r.Proto), r.Port)
	}

	if !changed {
		return
	}

	if out, err := uci("commit", "firewall"); err != nil {
		log.Printf("[firewall] 提交防火墙配置失败: %s %s", err.Error(), out)
		return
	}
	if err := reloadFirewall(); err != nil {
		log.Printf("[firewall] 生效防火墙规则失败: %s", err.Error())
		return
	}
	log.Printf("[firewall] 防火墙放行已同步生效")
}
