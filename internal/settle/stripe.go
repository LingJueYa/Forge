package settle

import (
	"context"
	"fmt"

	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/paymentintent"
	"github.com/stripe/stripe-go/v81/transfer"
)

// ————————————————————————————————————————
// 预授权
// ————————————————————————————————————————

// Authorize 冻结用户资金。钱还没收，只是"占住"。
func Authorize(ctx context.Context, amount int64, currency, paymentMethod, idempotencyKey string) (string, error) {
	params := &stripe.PaymentIntentParams{
		Amount:        stripe.Int64(amount),
		Currency:      stripe.String(currency),
		PaymentMethod: stripe.String(paymentMethod),
		CaptureMethod: stripe.String("manual"),
		Confirm:       stripe.Bool(true),
		AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
			Enabled:        stripe.Bool(true),
			AllowRedirects: stripe.String("never"),
		},
	}
	params.SetIdempotencyKey(idempotencyKey)
	params.Context = ctx

	pi, err := paymentintent.New(params)
	if err != nil {
		return "", fmt.Errorf("create payment intent: %w", err)
	}

	return pi.ID, nil
}

// ————————————————————————————————————————
// 捕获
// ————————————————————————————————————————

// Capture 扣钱。只在验收通过后调用。
// 带幂等键，崩溃后重试不会重复扣款。
func Capture(ctx context.Context, paymentIntentID, idempotencyKey string) error {
	params := &stripe.PaymentIntentCaptureParams{}
	params.SetIdempotencyKey(idempotencyKey)
	params.Context = ctx

	_, err := paymentintent.Capture(paymentIntentID, params)
	if err != nil {
		return fmt.Errorf("capture payment: %w", err)
	}

	return nil
}

// ————————————————————————————————————————
// 释放
// ————————————————————————————————————————

// Release 释放冻结资金。验收失败时调用，用户一分钱不出。
func Release(ctx context.Context, paymentIntentID string) error {
	params := &stripe.PaymentIntentCancelParams{}
	params.Context = ctx

	_, err := paymentintent.Cancel(paymentIntentID, params)
	if err != nil {
		return fmt.Errorf("cancel payment: %w", err)
	}

	return nil
}

// ————————————————————————————————————————
// 转账
// ————————————————————————————————————————

// Transfer 把钱转给服务方。金额 = 用户付款 - 验证费。
func Transfer(ctx context.Context, amount int64, currency, destination, idempotencyKey string) error {
	params := &stripe.TransferParams{
		Amount:      stripe.Int64(amount),
		Currency:    stripe.String(currency),
		Destination: stripe.String(destination),
	}
	params.SetIdempotencyKey(idempotencyKey)
	params.Context = ctx

	_, err := transfer.New(params)
	if err != nil {
		return fmt.Errorf("transfer to provider: %w", err)
	}

	return nil
}
