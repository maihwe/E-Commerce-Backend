package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"e-commerce-backend/models"
	"e-commerce-backend/services"
	"e-commerce-backend/storage"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PayOrderHandler starts a payment for an order.
//
// It does not charge anything. It asks Paystack to create a
// payment, and returns the page the shopper must visit. The
// money moves on Paystack's own site, and confirmation
// arrives later by webhook.
func PayOrderHandler(
	pool *pgxpool.Pool,
	paystack *services.PaystackClient,
) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		user, err := GetAuthenticatedUser(pool, r)

		if err != nil {

			writeError(
				w,
				http.StatusUnauthorized,
				"Authentication required",
			)

			return
		}

		orderID, err := strconv.Atoi(
			r.PathValue("id"),
		)

		if err != nil || orderID <= 0 {

			writeError(
				w,
				http.StatusBadRequest,
				"Invalid order ID",
			)

			return
		}

		order, err := storage.GetOrderByIDFromDB(
			pool,
			orderID,
		)

		// Only the buyer may start a payment. A seller
		// must not be able to trigger a charge against a
		// customer, and nor must a stranger.
		if err != nil || order.BuyerID != user.ID {

			writeError(
				w,
				http.StatusNotFound,
				"Order not found",
			)

			return
		}

		if order.Status != models.OrderPending {

			writeError(
				w,
				http.StatusConflict,
				"Only a pending order can be paid for",
			)

			return
		}

		target, err := storage.InitializeOrderPaymentInDB(pool, r.Context(), orderID, user.ID, func(reference string, amount int64) (string, error) {
			initialized, err := paystack.InitializeTransaction(r.Context(), services.InitializeTransactionRequest{
				Email: user.Email, Amount: amount, Currency: "NGN", Reference: reference,
				Metadata: map[string]string{"order_id": strconv.Itoa(orderID)},
			})
			if err != nil {
				return "", err
			}
			checkout, err := url.Parse(initialized.AuthorizationURL)
			if err != nil || checkout.Scheme != "https" || checkout.Host == "" || checkout.User != nil || initialized.Reference != reference {
				return "", fmt.Errorf("payment provider returned an invalid checkout")
			}
			return checkout.String(), nil
		})
		if err != nil {
			if errors.Is(err, storage.ErrInvalidTransition) {
				writeError(w, http.StatusConflict, "Check the existing payment before starting another")
				return
			}
			if errors.Is(err, storage.ErrOrderNotFound) {
				writeError(w, http.StatusNotFound, "Order not found")
				return
			}
			writeError(w, http.StatusBadGateway, "Could not initialize payment: "+err.Error())
			return
		}
		writeJSON(w, http.StatusOK, target)
	}
}

// VerifyPaymentHandler asks Paystack what really happened
// to a payment.
//
// This is the recovery path for a webhook that never
// arrived. Paystack itself recommends verifying on the
// server, because a webhook is something an outsider can
// try to forge, whereas this is this server asking the
// provider directly.
//
// It also reuses the same guarded confirmation as the
// webhook, so running both for one payment changes nothing
// the second time.
func VerifyPaymentHandler(
	pool *pgxpool.Pool,
	paystack *services.PaystackClient,
) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		user, err := GetAuthenticatedUser(pool, r)

		if err != nil {

			writeError(
				w,
				http.StatusUnauthorized,
				"Authentication required",
			)

			return
		}

		reference := r.PathValue("reference")

		if reference == "" {

			writeError(
				w,
				http.StatusBadRequest,
				"Invalid payment reference",
			)

			return
		}

		order, err :=
			storage.FindOrderByPaymentReferenceFromDB(
				pool,
				reference,
			)

		// Only the buyer or an admin may check a payment.
		if err != nil ||
			(order.BuyerID != user.ID &&
				user.Role != models.RoleAdmin) {

			writeError(
				w,
				http.StatusNotFound,
				"Payment not found",
			)

			return
		}

		verified, err := paystack.VerifyTransaction(
			r.Context(),
			reference,
		)

		if err != nil {

			writeError(
				w,
				http.StatusBadGateway,
				"Could not reach the payment provider: "+
					err.Error(),
			)

			return
		}

		// Only a genuinely successful payment is acted
		// on. Anything else is reported back, leaving the
		// order pending so the shopper can try again.
		if verified.Status == "success" {
			if verified.Currency != "NGN" || verified.Reference != reference {
				writeError(w, http.StatusConflict, "The payment currency or reference does not match this order")
				return
			}

			order, err =
				storage.ConfirmPaymentByReferenceInDB(
					pool,
					reference,
					verified.Amount,
					"Payment confirmed by Paystack verify",
				)

			if err != nil {
				if errors.Is(err, storage.ErrInvalidTransition) {
					writeError(w, http.StatusConflict, "Payment was received after cancellation. Contact the shop to arrange a refund.")
					return
				}

				// The payment went through but the
				// order cannot be fulfilled, usually
				// because the stock ran out between
				// checkout and payment. Reporting this
				// clearly matters: somebody has paid
				// and needs a refund.
				if errors.Is(
					err,
					storage.ErrInsufficientStock,
				) {

					writeError(
						w,
						http.StatusConflict,
						"Payment succeeded but the stock ran out. The order needs a refund.",
					)

					return
				}

				if errors.Is(
					err,
					storage.ErrAmountMismatch,
				) {

					writeError(
						w,
						http.StatusConflict,
						"The amount paid does not match the order total",
					)

					return
				}

				writeError(
					w,
					http.StatusInternalServerError,
					"Could not confirm the payment",
				)

				return
			}
		}

		writeJSON(
			w,
			http.StatusOK,
			map[string]any{
				"provider_status": verified.Status,

				"amount_kobo": verified.Amount,

				"order": order,
			},
		)
	}
}
