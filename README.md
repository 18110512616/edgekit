# edgekit

轻量 OpenWrt 路由工具：**Cloudflare DDNS / 域名反向代理 / ACME 证书**。

基于 Lucky 最后开源版 **v1.4.10（MIT）** 精简二次开发；不引用、不反编译 Lucky 2.x 闭源代码。

## 功能

1. **DDNS**：保留上游 1.4.10 全部厂商（Cloudflare / Alidns / 百度云 / Dnspod / 华为云 / Porkbun / 自定义 Callback），Cloudflare 为主用，其余保留备用；IPv4/IPv6 解析记录定时更新，更新前先比对解析结果减少接口调用。
2. **域名反向代理**：
   - 域名 → 后端地址，一对一 / 一对多（循环负载均衡）；
   - 规则本地 IP/CIDR 黑白名单；
   - 可选绑定 ACME 证书起 HTTPS，按 SNI 取证书，证书续签后自动重载无需重启监听。
3. **ACME 证书**：
   - Cloudflare **DNS-01** 挑战（路由器无公网 80/443，不走 HTTP-01）；
   - 支持 LetsEncrypt / ZeroSSL / LetsEncrypt 测试目录；
   - 账户、证书、私钥落盘；到期前 30 天自动续签，12h 巡检一次；后台可手动触发申请/续签、查看状态与到期时间。

## 技术形态

- 后端 Go 单二进制，Gin 管理后台，纯 Go 无 cgo；
- 前端 Vue3 + element-plus 静态产物，`go:embed` 内嵌进二进制，目标设备**无需安装 Node/npm**；
- 交叉编译覆盖 amd64 / arm64 / mipsle（mipsel）。

## 运行

```bash
# -c 指定配置文件（不存在自动创建），-p 指定后台端口
./edgekit -c /etc/edgekit/edgekit.conf -p 16601
```

- 默认后台地址 `http://<设备IP>:16601`，默认账号 `666` / 密码 `666`（首次使用请改）。
- 证书与账户落盘到配置文件目录下 `acme/<证书任务Key>/`。

## 编译

后端（前端产物已内嵌）：

```bash
go build -ldflags="-s -w" -o edgekit .
```

前端改动后先重新构建静态产物：

```bash
cd web/adminviews
npm install
npm run build
```

交叉编译：

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o edgekit-arm64 .
CGO_ENABLED=0 GOOS=linux GOARCH=mipsle go build -ldflags="-s -w" -o edgekit-mipsle .
```

## 授权

- 上游代码 Copyright 2022 gdy, 272288813@qq.com，MIT 协议，原始版权声明保留在 `LICENSE`。
- 本项目新增代码同样按 MIT 发布。

## 更新日志

### 0.1.1（2026-12-28，本地开发中）

- 恢复保留上游 1.4.10 全部 DDNS 厂商实现（Alidns / 百度云 / Dnspod / 华为云 / Porkbun / 自定义 Callback）及对应签名工具库，worker 实例化与配置校验同步还原；前端下拉恢复全量厂商。Cloudflare 仍为主用。

### 0.1.0（2026-12-28，本地开发中）

- 从 Lucky v1.4.10 精简：移除端口转发、TCP/UDP 隧道、全局黑白名单、BasicAuth、UA 过滤、其余 DDNS 厂商、Webhook 通知等。
- 新增 ACME 模块：lego v4.13.3 直连 Cloudflare DNS-01，申请/续签/落盘/后台 CRUD + 手动触发。
- 反代补齐 TLS 监听与 SNI 选证书、证书热重载。
- 前端瘦身：菜单/设置/关于/日志/登录收敛，新增证书管理页，DDNS 仅留 Cloudflare，反代表单补证书选择。

## 已知残留

- DDNS 页面仍残留 Webhook 通知、Callback 模板填充等上游旧 UI；后端已随厂商一并保留。godaddy 为上游遗留未接线。
- ZeroSSL EAB（kid/hmac）未接入，当前以 LetsEncrypt / staging 为主。
- 反代按规则独立监听端口，未做单监听多证书全局 SNI 注册表。
- `scripts/` 下 systemd / OpenWrt init 模板仍沿用 lucky 命名，打包进 OpenWrt 时再改名适配。
- 尚未做端到端真机联调。

## 约束

- 改动默认只留本地，不 commit/push、不触发远程构建，等明确指令再推送。
