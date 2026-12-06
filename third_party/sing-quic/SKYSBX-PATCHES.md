# Local sing-quic patches

Source: https://github.com/SagerNet/sing-quic/commit/9b628e33ef1b (v0.7.2-0.20261204043913-9b628e33ef1b, the version sing-box v1.14.8 pins)

The original LICENSE is retained. This small module is included here to keep the panel/node/core deployment self-contained; both core and node go.mod explicitly replace it with this directory. Dependency replace directives are not inherited by downstream Go modules.

Changes:

- Hysteria2 and TUIC credential lookup/replacement use a synchronized snapshot in `authstore`.
- Existing sessions retain their authenticated user identity and a revocation channel. Unchanged records preserve the channel; removing a credential or changing its owner/password closes it and terminates the old QUIC connection.
- Serialize per-session authentication; publish Hysteria2 authentication completion atomically before stream dispatch.

Validation: `go test -race ./authstore`, plus real Hysteria2/TUIC connection and revocation tests in skysbx-node. Do not replace this directory with unpatched upstream without updating those tests and the core user-update interface.
