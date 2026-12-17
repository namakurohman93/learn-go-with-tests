package pointers

import (
	"errors"
	"testing"
)

func TestWallet(t *testing.T) {
	t.Run("testing deposit", func(t *testing.T) {
		wallet := Wallet{}
		wallet.Deposit(Bitcoin(10))

		assertBalance(t, wallet, Bitcoin(10))
	})

	t.Run("testing withdraw", func(t *testing.T) {
		wallet := Wallet{}
		wallet.Deposit(Bitcoin(10))
		err := wallet.Withdraw(Bitcoin(5))

		assertNotError(t, err)
		assertBalance(t, wallet, Bitcoin(5))
	})

	t.Run("insufficient balance", func(t *testing.T) {
		initialBalance := Bitcoin(10)
		wallet := Wallet{initialBalance}
		err := wallet.Withdraw(Bitcoin(1000))

		assertError(t, err, ErrInsufficientBalance)
		assertBalance(t, wallet, initialBalance)
	})

	t.Run("ProcessWithdrawal insufficient balance", func(t *testing.T) {
		initialBalance := Bitcoin(10)
		wallet := Wallet{initialBalance}
		err := ProcessWithdrawal(&wallet, "abc-123", Bitcoin(100))

		assertError(t, err, ErrInsufficientBalance)
		assertBalance(t, wallet, initialBalance)
	})
}

func assertBalance(t *testing.T, w Wallet, want Bitcoin) {
	t.Helper()

	got := w.Balance()

	if got != want {
		t.Errorf("got %d want %d", got, want)
	}
}

func assertError(t *testing.T, got, want error) {
	t.Helper()

	if got == nil {
		t.Fatal("didn't get an error but wanted one")
	}

	if !errors.Is(got, want) {
		t.Errorf("got %q want %q", got, want)
	}
}

func assertNotError(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Errorf("got an error but didn't want one")
	}
}

func TestBitcoin(t *testing.T) {
	t.Run("test bitcoin", func(t *testing.T) {
		btc := Bitcoin(10)
		got := btc.String()
		want := "10 BTC"

		if got != want {
			t.Errorf("got %s want %s", got, want)
		}
	})
}
