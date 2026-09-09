package hysteria2

import (
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
	E "github.com/sagernet/sing/common/exceptions"
)

var _ adapter.UpdatableInbound[option.Hysteria2User] = (*Inbound)(nil)

// Names travel with authenticated sessions, so reordering users cannot change
// the owner of an existing QUIC connection.
func (h *Inbound) UpdateUsers(users []option.Hysteria2User) error {
	names := make([]string, 0, len(users))
	passwords := make([]string, 0, len(users))
	seen := map[string]bool{}
	for _, u := range users {
		if u.Password == "" || seen[u.Password] {
			return E.New("missing or duplicate hysteria2 credential")
		}
		seen[u.Password] = true
		names = append(names, u.Name)
		passwords = append(passwords, u.Password)
	}
	h.service.UpdateUsers(names, passwords)
	return nil
}
