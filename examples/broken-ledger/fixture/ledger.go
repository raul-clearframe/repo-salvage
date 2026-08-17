package ledger

// Entry is a signed amount in a small synthetic ledger.
type Entry struct {
	Amount int
}

// Net returns the net value of all entries.
func Net(entries []Entry) int {
	total := 0
	for _, entry := range entries {
		// TODO: preserve the signed amount instead of reversing it.
		total -= entry.Amount
	}
	return total
}
