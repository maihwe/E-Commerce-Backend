package storage

import (
	"context"
	"fmt"

	"e-commerce-backend/models"
	"e-commerce-backend/utils"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The order lock serializes initialization across processes. The provider's
// client has a bounded timeout; the URL and reference commit together before
// the shopper receives either. Subsequent requests resume the same checkout.
func InitializeOrderPaymentInDB(pool *pgxpool.Pool, ctx context.Context, orderID, buyerID int, initialize func(string, int64) (string, error)) (models.PaymentTarget, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return models.PaymentTarget{}, err
	}
	defer tx.Rollback(context.Background())
	var target models.PaymentTarget
	var status string
	var total float64
	err = tx.QueryRow(ctx, `SELECT id, status, total, COALESCE(payment_reference, ''), payment_authorization_url FROM orders WHERE id=$1 AND buyer_id=$2 FOR UPDATE`, orderID, buyerID).Scan(&target.OrderID, &status, &total, &target.Reference, &target.AuthorizationURL)
	if err != nil {
		return target, ErrOrderNotFound
	}
	if status != models.OrderPending {
		return target, ErrInvalidTransition
	}
	target.AmountKobo = utils.ToKobo(total)
	if target.AuthorizationURL != "" {
		return target, tx.Commit(ctx)
	}
	if target.Reference != "" {
		return target, fmt.Errorf("%w: check the existing payment before starting another", ErrInvalidTransition)
	}
	target.Reference, err = utils.GeneratePaymentReference(orderID)
	if err != nil {
		return target, err
	}
	target.AuthorizationURL, err = initialize(target.Reference, target.AmountKobo)
	if err != nil {
		return target, err
	}
	_, err = tx.Exec(ctx, `UPDATE orders SET payment_reference=$1, payment_authorization_url=$2, updated_at=NOW() WHERE id=$3`, target.Reference, target.AuthorizationURL, orderID)
	if err != nil {
		return target, err
	}
	return target, tx.Commit(ctx)
}
