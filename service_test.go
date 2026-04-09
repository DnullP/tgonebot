package tgonebot

import "testing"

func TestDefaultAllowedUpdatesReturnsCopy(t *testing.T) {
	updates := DefaultAllowedUpdates()
	updates[0] = "mutated"

	second := DefaultAllowedUpdates()
	if second[0] == "mutated" {
		t.Fatalf("expected DefaultAllowedUpdates to return a copy")
	}
}

func TestNewHTTPClientRejectsInvalidProxy(t *testing.T) {
	if _, err := NewHTTPClient("://bad proxy"); err == nil {
		t.Fatalf("expected invalid proxy to return an error")
	}
}
