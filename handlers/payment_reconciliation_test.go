package handlers

import (
	"bytes"
	"net/http"
	"testing"

	"e-commerce-backend/models"
	"e-commerce-backend/storage"
)

func TestPaidWebhookAfterCancellationIsNotAcknowledgedAsDuplicate(t *testing.T) {
	fixture := newWebhookFixture(t)
	if _, err := storage.TransitionOrderInDB(fixture.pool, fixture.order.ID, models.OrderCancelled, &fixture.buyer.ID, "Cancelled before confirmation"); err != nil {
		t.Fatal(err)
	}
	response := postWebhook(t, fixture.pool, webhookTestSecret, chargeSuccessBody(901, fixture.reference, fixture.amountKobo), "")
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("HTTP %d, want a failed delivery requiring reconciliation", response.Code)
	}
	event, err := storage.GetWebhookEventFromDB(fixture.pool, "901")
	if err != nil {
		t.Fatal(err)
	}
	if event.Status != models.WebhookFailed {
		t.Fatalf("event status %s, want failed", event.Status)
	}
	order, err := storage.GetOrderByIDFromDB(fixture.pool, fixture.order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if order.Status != models.OrderCancelled || order.PaidAt != nil {
		t.Fatal("late payment must not fulfil a cancelled order")
	}
	stock, err := storage.GetProductStockFromDB(fixture.pool, fixture.product.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stock != 10 {
		t.Fatalf("stock %d, want 10", stock)
	}
}

func TestWebhookRejectsAChargeInAnotherCurrency(t *testing.T) {
	fixture := newWebhookFixture(t)
	body := bytes.Replace(chargeSuccessBody(902, fixture.reference, fixture.amountKobo), []byte(`"currency":"NGN"`), []byte(`"currency":"USD"`), 1)
	response := postWebhook(t, fixture.pool, webhookTestSecret, body, "")
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("HTTP %d, want rejection", response.Code)
	}
	order, err := storage.GetOrderByIDFromDB(fixture.pool, fixture.order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if order.Status != models.OrderPending {
		t.Fatal("another currency must not pay an NGN order")
	}
}
