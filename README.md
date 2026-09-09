# skysbx-core · zayvian-lee 二次开发版

基于 [kosje/skysbx-core](https://github.com/kosje/skysbx-core)，继续保留原 GPL-3.0 许可证和上游说明。

新增 Hysteria2/TUIC 用户热更新、稳定的会话用户身份和撤销通知；Hysteria2 可用 `skysbx_hop_ports` 配置 Linux UDP 跳跃范围。

本地维护的 sing-quic 补丁与来源见 [SKYSBX-PATCHES.md](third_party/sing-quic/SKYSBX-PATCHES.md)。必须保留根 go.mod 和节点 go.mod 中对应的 replace 指令。

配套 [zayvian-lee/skysbx-node](https://github.com/zayvian-lee/skysbx-node)。此版本不隶属于 SagerNet；问题请提交到本 fork。

下面保留 kosje fork 的原始说明，其修改数量描述的是二次开发之前的基线。

---

# skysbx-core

A fork of [sing-box](https://github.com/SagerNet/sing-box) **v1.14.0**, carrying
eight patched files (~180 lines) so that inbound user sets can be changed
without restarting the listener. Everything else is upstream, untouched.

**This project is not affiliated with or endorsed by the sing-box project.
Do not report issues with this fork to them.**

It exists to be compiled into [`skysbx-node`](https://github.com/kosje/skysbx-node),
which embeds it rather than running it as a separate process. There is no
separate core version to manage: rebuilding the node is what upgrades it.

The complete diff against upstream, why each patch is there, and how to rebase
it onto a newer sing-box, are in [`MODIFICATIONS.md`](MODIFICATIONS.md).

Upstream's own README follows.

---

# sing-box

The universal proxy platform.

[![Packaging status](https://repology.org/badge/vertical-allrepos/sing-box.svg)](https://repology.org/project/sing-box/versions)

## Documentation

https://sing-box.sagernet.org

## License

```
Copyright (C) 2022 by nekohasekai <contact-sagernet@sekai.icu>

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program. If not, see <http://www.gnu.org/licenses/>.

In addition, no derivative work may use the name or imply association
with this application without prior consent.
```
