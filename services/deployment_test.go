package services

import (
	"e-commerce-backend/utils"
	"testing"
)

func TestHostedPaymentsRequireExplicitActivation(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("PAYMENTS_ENABLED", "false")
	t.Setenv("PAYSTACK_SECRET_KEY", "sk_live_test_only")
	if NewPaystackClientFromEnv().HasSecretKey() {
		t.Fatal("disabled checkout must not initialize payments")
	}
	t.Setenv("PAYMENTS_ENABLED", "true")
	t.Setenv("PAYSTACK_SECRET_KEY", "sk_test_placeholder")
	if utils.ValidateDeployment() == nil {
		t.Fatal("production must not enable test-mode payments")
	}
	t.Setenv("PAYSTACK_SECRET_KEY", "sk_live_test_only")
	if err := utils.ValidateDeployment(); err != nil {
		t.Fatal(err)
	}
}
