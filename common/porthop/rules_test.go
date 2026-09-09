package porthop

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestRulesValidateAndStayScoped(t *testing.T) {
	for _, p := range []string{"0", "65536", "300-200", "1;flush ruleset", "1-10,5-20"} {
		if _, err := New("hy", 8443, p); err == nil {
			t.Errorf("accepted %q", p)
		}
	}
	r, err := New("hy; arbitrary user tag", 8443, "20000-30000,40000")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(r.script(), "arbitrary") || strings.Contains(r.script(), "flush ruleset") || !strings.Contains(r.script(), "fib daddr type local udp dport { 20000-30000, 40000 } redirect to :8443") {
		t.Fatal("unsafe or invalid rules")
	}
	disabled, err := New("hy", 8443, "")
	if err != nil || disabled.Start() != nil || disabled.Close() != nil {
		t.Fatal("disabled hopping needs no firewall")
	}
}

// Run only in a disposable network namespace, as configured by the CI job.
func TestNFTRulesLifecycle(t *testing.T) {
	if os.Getenv("SKYSBX_TEST_NFT") != "1" {
		t.Skip("requires isolated Linux network namespace")
	}
	r, err := New("lifecycle", 8443, "20000-30000")
	if err != nil {
		t.Fatal(err)
	}
	if err := run("add table inet skysbx_test_unrelated\n"); err != nil {
		t.Fatal(err)
	}
	defer run("delete table inet skysbx_test_unrelated\n")
	if err := r.Start(); err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Start(); err != nil {
		t.Fatalf("stale recovery: %v", err)
	}
	if err := exec.Command("nft", "list", "table", "inet", r.table).Run(); err != nil {
		t.Fatal("missing hopping rules")
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("nft", "list", "table", "inet", r.table).Run(); err == nil {
		t.Fatal("rules leaked after close")
	}
	if err := exec.Command("nft", "list", "table", "inet", "skysbx_test_unrelated").Run(); err != nil {
		t.Fatal("unrelated firewall removed")
	}
	if err := r.Start(); err != nil {
		t.Fatal(err)
	}
	if err := CleanupStale(); err != nil {
		t.Fatal(err)
	}
	r.installed = false
	if err := exec.Command("nft", "list", "table", "inet", r.table).Run(); err == nil {
		t.Fatal("stale rules survived startup cleanup")
	}
	if err := exec.Command("nft", "list", "table", "inet", "skysbx_test_unrelated").Run(); err != nil {
		t.Fatal("cleanup removed unrelated table")
	}
}
