// Package porthop redirects a Hysteria2 UDP port set to one QUIC listener.
package porthop

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type Rules struct {
	table     string
	ports     string
	target    uint16
	installed bool
}

func New(tag string, target uint16, ports string) (*Rules, error) {
	if ports == "" {
		return nil, nil
	}
	if target == 0 || len(ports) > 512 {
		return nil, fmt.Errorf("invalid hopping ports")
	}
	var normalized []string
	var ranges [][2]int
	for _, part := range strings.Split(ports, ",") {
		bounds := strings.Split(strings.TrimSpace(part), "-")
		if len(bounds) > 2 {
			return nil, fmt.Errorf("invalid hopping range")
		}
		low, err := strconv.Atoi(bounds[0])
		if err != nil || low < 1 || low > 65535 {
			return nil, fmt.Errorf("invalid hopping port")
		}
		high := low
		if len(bounds) == 2 {
			high, err = strconv.Atoi(bounds[1])
		}
		if err != nil || high < low || high > 65535 {
			return nil, fmt.Errorf("invalid hopping range")
		}
		for _, r := range ranges {
			if low <= r[1] && high >= r[0] {
				return nil, fmt.Errorf("overlapping hopping ranges")
			}
		}
		ranges = append(ranges, [2]int{low, high})
		text := strconv.Itoa(low)
		if high != low {
			text += "-" + strconv.Itoa(high)
		}
		normalized = append(normalized, text)
	}
	hash := sha256.Sum256([]byte(tag))
	return &Rules{table: fmt.Sprintf("skysbx_hop_%x", hash[:8]), ports: strings.Join(normalized, ", "), target: target}, nil
}

// Each inbound owns one table. Replacing that table atomically also recovers
// stale rules after an unclean exit, without flushing other firewall rules.
func (r *Rules) script() string {
	return fmt.Sprintf(`add table inet %s
delete table inet %s
add table inet %s
add chain inet %s prerouting { type nat hook prerouting priority dstnat; policy accept; }
add rule inet %s prerouting fib daddr type local udp dport { %s } redirect to :%d
`, r.table, r.table, r.table, r.table, r.table, r.ports, r.target)
}

func (r *Rules) Start() error {
	if r == nil {
		return nil
	}
	if runtime.GOOS != "linux" {
		return fmt.Errorf("hysteria2 port hopping requires Linux and nftables")
	}
	if err := run(r.script()); err != nil {
		return err
	}
	r.installed = true
	return nil
}

func (r *Rules) Close() error {
	if r == nil || !r.installed {
		return nil
	}
	if err := run("delete table inet " + r.table + "\n"); err != nil {
		return err
	}
	r.installed = false
	return nil
}

func run(script string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "nft", "-f", "-")
	cmd.Stdin = strings.NewReader(script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("hysteria2 hopping rules (nftables and CAP_NET_ADMIN required): %w: %s", err, output)
	}
	return nil
}

// CleanupStale is called once by the node daemon before accepting config.
// A crash may leave rules for an inbound removed while the node was offline.
// Only tables in this daemon's reserved namespace are eligible for removal.
func CleanupStale() error {
	if runtime.GOOS != "linux" {
		return nil
	}
	if _, err := exec.LookPath("nft"); err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "nft", "-j", "list", "tables").Output()
	if err != nil {
		return fmt.Errorf("inspect stale hopping rules: %w", err)
	}
	var response struct {
		NFTables []struct {
			Table *struct {
				Family string `json:"family"`
				Name   string `json:"name"`
			} `json:"table"`
		} `json:"nftables"`
	}
	if err := json.Unmarshal(output, &response); err != nil {
		return err
	}
	reserved := regexp.MustCompile(`^skysbx_hop_[0-9a-f]{16}$`)
	var script strings.Builder
	for _, item := range response.NFTables {
		if item.Table != nil && item.Table.Family == "inet" && reserved.MatchString(item.Table.Name) {
			fmt.Fprintf(&script, "delete table inet %s\n", item.Table.Name)
		}
	}
	if script.Len() == 0 {
		return nil
	}
	return run(script.String())
}
