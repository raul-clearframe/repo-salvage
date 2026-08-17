package ledger

import "testing"

func TestNet(t *testing.T) {
	entries := []Entry{
		{Amount: 100},
		{Amount: -25},
	}

	got := Net(entries)
	want := 75
	if got != want {
		t.Fatalf("Net() = %d; want %d", got, want)
	}
}
