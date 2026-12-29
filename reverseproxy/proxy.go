package reverseproxy

import (
	"fmt"
	"log"

	"github.com/18110512616/mdns/config"
	"github.com/18110512616/mdns/firewall"
)

func InitReverseProxyServer() {
	ruleList := config.GetReverseProxyRuleList()
	for ruleIndex := range ruleList {
		if ruleList[ruleIndex].Enable {
			startRes := ruleList[ruleIndex].ServerStart()
			if startRes == nil {
				log.Printf("启动反向代理服务[%s]成功", ruleList[ruleIndex].Addr())
			} else {
				log.Printf("启动反向代理服务[%s]失败:%s", ruleList[ruleIndex].Addr(), startRes.Error())
			}
		}
	}
}

func EnableRuleByKey(key string, enable bool) error {

	rule := config.GetReverseProxyRuleByKey(key)

	if rule == nil {
		return fmt.Errorf("GetReverseProxyRuleByKey not found:%s", key)
	}

	if enable {
		err := rule.ServerStart()
		if err != nil {
			log.Printf("启用反向代理规则[%s]出错:%s", rule.Addr(), err.Error())
			config.EnableReverseProxyRuleByKey(key, false)
			return fmt.Errorf("启用反向代理规则[%s]出错:%s", rule.Addr(), err.Error())
		} else {
			log.Printf("启用反向代理规则[%s]成功", rule.Addr())
		}
	} else {
		rule.ServerStop()
		log.Printf("停用反向代理规则[%s]成功", rule.Addr())
	}
	if err := config.EnableReverseProxyRuleByKey(key, enable); err != nil {
		return err
	}
	// 端口集合可能变化，同步防火墙放行（幂等，无变化时不会 reload）
	firewall.Reconcile()
	return nil
}

type RuleInfo struct {
	config.ReverseProxyRule
	AccessLogs map[string][]any
}

func GetProxyRuleListInfo() *[]RuleInfo {
	ruleList := config.GetReverseProxyRuleList()
	var res []RuleInfo
	for i := range ruleList {
		//ti := createProxyRuleInfo(nil, ruleList[i])
		var ri RuleInfo
		ri.ReverseProxyRule = *ruleList[i]
		ri.AccessLogs = ruleList[i].GetLastLogs()
		res = append(res, ri)
	}
	return &res
}

func GetAccessLogs(ruleKey, proxyKey string, pageSize, page int) (int, []any) {
	var res []any
	total := 0

	subRule := config.GetSubRuleByKey(ruleKey, proxyKey)
	if subRule == nil {
		return 0, res
	}
	total, res = subRule.GetLogsBuffer().GetLogsByLimit(config.ReverseProxyLogConvert, pageSize, page)
	return total, res
}
