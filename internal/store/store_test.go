package store

import (
	"context"
	"testing"

	"github.com/flthibaud/clean-mails/internal/store/db"
)

func TestOpenMigratesAndCascades(t *testing.T) {
	ctx := context.Background()
	s, err := OpenDSN(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	acc, err := s.CreateAccount(ctx, db.CreateAccountParams{
		Provider:  "gmail",
		Email:     "me@example.com",
		TokenBlob: []byte{1, 2, 3},
		Scopes:    "gmail.readonly",
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO senders (account_id, address, domain) VALUES (?, 'news@shop.example', 'shop.example')`,
		acc.ID); err != nil {
		t.Fatal(err)
	}

	accounts, err := s.ListAccounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 1 || accounts[0].Email != "me@example.com" {
		t.Fatalf("unexpected accounts: %+v", accounts)
	}

	if err := s.DeleteAccount(ctx, acc.ID); err != nil {
		t.Fatal(err)
	}

	var n int
	if err := s.DB.QueryRowContext(ctx, `SELECT count(*) FROM senders`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("senders not deleted by cascade: %d left", n)
	}
}

func TestProviderCheckConstraint(t *testing.T) {
	ctx := context.Background()
	s, err := OpenDSN(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	_, err = s.CreateAccount(ctx, db.CreateAccountParams{
		Provider: "yahoo", Email: "x@y.z", TokenBlob: []byte{0},
	})
	if err == nil {
		t.Fatal("expected CHECK constraint error for unknown provider")
	}
}
