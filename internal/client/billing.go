package client

import "context"

type BillingBalance struct {
	BalanceBytes int64  `json:"balanceBytes"`
	WelcomeBytes int64  `json:"welcomeBytes"`
	Currency     string `json:"currency"`
}

func (c *Client) GetBillingBalance(ctx context.Context) (*BillingBalance, error) {
	var out BillingBalance
	if err := c.Get(ctx, "/api/v1/billing/balance", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type CreditLedgerEntry struct {
	ID                string `json:"id"`
	DeltaBytes        int64  `json:"deltaBytes"`
	BalanceAfterBytes int64  `json:"balanceAfterBytes"`
	SourceType        string `json:"sourceType"`
	SourceID          string `json:"sourceID"`
	Description       string `json:"description"`
	CreatedAt         int64  `json:"createdAt"`
}

func (c *Client) GetBillingLedger(ctx context.Context) ([]CreditLedgerEntry, error) {
	var out struct {
		Items []CreditLedgerEntry `json:"items"`
	}
	if err := c.Get(ctx, "/api/v1/billing/ledger", nil, &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

type TrafficPurchase struct {
	TransactionID string `json:"transactionID"`
	Provider      string `json:"provider"`
	Status        string `json:"status"`
	AmountBytes   int64  `json:"amountBytes"`
	Currency      string `json:"currency"`
	AmountMinor   int64  `json:"amountMinor"`
	CreatedAt     int64  `json:"createdAt"`
}

func (c *Client) GetBillingPurchases(ctx context.Context) ([]TrafficPurchase, error) {
	var out struct {
		Items []TrafficPurchase `json:"items"`
	}
	if err := c.Get(ctx, "/api/v1/billing/purchases", nil, &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

type WebhookUsageDay struct {
	Date        string `json:"date"`
	Requests    int64  `json:"requests"`
	BilledBytes int64  `json:"billedBytes"`
}

func (c *Client) GetBillingUsage(ctx context.Context) ([]WebhookUsageDay, error) {
	var out struct {
		Items []WebhookUsageDay `json:"items"`
	}
	if err := c.Get(ctx, "/api/v1/billing/usage", nil, &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

type CheckoutResponse struct {
	TransactionID string `json:"transactionID"`
	CheckoutURL   string `json:"checkoutURL"`
	TrafficMB     int    `json:"trafficMB"`
	TrafficBytes  int64  `json:"trafficBytes"`
	AmountMinor   int64  `json:"amountMinor"`
	Currency      string `json:"currency"`
}

// CreateBillingCheckout only returns a Stripe Checkout session URL - it never
// charges anything itself. A human must open CheckoutURL and complete the
// hosted payment page for money to move.
func (c *Client) CreateBillingCheckout(ctx context.Context, trafficMB int) (*CheckoutResponse, error) {
	var out CheckoutResponse
	body := map[string]int{"trafficMB": trafficMB}
	if err := c.Post(ctx, "/api/v1/billing/checkout", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
