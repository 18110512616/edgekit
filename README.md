# Mdns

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
./mdns -c /etc/mdns/mdns.conf -p 8888
```

- 默认后台地址 `http://<设备IP>:8888`，默认账号 `666` / 密码 `666`（首次使用请改）。
- 证书与账户落盘到配置文件目录下 `acme/<证书任务Key>/`。

## 安装到 OpenWrt（含 LuCI 插件）

发布页（GitHub Releases）提供三份东西：

| 文件 | 说明 |
| --- | --- |
| `mdns-linux-arm64` / `amd64` / `mipsle` | 后端单文件二进制 |
| `luci-app-mdns-<ver>-r0.apk` | LuCI 插件（apk 包管理，OpenWrt 25.12+） |
| `luci-app-mdns-<ver>.tar.gz` | LuCI 插件（任意 OpenWrt，解包到 `/`） |

**1. 放二进制**

```bash
scp mdns-linux-arm64 root@192.168.1.1:/usr/bin/mdns
ssh root@192.168.1.1 'chmod 755 /usr/bin/mdns'
```

**2. 装插件**

apk 系（25.12+）：

```bash
scp luci-app-mdns-0.1.19-r0.apk root@192.168.1.1:/tmp/
ssh root@192.168.1.1 'apk add --allow-untrusted --no-network /tmp/luci-app-mdns-0.1.19-r0.apk'
```

> 自建包没有官方索引，必须带 `--allow-untrusted`；设备无外网时加 `--no-network` 避免 `apk update` 卡住。
> 包内 `arch` 为 `noarch`（与官方 `luci-app-firewall` 一致），写成 `all` 会被判 `uninstallable`。

tar.gz 系（老版本 opkg / 无 apk）：

```bash
cd /tmp && tar -xzf luci-app-mdns-0.1.19.tar.gz
cp -rf luci-app-mdns/root/. / 2>/dev/null
mkdir -p /www/luci-static/resources/view/mdns
cp luci-app-mdns/htdocs/luci-static/resources/view/mdns/overview.js /www/luci-static/resources/view/mdns/
```

**3. 启用服务**

插件自带 `/etc/init.d/mdns`（procd 托管，读 uci `mdns.main.{enabled,port,conf}`）：

```bash
/etc/init.d/mdns enable
/etc/init.d/mdns start
```

装好后在 LuCI「服务 → Mdns」进入，或直接访问 `http://<路由IP>:8888`（默认账号 `666`/`666`）。

## 编译

后端（前端产物已内嵌）：

```bash
go build -ldflags="-s -w" -o mdns .
```

前端改动后先重新构建静态产物：

```bash
cd web/adminviews
npm install
npm run build
```

交叉编译：

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o mdns-arm64 .
CGO_ENABLED=0 GOOS=linux GOARCH=mipsle go build -ldflags="-s -w" -o mdns-mipsle .
```

## 授权

- 上游代码 Copyright 2022 gdy, 272288813@qq.com，MIT 协议，原始版权声明保留在 `LICENSE`。
- 本项目新增代码同样按 MIT 发布。

## 更新日志

### 0.1.19（2026-12-29）

- 新增「自动放行端口」：已启用的反向代理监听端口会自动写入防火墙 wan 放行，不再需要手工 `uci add firewall rule` + `fw4 reload`。
  - 实现方式：声明式同步 `firewall.Reconcile()`，在 uci 中维护 `mdnsauto_<端口>` 规则（规则 name 为 `mdns-auto-<端口>`），只有端口集合真的变化才 `uci commit` + `fw4 reload`；关闭或删除规则时自动撤销。
  - 只在监听地址为全部地址（空 / `0.0.0.0` / `::`）时放行；`127.0.0.1` 这类只监听本机的不放行。
  - 管理面板端口不跟随此开关，仍由「外网访问」控制：关闭时既限制内网访问，也不在防火墙放行。
  - 设置页新增「自动放行端口」开关（默认开），旁边补了说明文字样式 `.ek-hint`。
- 非 OpenWrt/无 fw4 环境自动跳过（日志提示），不影响程序正常运行。

### 0.1.18（2026-12-29）

- 小内存优化：日志缓冲默认 2048KB → 1024KB、下限 1024KB → 512KB（面板日志页占的是内存）。
- 插件 init 脚本给进程加 `GOGC=50`、`GOMEMLIMIT=48MiB`，长跑时 GC 更早回收、堆不膨胀。
- 配套设备侧建议（见 README「小内存设备调优」）：`vm.min_free_kbytes` 调低、`/tmp` 限容、部署不走 `/tmp`。

### 0.1.17（2026-12-29）

- 默认端口调整：**管理后台 8888**（原 16601）、**反向代理规则默认监听 9999**（原 666）。
- 命令行 `-p` 现在优先于配置文件里的旧端口：init/LuCI 改 uci `mdns.main.port` 即可生效，无需手工编辑 `mdns.json`。
- LuCI 插件默认端口同步为 8888。

### 0.1.16（2026-12-29）

- 反向代理「规则列表」页去掉左下悬浮按钮，改为页头「反向代理规则 + 条数 + 添加规则」。
- 规则卡内所有彩色方框按钮统一为中性灰胶囊，hover 变淡蓝；描述表格描边调浅、标签淡灰，减少视觉噪音。
- 新增 `openwrt/luci-app-mdns` LuCI 插件（init 脚本 + uci 配置 + menu.d + acl.d + overview 页）。
- CI 增加插件打包：`Pack luci-app` 出 `tar.gz`，`Build luci-app (apk)` 用 apk-tools v3 `mkpkg` 出 `arch:noarch` 的 `.apk`；打 `v*` tag 时由 `release` job 自动发布正式版 Release（二进制 + apk + tar.gz + SHA256SUMS）。
- README 增补 OpenWrt 安装章节。

### 0.1.15（2026-12-29）

- 内容区上下留白加大，页头与面包屑分离，卡片不再贴边。
- DDNS 卡片：键值行与域名行之间加细分隔线，域名行高度与间距微调，卡片加过渡阴影。

### 0.1.14（2026-12-29）

- 新增通用页头 `.ek-page-head`（左标题 + 计数/说明，右操作按钮），DDNS 与证书管理页统一套用。
- DDNS 页去掉左下悬浮的「添加DDNS任务」按钮，改为页头右侧「添加任务」；空态提示文案同步改为右上角。

### 0.1.13（2026-12-29）

- DDNS 任务列表整卡重排，去掉「一堆方框按钮」的表格观感：标题行放任务名 + 类型/服务商胶囊、右侧运行状态点与开关、编辑/删除改文字按钮。
- 卡片主体改成只读键值（公网 IP / 获取方式 / TTL / WebHook），值去边框，IP 用等宽字体，点击仍可复制。
- 域名独立成行：域名 + 同步结果胶囊 + 最近检测时间右侧对齐，错误信息改为红色文字入口，历史记录仍在悬停气泡里。

### 0.1.12（2026-12-29）

- 登录成功后落在**总览**（`#status`），不再跳到设置页；刷新/直接访问也按 hash 回到对应页。

### 0.1.11（2026-12-29）

- 后台圆角整体柔化：控件 4px→6px、卡片 8px→12px，侧栏项与按钮更圆。
- 列表表格改为「卡片化」：外框圆角 + 1px 细边 + 极轻投影，去掉顶部/底部的硬线和方角。
- 状态标签、开关轨道改为胶囊圆角；弹窗、抽屉、下拉面板统一 10–12px 并裁切溢出。

### 0.1.10（2026-12-29）

- 新增 LuCI 应用 `openwrt/luci-app-mdns`：服务 → Mdns 页面可直接启停服务、改后台端口与配置路径、查看运行状态并跳转管理面板。
- LuCI 页面「服务操作」三个按钮并成一行（重启 / 启动 / 停止），执行中显示模态提示。

### 0.1.9（2026-12-29）

- ACME 证书支持自动续签：证书列表新增「自动续签 / 剩余 / 下次巡检」三列与开关，编辑弹窗可设提前续签天数（1–90，默认 30）。
- 续签调度重写：启动后 20s 首次巡检、平时每 5 分钟扫一次、到期才真正处理；成功 6 小时后复查，失败 30 分钟重试并写日志。
- 关闭自动续签的证书快到期时只把状态改为「待续签」并提示剩余天数，不会主动申请。
- 老配置自动迁移：缺 `AutoRenew`/`RenewDays` 时补 `true`/30；状态里新增 `LastRenew`、`NextCheck`、`RemainDays`。

### 0.1.7

- 侧栏品牌 Mark 由 `e` 改为 `M`；登录页改为顶部标签 + 整宽主按钮的 Windows 登录卡片。
- 按钮体系按 Fluent 重做：主按钮实心强调色，危险/成功/警告改为低调描边（悬停才填充），信息型徽标改中性灰底。
- 设置页卡片固定 720px、标签固宽 132px 左对齐；关于页信息卡统一为同规格白卡；开关关闭态改灰色。
- DDNS 任务卡片去掉网格边框改为行式分隔，开关换回标准样式。

### 后台界面改版（0.1.4 → 0.1.8，Windows 扁平化 Fluent 风格）

- 字体 Segoe UI Variable / Microsoft YaHei UI，窗口底色 #f3f3f3，面板纯白 + 1px #e5e5e5 分隔线，去掉所有渐变与投影。
- 主色改用 Windows 强调色 **#0f6cbd**，覆盖按钮 / 开关 / 输入框聚焦 / 侧栏选中态；控件圆角 4px、面板圆角 8px。
- 侧栏：品牌 Mark 改为 `M`，菜单项 36px 高，选中态浅蓝底 + 左侧 3px 强调块；顶栏压到 48px。
- 登录页改为 Windows 登录卡片：品牌在上、字段顶部标签、整宽主按钮。
- 按钮体系：主按钮实心强调色，危险/成功/警告改低调描边（悬停才填充），信息徽标改中性灰底。
- 设置页卡片固定 720px、标签固宽 132px 左对齐；关于页信息卡同规格白卡；总览页指标卡；日志页深色等宽终端。
- DDNS 任务卡片去掉网格边框，改为行式分隔；开关关闭态改灰色。

### 0.1.3（2026-12-29，本地开发中）

- 项目更名为 **Mdns**：Go module 路径改为 `github.com/18110512616/mdns`，程序名 / 后台标题 / 登录品牌 / 关于页统一显示 Mdns。
- 产物与 CI 命名同步：二进制 `mdns-linux-<arch>`，artifact `mdns-binaries`。
- ACME 客户端 UserAgent 同步为 `Mdns/<version>`。

### 0.1.2（2026-12-29，本地开发中）

- 后台界面改版：由上游 1.4.10 的顶部横向「菜单」下拉，改为**左侧竖向导航 + 顶部标题栏（面包屑 + 版本号）+ 内容区**的布局，导航默认展开、可一键折叠为图标栏。
- 分组重构为 总览 / 日志中心 / 动态域名（任务列表·服务设置）/ 反向代理（规则列表）/ 证书管理 / 设置 / 关于 / 退出登录，默认展开二级分组。
- 总览页重做：内存、CPU、协程、连接数、启动时间改为**卡片式指标网格**，去掉原先的纯文本行与 "Lucky" 字样。
- 列表空态：反向代理规则、DDNS 任务为空时显示占位提示，不再是一片空白。
- 登录页：独立卡片 + 品牌标识，居中显示。
- 进入原「设置 / 关于 / 日志」等页面时统一占满内容区，去掉各页自带的 90vh 高度与大边框。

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

## 小内存设备调优（<512MB RAM）

这台设备（G7615V2，415MB，无 swap、内核无 zram）实测经验：

```sh
# 1. 预留空闲页别太大（默认 16MB → 8MB）
echo 'vm.min_free_kbytes = 8192' > /etc/sysctl.d/13-memory.conf
sysctl -w vm.min_free_kbytes=8192

# 2. /tmp 是 tmpfs（吃内存），限容防被塞爆
mount -o remount,size=64M /tmp
# 持久化：/etc/rc.local 里加同一行

# 3. 部署二进制不要放 /tmp，直接写 /usr/bin/mdns.new 再 mv
```

- 进程内存实际大头通常是代理内核（xray 20MB）与 dnsmasq/chinadns-ng，mdns 自身 VmRSS ≈ 12–16MB（其中一半是二进制页缓存，可回收）。
- 不要给小内存路由加 swap 到 flash：写坏闪存，且收益有限。
- `top` 里 %VSZ 1.2GB 是 Go 的虚拟地址空间，不占物理内存，看 RSS。
