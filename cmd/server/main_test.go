package main

import (
	"reflect"
	"testing"
)

func TestSplitRecipients(t *testing.T) {
	got := splitRecipients("alice@example.com, bob@example.com, ,carol@example.com")
	want := []string{"alice@example.com", "bob@example.com", "carol@example.com"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitRecipients() = %#v, want %#v", got, want)
	}
}

func TestFirstNonEmpty(t *testing.T) {
	got := firstNonEmpty("", "  ", " https://parcelwing.com ", "fallback")
	if got != "https://parcelwing.com" {
		t.Fatalf("firstNonEmpty() = %q", got)
	}
}
