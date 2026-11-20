package storage

import (
	"context"
	"testing"
	"time"

	"e-commerce-backend/database/testdb"
	"e-commerce-backend/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRepeatedPaymentVerificationNeedsOnlyOneConnection(t *testing.T) {
	pool := testdb.Pool(t)
	product := newLedgerProduct(t, pool, "verification-widget")
	stockCheckoutProduct(t, pool, product)
	fixture := placeOrderFor(t, pool, product.ID, "verification-buyer@example.com", "verification-reference")
	config := pool.Config()
	config.MaxConns = 1
	limited, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(limited.Close)
	first, err := ConfirmPaymentByReferenceInDB(limited, fixture.reference, fixture.amountKobo, "First verification")
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		order models.Order
		err   error
	}
	results := make(chan result, 1)
	go func() {
		order, err := ConfirmPaymentByReferenceInDB(limited, fixture.reference, fixture.amountKobo, "Repeated verification")
		results <- result{order, err}
	}()
	select {
	case repeat := <-results:
		if repeat.err != nil {
			t.Fatal(repeat.err)
		}
		if repeat.order.ID != first.ID || repeat.order.Status != models.OrderPaid {
			t.Fatal("repeat verification should return the already-paid order")
		}
	case <-time.After(3 * time.Second):
		// Closing the pool cancels waiting acquires so a regression cannot
		// leave the test's connection and cleanup blocked indefinitely.
		limited.Close()
		t.Fatal("repeat verification blocked waiting for a spare connection")
	}
	if stock := currentStock(t, pool, product.ID); stock != 9 {
		t.Fatalf("stock %d, want 9", stock)
	}
}
