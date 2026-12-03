package storage

import (
	"errors"
	"testing"

	"e-commerce-backend/database/testdb"
	"e-commerce-backend/models"
)

func TestStudyKitAddsAllItemsOnceAndRechecksStockAndPrices(t *testing.T) {
	pool := testdb.Pool(t)
	ctx := t.Context()
	notebook := newLedgerProduct(t, pool, "a5-leather-notebook")
	annotation, err := CreateProductInDB(pool, models.Product{
		Name: "Book Annotation Kit", Slug: "book-annotation-kit", SellerID: notebook.SellerID,
		CategoryID: notebook.CategoryID, Price: 20, Currency: "NGN", IsActive: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	power, err := CreateProductInDB(pool, models.Product{
		Name: "Portable Charger", Slug: "iniu-20w-portable-charger-2-pack", SellerID: notebook.SellerID,
		CategoryID: notebook.CategoryID, Price: 30, Currency: "NGN", IsActive: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	stockCheckoutProduct(t, pool, notebook)
	stockCheckoutProduct(t, pool, annotation)
	buyer := mustUser(t, pool, "study-kit-shopper@example.com", models.RoleBuyer)
	cartID, err := GetOrCreateCartInDB(pool, buyer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := AddCartItemInDB(pool, cartID, notebook.ID, 2); err != nil {
		t.Fatal(err)
	}
	slots, err := GetStudyKit(ctx, pool)
	if err != nil || len(slots) != 3 || len(slots[2].Products) != 1 || slots[2].Products[0].StockAvailable != 0 {
		t.Fatalf("expected three catalog slots and a sold-out charger, got %+v (%v)", slots, err)
	}
	selection := models.StudyKitSelection{ProductIDs: []int{notebook.ID, annotation.ID, power.ID}, BudgetKobo: 6500, SubtotalKobo: 6000}
	if err := AddStudyKitToCart(ctx, pool, cartID, selection); !errors.Is(err, ErrStudyKitChanged) {
		t.Fatalf("expected the sold-out charger to block the add, got %v", err)
	}
	stockCheckoutProduct(t, pool, power)
	selection.SubtotalKobo = 5000
	if err := AddStudyKitToCart(ctx, pool, cartID, selection); !errors.Is(err, ErrStudyKitChanged) {
		t.Fatalf("expected an outdated subtotal to block the add, got %v", err)
	}
	cart, err := GetCartFromDB(pool, cartID)
	if err != nil || len(cart.Items) != 1 || cart.Items[0].Quantity != 2 {
		t.Fatalf("failed requests changed the existing bag: %+v (%v)", cart, err)
	}
	selection.SubtotalKobo = 6000
	for range 2 {
		if err := AddStudyKitToCart(ctx, pool, cartID, selection); err != nil {
			t.Fatal(err)
		}
	}
	cart, err = GetCartFromDB(pool, cartID)
	if err != nil || len(cart.Items) != 3 || cart.ItemCount != 4 || cart.Subtotal != 70 {
		t.Fatalf("expected one complete kit and the existing extra notebook, got %+v (%v)", cart, err)
	}
}
