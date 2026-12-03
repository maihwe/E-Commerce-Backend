package storage

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	"e-commerce-backend/models"
	"e-commerce-backend/utils"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrStudyKitSelection = errors.New("Choose one item for each part of the study kit.")
	ErrStudyKitBudget    = errors.New("The study kit must fit a valid budget.")
	ErrStudyKitChanged   = errors.New("The study kit has changed. Review the updated prices and stock.")
)

// Slugs match the catalog import on both local and hosted databases. Order
// within each slot is the suggested option followed by substitutes.
var studyKitSlots = []struct {
	key, label string
	slugs      []string
}{
	{"notebook", "Notebook", []string{"a5-leather-notebook", "surard-flexible-notebook", "eusoar-hardcover-spiral-notebook", "a5-spiral-notebooks-6-pack", "composition-notebooks-20-pack"}},
	{"annotation", "Annotation supplies", []string{"book-annotation-kit"}},
	{"power", "Portable power", []string{"iniu-20w-portable-charger-2-pack", "42800mah-power-bank"}},
}

func GetStudyKit(ctx context.Context, pool *pgxpool.Pool) ([]models.StudyKitSlot, error) {
	var slugs []string
	for _, slot := range studyKitSlots {
		slugs = append(slugs, slot.slugs...)
	}
	rows, err := pool.Query(ctx, `SELECT `+productColumns+` FROM products p
		WHERE p.slug = ANY($1) AND p.is_active AND p.currency = 'NGN'`, slugs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	products := make(map[string]models.Product, len(slugs))
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products[product.Slug] = product
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	slots := make([]models.StudyKitSlot, 0, len(studyKitSlots))
	for _, slot := range studyKitSlots {
		group := models.StudyKitSlot{Key: slot.key, Label: slot.label, Products: make([]models.Product, 0, len(slot.slugs))}
		for _, slug := range slot.slugs {
			if product, ok := products[slug]; ok {
				group.Products = append(group.Products, product)
			}
		}
		slots = append(slots, group)
	}
	return slots, nil
}

func AddStudyKitToCart(ctx context.Context, pool *pgxpool.Pool, cartID int, selection models.StudyKitSelection) error {
	if len(selection.ProductIDs) != len(studyKitSlots) {
		return ErrStudyKitSelection
	}
	if selection.BudgetKobo <= 0 || selection.SubtotalKobo < 0 || selection.SubtotalKobo > selection.BudgetKobo {
		return ErrStudyKitBudget
	}
	seen := make(map[int]bool, len(studyKitSlots))
	for _, id := range selection.ProductIDs {
		if id < 1 || id > math.MaxInt32 || seen[id] {
			return ErrStudyKitSelection
		}
		seen[id] = true
	}

	return withLockedCart(ctx, pool, cartID, func(tx pgx.Tx) error {
		// Match checkout's lock order. Read the inventory ledger in a fresh
		// statement after obtaining the locks so we see any committed sale.
		if _, err := tx.Exec(ctx, `SELECT id FROM products WHERE id = ANY($1) ORDER BY id FOR UPDATE`, selection.ProductIDs); err != nil {
			return err
		}
		var subtotal int64
		for index, id := range selection.ProductIDs {
			product, err := scanProduct(tx.QueryRow(ctx, `SELECT `+productColumns+` FROM products p WHERE p.id = $1`, id))
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrStudyKitChanged
			}
			if err != nil {
				return err
			}
			if !slices.Contains(studyKitSlots[index].slugs, product.Slug) {
				return ErrStudyKitSelection
			}
			if !product.IsActive || product.Currency != "NGN" {
				return ErrStudyKitChanged
			}
			var quantity int
			if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT quantity FROM cart_items WHERE cart_id = $1 AND product_id = $2), 0)`, cartID, id).Scan(&quantity); err != nil {
				return err
			}
			if product.StockAvailable < max(quantity, 1) {
				return fmt.Errorf("%w %s has insufficient stock.", ErrStudyKitChanged, product.Name)
			}
			subtotal += utils.ToKobo(product.Price)
		}
		if subtotal != selection.SubtotalKobo {
			return ErrStudyKitChanged
		}
		// A retry leaves selected items already in the bag at their current quantities.
		_, err := tx.Exec(ctx, `INSERT INTO cart_items (cart_id, product_id, quantity)
			SELECT $1, selected.id, 1 FROM unnest($2::integer[]) AS selected(id)
			ON CONFLICT (cart_id, product_id) DO NOTHING`, cartID, selection.ProductIDs)
		return err
	})
}
