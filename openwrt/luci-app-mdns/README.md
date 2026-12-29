# luci-app-mdns

Mdns（轻量 DDNS / 反向代理 / ACME）的 LuCI 应用，提供：

- 服务开关、后台端口、配置文件路径（UCI `mdns.main.*`）
- 运行状态显示、启动 / 停止 / 重启按钮
- 一键打开 Mdns 自己的 Web 面板

## 目录结构

```
root/etc/config/mdns                           UCI 默认配置
root/etc/init.d/mdns                           procd 服务脚本（调用 /usr/bin/mdns）
root/usr/share/luci/menu.d/luci-app-mdns.json  菜单项：服务 → Mdns
root/usr/share/rpcd/acl.d/luci-app-mdns.json   权限声明
htdocs/luci-static/resources/view/mdns/overview.js  JS 视图
```

## 依赖

- 二进制放在 `/usr/bin/mdns`（本仓库 `go build -tags adminweb` 的产物）
- LuCI 为 JS 版本（OpenWrt 21.02+ / ImmortalWrt / ZWRT 均适用），不需要 Lua 视图

## 装法（无 ipk 时可直接铺文件）

```sh
mkdir -p /usr/share/luci/menu.d /usr/share/rpcd/acl.d \
         /www/luci-static/resources/view/mdns /etc/mdns
cp root/etc/config/mdns /etc/config/mdns
cp root/etc/init.d/mdns /etc/init.d/mdns && chmod +x /etc/init.d/mdns
cp root/usr/share/luci/menu.d/luci-app-mdns.json /usr/share/luci/menu.d/
cp root/usr/share/rpcd/acl.d/luci-app-mdns.json /usr/share/rpcd/acl.d/
cp htdocs/luci-static/resources/view/mdns/overview.js /www/luci-static/resources/view/mdns/
/etc/init.d/rpcd reload
/etc/init.d/mdns enable && /etc/init.d/mdns restart
```

## 打包成 ipk / apk

把本目录放进 OpenWrt SDK 的 `package/` 下（同时提供 `mdns` 二进制包），随固件一起编译即可。
