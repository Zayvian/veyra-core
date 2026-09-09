package tuic

import (
	"github.com/gofrs/uuid/v5"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
	E "github.com/sagernet/sing/common/exceptions"
)

var _ adapter.UpdatableInbound[option.TUICUser] = (*Inbound)(nil)

func (h *Inbound) UpdateUsers(users []option.TUICUser) error {
	names := make([]string, 0, len(users))
	ids := make([][16]byte, 0, len(users))
	passwords := make([]string, 0, len(users))
	seen := map[[16]byte]bool{}
	for _, u := range users {
		id, err := uuid.FromString(u.UUID)
		if err != nil {
			return E.Cause(err, "invalid tuic uuid")
		}
		if u.Password == "" || seen[id] {
			return E.New("missing or duplicate tuic credential")
		}
		seen[id] = true
		names = append(names, u.Name)
		ids = append(ids, id)
		passwords = append(passwords, u.Password)
	}
	h.server.UpdateUsers(names, ids, passwords)
	return nil
}
