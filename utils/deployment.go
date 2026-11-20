package utils

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func HostedMode() bool {
	mode := strings.ToLower(os.Getenv("APP_ENV"))
	return mode == "production" || mode == "staging"
}

func OnlinePaymentsEnabled() bool {
	if value := os.Getenv("PAYMENTS_ENABLED"); value != "" {
		enabled, err := strconv.ParseBool(value)
		return err == nil && enabled
	}
	return !HostedMode()
}

func ValidateDeployment() error {
	mode := strings.ToLower(os.Getenv("APP_ENV"))
	if mode != "" && mode != "development" && mode != "staging" && mode != "production" {
		return fmt.Errorf("APP_ENV must be development, staging, or production")
	}
	if value := os.Getenv("PAYMENTS_ENABLED"); value != "" {
		if _, err := strconv.ParseBool(value); err != nil {
			return fmt.Errorf("PAYMENTS_ENABLED must be true or false")
		}
	}
	if HostedMode() && OnlinePaymentsEnabled() {
		key := os.Getenv("PAYSTACK_SECRET_KEY")
		if mode == "production" && !strings.HasPrefix(key, "sk_live_") {
			return fmt.Errorf("production payments require an approved live Paystack key; keep PAYMENTS_ENABLED=false while activation is pending")
		}
		if key == "" {
			return fmt.Errorf("enabled payments require PAYSTACK_SECRET_KEY")
		}
	}
	return nil
}
