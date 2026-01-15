package model

type StripeSubscriptionBillingCycleAnchorType string

const (
	StripeSubscriptionBillingCycleAnchorTypeNow       StripeSubscriptionBillingCycleAnchorType = "now"
	StripeSubscriptionBillingCycleAnchorTypeUnchanged StripeSubscriptionBillingCycleAnchorType = "unchanged"
)

type StripeSubscriptionProrationBehaviorType string

const (
	StripeSubscriptionProrationBehaviorTypeAlwaysInvoice    StripeSubscriptionProrationBehaviorType = "always_invoice"
	StripeSubscriptionProrationBehaviorTypeCreateProrations StripeSubscriptionProrationBehaviorType = "create_prorations"
	StripeSubscriptionProrationBehaviorTypeNone             StripeSubscriptionProrationBehaviorType = "none"
)

type CreateStripeSubscriptionRequest struct {
	PaymentMethodID string  `json:"payment_method_id"`
	PriceID         string  `json:"price_id"`
	Limit           *uint64 `json:"limit"`
}

type StripeSubscriptionResumeRequest struct {
	SubscriptionID     string                                    `json:"-"`
	BillingCycleAnchor *StripeSubscriptionBillingCycleAnchorType `json:"billing_cycle_anchor"`
	ProrationBehavior  *StripeSubscriptionProrationBehaviorType  `json:"proration_behavior"`
}

type StripeSubscriptionCancelRequest struct {
	SubscriptionID string `json:"-"`
}

type StripeSubscriptionID struct {
	SubscriptionID string `json:"-"`
}
