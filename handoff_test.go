package main

import (
	"strings"
	"testing"
)

func TestHandoffOnlyCarriesNeededFields(t *testing.T) {
	id := Identity{SessionID: "s-1", UserID: "u-1", Tenant: "shop-a", Role: RoleCustomer}
	orderReply := OrderReply(Orders(), id, "O-1001")
	route := RouteSingle(IntentOrder)
	record, err := BuildHandoff(id, route, orderReply)
	if err != nil {
		t.Fatal(err)
	}
	if record.SessionID != "s-1" || record.UserID != "u-1" || record.Tenant != "shop-a" || record.Intent != "order" || len(record.AllowedActions) != 1 || record.AllowedActions[0] != "read_owned_order" || len(record.Facts) != 2 {
		t.Fatal(record)
	}
	if record.Summary == orderReply.Text || containsString(record.Summary, "O-1001") || containsString(record.Summary, "SF123") {
		t.Fatal(record.Summary)
	}
	orderReply.Citations[0].Value = "mutated-after-handoff"
	if record.Facts[0].Value == "mutated-after-handoff" {
		t.Fatal("handoff facts share the caller citation slice")
	}
	other := id
	other.UserID = "u-2"
	if _, err = BuildHandoff(other, route, OrderReply(Orders(), other, "O-1001")); err == nil {
		t.Fatal("unauthorized order facts accepted")
	}
	if _, err = BuildHandoff(id, route, Stop("订单不可用")); err == nil {
		t.Fatal("blocked order facts accepted")
	}
	if _, err = BuildHandoff(id, RouteSingle(IntentProduct), Reply{}); err == nil {
		t.Fatal("product handoff without citations accepted")
	}
	if _, err = BuildHandoff(id, RouteSingle(IntentStock), Reply{}); err == nil {
		t.Fatal("stock handoff without citations accepted")
	}
	if _, err = BuildHandoff(Identity{}, route, orderReply); err == nil {
		t.Fatal("empty identity accepted")
	}
	complaint := RouteSingle(IntentComplaint)
	record, err = BuildHandoff(id, complaint, Reply{})
	if err != nil || len(record.AllowedActions) != 1 || record.AllowedActions[0] != "request_human_review" {
		t.Fatal(record, err)
	}
	manual, err := BuildHumanReview(id, IntentOrder, "facts_blocked")
	if err != nil || manual.UserID != id.UserID || manual.Tenant != id.Tenant || len(manual.AllowedActions) != 1 || strings.Contains(manual.Summary, "O-1001") || strings.Contains(manual.Summary, "SF123") {
		t.Fatal(manual, err)
	}
	if _, err = BuildHumanReview(Identity{}, IntentUnknown, "model_failed"); err == nil {
		t.Fatal("human review accepted missing identity")
	}
}
