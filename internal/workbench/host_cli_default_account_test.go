package workbench

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIKeepsTheArchivedDefaultConfiguration(t *testing.T) {
	s := testServer(t)
	id, hosted := strings.Repeat("a", 24), strings.Repeat("b", 24)
	const email, org = "archived@example.org", "home"
	account := claudeAccount{ID: id, ProfileID: hosted, Source: "managed", Email: email, Organization: org, Status: "ready"}
	if err := s.saveClaudeAccounts(claudeAccountList{Accounts: []claudeAccount{account}}); err != nil {
		t.Fatal(err)
	}
	subject := account.subject()
	probes := 0
	s.claudeAccounts.probe = func(_ context.Context, guest string) (claudeGuestSnapshot, error) {
		probes++
		if guest != "default" {
			t.Fatalf("probed %s", guest)
		}
		return claudeGuestSnapshot{LoggedIn: true, Email: "Archived@example.org", Organization: org}, nil
	}
	got, err := s.cliDefaultAccount(context.Background(), "/project")
	if err != nil || got != (claudeSelection{ID: id, GuestID: "default", Subject: subject}) || probes != 1 {
		t.Fatalf("archived default = %+v probes=%d %v", got, probes, err)
	}

	s.claudeAccounts.probe = func(context.Context, string) (claudeGuestSnapshot, error) {
		return claudeGuestSnapshot{}, nil
	}
	got, err = s.cliDefaultAccount(context.Background(), "/project")
	if err != nil || got.ID != id || got.GuestID != hosted || got.Subject != subject {
		t.Fatalf("signed-out default = %+v %v", got, err)
	}

	s.claudeAccounts.probe = func(context.Context, string) (claudeGuestSnapshot, error) {
		return claudeGuestSnapshot{LoggedIn: true, Email: "other@example.org", Organization: org}, nil
	}
	got, err = s.cliDefaultAccount(context.Background(), "/project")
	if err != nil || got.GuestID != hosted {
		t.Fatalf("different default identity = %+v %v", got, err)
	}

	s.claudeAccounts.probe = func(context.Context, string) (claudeGuestSnapshot, error) {
		return claudeGuestSnapshot{}, errors.New("guest unavailable")
	}
	got, err = s.cliDefaultAccount(context.Background(), "/project")
	if err != nil || got.GuestID != hosted {
		t.Fatalf("unreadable default = %+v %v", got, err)
	}

	if err := os.WriteFile(filepath.Join(s.profile, "host-cli-account.json"), []byte(`{"id":"`+id+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	probes = 0
	s.claudeAccounts.probe = func(context.Context, string) (claudeGuestSnapshot, error) {
		probes++
		return claudeGuestSnapshot{LoggedIn: true, Email: email, Organization: org}, nil
	}
	got, err = s.cliDefaultAccount(context.Background(), "/project")
	if err != nil || probes != 0 || got.GuestID != hosted {
		t.Fatalf("explicit account = %+v probes=%d %v", got, probes, err)
	}
	if err := os.Remove(filepath.Join(s.profile, "host-cli-account.json")); err != nil {
		t.Fatal(err)
	}

	original := account
	original.Source, original.ProfileID = "default", ""
	if err := s.saveClaudeAccounts(claudeAccountList{Accounts: []claudeAccount{original}}); err != nil {
		t.Fatal(err)
	}
	probes = 0
	got, err = s.cliDefaultAccount(context.Background(), "/project")
	if err != nil || probes != 0 || got.GuestID != "default" || got.ID != id {
		t.Fatalf("unarchived default = %+v probes=%d %v", got, probes, err)
	}

	other := claudeAccount{ID: strings.Repeat("c", 24), ProfileID: strings.Repeat("d", 24), Source: "managed", Email: "other@example.org", Status: "ready"}
	if err := s.saveClaudeAccounts(claudeAccountList{Accounts: []claudeAccount{account, other}}); err != nil {
		t.Fatal(err)
	}
	probes = 0
	if _, err = s.cliDefaultAccount(context.Background(), "/project"); !errors.Is(err, errNoClaudeAllocation) || probes != 0 {
		t.Fatalf("two unscheduled accounts = %v probes=%d", err, probes)
	}
}
