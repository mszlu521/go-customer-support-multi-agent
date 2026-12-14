package main

import "testing"

func TestOrderOwner(t *testing.T) {
	book := Orders()
	owner := Customer("s-1")
	stranger := owner
	stranger.UserID = "u-2"
	stranger.SessionID = "s-2"
	good := OrderReply(book, owner, " O-1001 ")
	bad := OrderReply(book, stranger, "O-1001")
	missing := OrderReply(book, owner, "O-9999")
	if good.Blocked || !containsString(good.Text, "SF123") || len(good.Citations) != 2 {
		t.Fatal(good)
	}
	if !bad.Blocked || !bad.NeedsHuman || len(bad.Citations) != 0 {
		t.Fatal(bad)
	}
	if !missing.Blocked || !missing.NeedsHuman {
		t.Fatal(missing)
	}
	otherTenantOwner := Identity{SessionID: "s-3", UserID: "u-2", Tenant: "shop-b", Role: RoleCustomer}
	otherTenantOrder := OrderReply(book, otherTenantOwner, "O-1001")
	if otherTenantOrder.Blocked || !containsString(otherTenantOrder.Text, "YT456") {
		t.Fatal(otherTenantOrder)
	}
	wrongTenantOwner := Identity{SessionID: "s-4", UserID: "u-1", Tenant: "shop-b", Role: RoleCustomer}
	wrongTenant := OrderReply(book, wrongTenantOwner, "O-1001")
	if !wrongTenant.Blocked || len(wrongTenant.Citations) != 0 {
		t.Fatal(wrongTenant)
	}
}
func containsString(s, w string) bool {
	for i := 0; i+len(w) <= len(s); i++ {
		if s[i:i+len(w)] == w {
			return true
		}
	}
	return false
}
