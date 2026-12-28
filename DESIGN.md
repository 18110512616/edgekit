# edgekit — 轻量 DDNS / 域名反代 / ACME 工具

基于 Lucky 最后开源版 **v1.4.10（MIT）** 精简二次开发。仅保留三个功能：

1. **DDNS**（保留上游全部厂商，Cloudflare 为主用）
2. **域名反向代理**（IP 黑白名单 + 一对多负载均衡）
3. **ACME 证书**（Cloudflare DNS-01，自动申请 / 续签 / 落盘）

## 授权

- 上游代码 Copyright 2022 gdy, 272288813@qq.com，MIT 协议（见 `LICENSE`，保留原始版权声明）。
- 2.x 起 Lucky 闭源，本项目**不引用、不反编译** 2.x 任何代码。

## 技术形态

- 后端：Go 单二进制，Gin 管理后台。
- 前端：Vue3 + element-plus 静态产物，`go:embed` 内嵌进二进制；目标设备**不安装 Node/npm**。
- 交付：OpenWrt 单二进制（后续按需再加 Docker 镜像）。
- ACME 客户端：`go-acme/lego/v4`；挑战方式 **DNS-01**（路由器无公网 80/443，HTTP-01 不可用）。

## 剔除项（相对 1.4.10）

- 端口转发（`goports`）、TCP/UDP 隧道 relay（`socketproxy`、`rule`）
- 全局白名单/黑名单面板及其有效期定时清理（`config/whitelist.go`、`config/blacklist.go`、`config/safecheck.go`）
- 反代 BasicAuth、UserAgent 黑白名单
- DDNS 厂商：保留上游 1.4.10 全部实现（Cloudflare / Alidns / 百度云 / Dnspod / 华为云 / Porkbun / 自定义 Callback）；Cloudflare 为主用，其余保留备用。godaddy 为上游遗留未接线（worker/前端均未挂），暂不启用。
- Webhook 通知、网络唤醒、计划任务面板、文件存储、Docker 监控

## 保留 / 复用

- `thirdlib/`：fileutils、logsbuffer、ginutils(JWT/静态文件/CORS)、stringsp、service 定时器、httputils
- DDNS：Cloudflare 实现、任务状态/缓存模型、定时调度
- 登录 JWT、静态前端嵌入、日志缓冲

## 配置结构（目标）

```
BaseConfigure: 后台端口、账号密码、是否允许外网访问、日志条数
DDNSTaskList:  任务名/类型(v4/v6)/域名/Cloudflare Token/开关/定时
ProxyRuleList: 规则名/监听 IP/端口/EnableTLS/绑定证书/域名→后端列表/IP 名单模式+名单
ACMEList:      证书名/邮箱/目录(LE/ZeroSSL/staging)/域名/Cloudflare Token/状态/到期时间/证书私钥路径
```

## 反代 TLS 设计（1.4.10 原本未接通，需新补）

- 规则绑定一张已签发证书；
- `http.Server.TLSConfig` 用 `GetCertificate` 按 SNI 取证书；
- `tls.NewListener` 或 `ListenAndServeTLS` 起 HTTPS 监听；
- 未绑证书的规则仍走 HTTP。

## ACME 设计

- 账号私钥、域名证书/私钥落盘到配置目录 `certs/<证书名>/`；
- 启动加载已有证书；后台 goroutine 定时检查，剩余 <30 天自动续签；
- DNS-01 写 `_acme-challenge` TXT，完成后清理；
- 前端可触发手动申请/续签、查看到期时间、下载证书与私钥。

## 状态

- [x] 工程骨架复制、module 改名（`github.com/18110512616/edgekit`），占位前端下 `go build ./...` 通过
- [x] 后端瘦身：删 goports/socketproxy/rule/全局黑白名单/其余 DDNS 厂商；配置收成 DDNS / 反代 / ACME 三块；反代 IP 名单改为规则本地 CIDR/IP 校验，编译通过
- [x] ACME 模块：lego v4.13.3（直连 cloudflare provider，不拉全量 SDK），Cloudflare DNS-01 申请/续签（到期前 30 天，12h 巡检），账户/证书/私钥落盘，后台 CRUD + 手动触发；arm64/mipsel 交叉编译无 cgo 通过
- [x] 反代 TLS 监听 + SNI 选证书：规则绑定 ACMEList 证书任务，GetCertificate 按文件 ModTime 自动重载，TLS1.2+，HTTP/HTTPS 分监听
- [x] 前端页面瘦身：菜单/设置/关于/日志/登录收敛；新建 ACME 证书管理页；DDNS 下拉仅留 Cloudflare；反代表单补 TLS 证书选择；vite build 内嵌最新 dist，amd64/arm64/mipsle 交叉编译通过

## 已知残留（下一轮处理）

- DDNS.vue / ReverseProxy.vue 仍残留其他厂商下拉、callback/webhook、BasicAuth、UA 过滤等旧 UI 片段（后端保存时已拒绝非 Cloudflare / 已去掉对应后端逻辑，隐藏不影响运行）
- Status.vue 仍引用后端已不返回的连接数字段（运行时 undefined，无害）
- ACME 未接 ZeroSSL EAB（kid/hmac），当前以 LetsEncrypt / staging 为主
- 反代仍按规则独立监听端口，未做单监听多证书全局 SNI 注册表
- 尚未做端到端联调（登录 → DDNS → 反代 → ACME 申请链路）

## 约束

- 改动只留本地，不 commit/push、不触发编译，等明确指令再推送。
