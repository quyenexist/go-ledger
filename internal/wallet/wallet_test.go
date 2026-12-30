package wallet

import "testing"

func TestWalletValueCopy(t *testing.T) {
	source := Wallet{Balance: 100}
	copied := source
	copied.Balance -= 30
	if source.Balance != 100 || copied.Balance != 70 {
		t.Fatal("wallet values should be independent")
	}
}
