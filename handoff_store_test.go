package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestHandoffSaveAndRecover(t *testing.T) {
	path := filepath.Join(t.TempDir(), "handoff.jsonl")
	id := Customer("s-1")
	one := HandoffContext{SessionID: id.SessionID, UserID: id.UserID, Tenant: id.Tenant, Intent: string(IntentOrder), Summary: "订单 O-1001 待查询", AllowedActions: []string{"read_owned_order"}}
	if err := SaveHandoff(path, one); err != nil {
		t.Fatal(err)
	}
	one.Summary = "顾客补充了物流问题"
	if err := SaveHandoff(path, one); err != nil {
		t.Fatal(err)
	}
	got, err := LoadHandoff(path, id)
	if err != nil || got.Summary != one.Summary {
		t.Fatal(got, err)
	}
	if _, err = LoadHandoff(path, Customer("s-2")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	other := id
	other.UserID = "u-2"
	if _, err = LoadHandoff(path, other); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("another user loaded this session", err)
	}
	other = id
	other.Tenant = "shop-b"
	if _, err = LoadHandoff(path, other); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("another tenant loaded this session", err)
	}
	if err = SaveHandoff(path, HandoffContext{}); err == nil {
		t.Fatal("empty session accepted")
	}
	bad := filepath.Join(t.TempDir(), "bad.jsonl")
	if err = os.WriteFile(bad, []byte("{bad}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = LoadHandoff(bad, id); err == nil {
		t.Fatal("corrupt row ignored")
	}
}
