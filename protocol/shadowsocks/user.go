package shadowsocks

import (
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common"
)

// Compile-time guarantee that the engine's UpdatableShadowsocksInbound type
// assertion succeeds. Without this, a signature drift would silently downgrade
// Shadowsocks user changes to a no-op instead of failing the build.
var _ adapter.UpdatableShadowsocksInbound = (*MultiInbound)(nil)

// UpdateUsersByOptions hot-swaps the shadowsocks user set (with passwords) on a
// running MultiInbound without restarting the listener.
//
// Since upstream 1.14.x the service carries each user's name next to its index
// (multiUser), so the connection path no longer reads a separate user slice and
// a swap cannot misattribute or crash a connection that arrives mid-update. The
// name snapshot this fork used to keep for that is no longer needed.
func (h *MultiInbound) UpdateUsersByOptions(users []option.ShadowsocksUser) error {
	return h.service.UpdateUsersWithPasswords(
		common.MapIndexed(users, func(index int, user option.ShadowsocksUser) multiUser {
			return multiUser{index: index, name: user.Name}
		}),
		common.Map(users, func(user option.ShadowsocksUser) string {
			return user.Password
		}),
	)
}
