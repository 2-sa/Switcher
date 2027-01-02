package actionlog

import (
	"errors"
	"strings"
	"sync"
	"testing"
)

func TestSnapshotPruned_empty(t *testing.T) {
	Init()
	if got := SnapshotPruned(100, 300); got != "" {
		t.Fatalf("empty snapshot = %q, want empty", got)
	}
}

func TestSnapshotPruned_underLimit(t *testing.T) {
	Init()
	for i := 0; i < 50; i++ {
		Record("file:write", "path", "", nil)
	}
	got := SnapshotPruned(100, 300)
	if strings.Count(got, "\n") != 49 {
		t.Fatalf("expected 50 lines, got %d lines", strings.Count(got, "\n")+1)
	}
	if strings.Contains(got, "omitted") {
		t.Fatal("should not omit when under limit")
	}
}

func TestSnapshotPruned_overLimit(t *testing.T) {
	Init()
	for i := 0; i < 500; i++ {
		Record("file:write", "path", "", nil)
	}
	got := SnapshotPruned(100, 300)
	if !strings.Contains(got, "100 lines omitted") {
		t.Fatalf("expected omission marker, got:\n%s", got)
	}
	lines := strings.Split(got, "\n")
	if len(lines) != 100+1+300 {
		t.Fatalf("line count = %d, want %d", len(lines), 100+1+300)
	}
}

func TestRecord_failOutcome(t *testing.T) {
	Init()
	Record("registry:write", "HKCU\\Foo:Bar", "secret", errors.New("access denied"))
	got := SnapshotPruned(100, 300)
	if !strings.Contains(got, `outcome=fail`) || !strings.Contains(got, "access denied") {
		t.Fatalf("unexpected line: %q", got)
	}
}

func TestRecord_redactsLabelledSecretsButKeepsAccountIdentifiers(t *testing.T) {
	Init()
	Record(
		"steamguard:save",
		"accountID=76561198123456789 username=ordinary_username",
		`{"access_token":"ACTION_TOKEN_SENTINEL","account_name":"ordinary_username"}`,
		errors.New("wrapped: identity_secret=ACTION_ERROR_SENTINEL"),
	)
	got := SnapshotPruned(100, 300)
	for _, secret := range []string{"ACTION_TOKEN_SENTINEL", "ACTION_ERROR_SENTINEL"} {
		if strings.Contains(got, secret) {
			t.Fatalf("secret %q leaked in %q", secret, got)
		}
	}
	for _, public := range []string{"76561198123456789", "ordinary_username"} {
		if !strings.Contains(got, public) {
			t.Fatalf("public identifier %q was removed from %q", public, got)
		}
	}
}

func TestSnapshotPruned_badConditionsAndRedaction(t *testing.T) {
	Init()
	// Empty op becomes "unknown", secrets in op/target/value/err are all redacted on Record.
	Record("", "https://s.team/q/1/9999999999", "Authorization: Bearer SNAP_BEARER_SENTINEL", errors.New("password=SNAP_PASS_SENTINEL"))
	Record("op:token=SNAP_OP_SENTINEL", "target_basic", "authorization=Basic_SNAP_BASIC_SENTINEL", nil)
	for i := 0; i < 450; i++ {
		Record("file:write", `C:\Steam\loginusers.vdf`, "ordinary_username", nil)
	}
	Record("steam:qr", "steam://openurl/https://s.team/q/2/8888888888", "refresh_token=SNAP_TAIL_SENTINEL", nil)

	got := SnapshotPruned(DefaultPruneFirst, DefaultPruneLast)
	if !strings.Contains(got, "op=unknown") {
		t.Fatalf("expected empty op to normalize to unknown: %s", got)
	}
	if !strings.Contains(got, "53 lines omitted") {
		t.Fatalf("expected 53 lines omitted in snapshot")
	}
	for _, secret := range []string{
		"9999999999",
		"SNAP_BEARER_SENTINEL",
		"SNAP_PASS_SENTINEL",
		"SNAP_OP_SENTINEL",
		"SNAP_BASIC_SENTINEL",
		"8888888888",
		"SNAP_TAIL_SENTINEL",
	} {
		if strings.Contains(got, secret) {
			t.Fatalf("secret %q leaked in pruned snapshot", secret)
		}
	}

	// Negative bounds clamp to 0 and still return omission marker.
	clamped := SnapshotPruned(-5, -10)
	if !strings.Contains(clamped, "lines omitted") {
		t.Fatalf("expected omission marker for clamped bounds, got %q", clamped)
	}
}

func TestRecordAndSnapshotPruned_concurrent(t *testing.T) {
	Init()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				Record("file:write", "loginusers.vdf", "token=CONCURRENT_SECRET", nil)
				if i%25 == 0 {
					snap := SnapshotPruned(10, 20)
					if strings.Contains(snap, "CONCURRENT_SECRET") {
						t.Errorf("secret leaked during concurrent snapshot")
					}
				}
			}
		}()
	}
	wg.Wait()
}
