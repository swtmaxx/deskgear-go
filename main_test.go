package main

import "testing"

func TestEmbeddedIconPresent(t *testing.T) {
	if len(embeddedIconPNG) == 0 {
		t.Fatal("embedded icon.png should not be empty")
	}
}
