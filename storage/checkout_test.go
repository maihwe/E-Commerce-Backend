package storage

import (
	"context"
	"errors"
	"testing"
	"time"

	"e-commerce-backend/database/testdb"
	"e-commerce-backend/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

func pauseCheckout(t *testing.T, pool *pgxpool.Pool) func() {
	t.Helper()
	_, err := pool.Exec(context.Background(), `CREATE FUNCTION pause_checkout() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_advisory_xact_lock_shared(881372); RETURN NEW; END; $$; CREATE TRIGGER pause_checkout BEFORE INSERT ON orders FOR EACH ROW EXECUTE FUNCTION pause_checkout()`)
	if err != nil {
		t.Fatal(err)
	}
	connection, err := pool.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := connection.Exec(context.Background(), `SELECT pg_advisory_lock(881372)`); err != nil {
		connection.Release()
		t.Fatal(err)
	}
	unlocked := false
	unlock := func() {
		if !unlocked {
			unlocked = true
			connection.Exec(context.Background(), `SELECT pg_advisory_unlock(881372)`)
			connection.Release()
		}
	}
	t.Cleanup(unlock)
	return unlock
}

func waitForCheckoutLocks(t *testing.T, pool *pgxpool.Pool, want int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var count int
		if err := pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM pg_stat_activity WHERE datname=current_database() AND wait_event IN ('advisory','transactionid')`).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count >= want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("checkout requests did not reach the expected locking barrier")
}

func stockCheckoutProduct(t *testing.T, pool *pgxpool.Pool, product models.Product) {
	t.Helper()
	if _, err := AddInventoryMovementInDB(pool, models.InventoryMovement{ProductID: product.ID, QuantityChange: 10, Reason: models.MovementRestock}); err != nil {
		t.Fatal(err)
	}
}

func TestCheckoutDoesNotRereadConcurrentCartChanges(t *testing.T) {
	pool := testdb.Pool(t)
	product := newLedgerProduct(t, pool, "checkout-widget")
	stockCheckoutProduct(t, pool, product)
	buyer := mustUser(t, pool, "checkout-buyer@example.com", models.RoleBuyer)
	cartID, err := GetOrCreateCartInDB(pool, buyer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := AddCartItemInDB(pool, cartID, product.ID, 1); err != nil {
		t.Fatal(err)
	}
	unlock := pauseCheckout(t, pool)
	defer unlock()
	type result struct {
		order models.Order
		err   error
	}
	placed := make(chan result, 1)
	go func() { order, err := CreateOrderFromCartInDB(pool, buyer.ID, ""); placed <- result{order, err} }()
	waitForCheckoutLocks(t, pool, 1)
	type mutation struct {
		updated bool
		err     error
	}
	edited := make(chan mutation, 1)
	go func() {
		updated, err := SetCartItemQuantityInDB(pool, cartID, product.ID, 3)
		edited <- mutation{updated, err}
	}()
	waitForCheckoutLocks(t, pool, 2)
	unlock()
	checkout := <-placed
	if checkout.err != nil {
		t.Fatal(checkout.err)
	}
	change := <-edited
	if change.err != nil {
		t.Fatal(change.err)
	}
	if change.updated {
		t.Fatal("an edit should not change the cart line cleared by checkout")
	}
	order := checkout.order
	if order.Subtotal != 10 || len(order.Items) != 1 || order.Items[0].Quantity != 1 || order.Items[0].LineTotal != 10 {
		t.Fatalf("order totals disagree with its frozen lines: %+v", order)
	}
}

func TestConcurrentCheckoutsRespectCouponUsageLimit(t *testing.T) {
	pool := testdb.Pool(t)
	first := newLedgerProduct(t, pool, "coupon-widget-one")
	stockCheckoutProduct(t, pool, first)
	second, err := CreateProductInDB(pool, models.Product{SellerID: first.SellerID, CategoryID: first.CategoryID, Name: "Second Widget", Slug: "coupon-widget-two", Price: 10, Currency: "NGN", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	stockCheckoutProduct(t, pool, second)
	buyers := []models.User{mustUser(t, pool, "coupon-one@example.com", models.RoleBuyer), mustUser(t, pool, "coupon-two@example.com", models.RoleBuyer)}
	for i, product := range []models.Product{first, second} {
		cart, err := GetOrCreateCartInDB(pool, buyers[i].ID)
		if err != nil {
			t.Fatal(err)
		}
		if err := AddCartItemInDB(pool, cart, product.ID, 1); err != nil {
			t.Fatal(err)
		}
	}
	limit := 1
	coupon, err := CreateCouponInDB(pool, models.Coupon{Code: "ONCE", DiscountType: models.DiscountFixed, DiscountValue: 1, MaxUses: &limit, IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	unlock := pauseCheckout(t, pool)
	defer unlock()
	results := make(chan error, 2)
	for _, buyer := range buyers {
		go func(id int) { _, err := CreateOrderFromCartInDB(pool, id, "ONCE"); results <- err }(buyer.ID)
	}
	waitForCheckoutLocks(t, pool, 2)
	unlock()
	success, rejected := 0, 0
	for range buyers {
		err := <-results
		if err == nil {
			success++
		} else if errors.Is(err, ErrCouponRejected) {
			rejected++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || rejected != 1 {
		t.Fatalf("successful=%d rejected=%d, want one each", success, rejected)
	}
	coupon, err = GetCouponByIDFromDB(pool, coupon.ID)
	if err != nil {
		t.Fatal(err)
	}
	if coupon.UsedCount != 1 {
		t.Fatalf("coupon used %d times, want one", coupon.UsedCount)
	}
}
