# skysbx-core

由 **kosje** 开发，我二次开发的 skysbx 配套协议内核，供 [skysbx-node](https://github.com/zayvian-lee/skysbx-node) 编译使用。

[![Core CI](https://github.com/zayvian-lee/skysbx-core/actions/workflows/skysbx.yml/badge.svg)](https://github.com/zayvian-lee/skysbx-core/actions/workflows/skysbx.yml)

**普通使用者不需要单独安装、启动或更新本仓库。** 从 [面板 README](https://github.com/zayvian-lee/skysbx-panel) 完成面板安装、节点接入、协议配置和订阅导入即可。节点的安装/更新脚本会自动拉取并编译本内核。

## 本仓库负责什么

- 为配套节点提供代理协议实现和按用户流量统计接口。
- 提供用户热更新接口，减少添加、删除用户时的监听器重启。
- HY2 / TUIC 会话保留稳定的认证身份；撤销或修改凭据会关闭对应旧会话。
- HY2 可使用 `skysbx_hop_ports` 管理 Linux nftables UDP 重定向。
- 保留经过修改的 sing-quic 模块，提供并发安全的认证表和撤销通知。

节点倍率、用户套餐、中文名称和订阅页面由面板管理，不在内核里配置。TUIC 当前没有自动端口跳跃功能。

## 安装与更新关系

```text
skysbx-panel：配置、用户、计费、订阅
       ↓ HTTPS / WebSocket
skysbx-node：节点程序
       └── 编译内置 skysbx-core
                └── 本仓库 third_party/sing-quic
```

更新内核的方法是在节点服务器运行节点安装入口的 `--upgrade`，而不是下载一个独立的 core 程序：

```bash
# root SSH 终端；先备份，节点更新会短暂断连
curl -fL https://raw.githubusercontent.com/zayvian-lee/skysbx-node/main/install.sh -o /tmp/skysbx-node-install.sh
sh /tmp/skysbx-node-install.sh --upgrade
```

完整说明：[节点安装与更新](https://github.com/zayvian-lee/skysbx-node)、[旧版迁移](https://github.com/zayvian-lee/skysbx-panel/blob/main/docs/UPGRADE.md)、[备份与恢复](https://github.com/zayvian-lee/skysbx-panel/blob/main/docs/BACKUP.md)。

## 开发构建

部署构建使用 Go 1.26.5。目录关系必须保持：

```text
workspace/
├── skysbx-node/
└── skysbx-core/
    └── third_party/sing-quic/
```

```bash
git clone https://github.com/zayvian-lee/skysbx-core.git
git clone https://github.com/zayvian-lee/skysbx-node.git
cd skysbx-node
CGO_ENABLED=0 go build -trimpath \
  -tags 'with_clash_api,with_v2ray_api,with_utls,with_acme,with_quic' \
  -o skysbx-node ./cmd/node
```

节点 go.mod 同时替换 core 和 sing-quic；Go 不继承依赖模块的 replace，不能删除节点的第二条替换。现有模块路径用于源码兼容，不代表安装器会从原模块仓库获取这份内核。

## 测试与限制

在本仓库运行：

```bash
go test -tags with_quic ./common/porthop ./protocol/hysteria2 ./protocol/tuic
cd third_party/sing-quic
go test -race ./authstore
```

`-race` 需要支持的环境和 C 编译器。真实 QUIC 会话、热更新、流量归属和撤销测试在节点仓库。Core CI 在隔离 Linux 网络空间中验证 nftables 规则生命周期，避免影响主机现有规则。

启用 HY2 跳端口要求 Linux、nftables 和 `CAP_NET_ADMIN`。保留 `skysbx_hop_<16位十六进制>` 表命名空间给单个节点实例，不用于其他防火墙规则。规则只重定向端口，云安全组和本机防火墙仍需按面板说明放行。

当前改动概览见 [CHANGES.md](CHANGES.md)，更早接口改动的技术记录见 [MODIFICATIONS.md](MODIFICATIONS.md)。

## 项目维护

本版本问题提交到 [本仓库 Issues](https://github.com/zayvian-lee/skysbx-core/issues)，包含配套节点版本和脱敏日志。许可证和来源见 [LICENSE](LICENSE)、[NOTICE.md](NOTICE.md)。
