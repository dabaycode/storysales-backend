package model

type StripeSubscriptionItem struct {
	Id                string      `json:"id"`
	Object            string      `json:"object"`
	BillingThresholds interface{} `json:"billing_thresholds"`
	Created           int         `json:"created"`
	Metadata          struct {
	} `json:"metadata"`
	Price struct {
		Id               string      `json:"id"`
		Object           string      `json:"object"`
		Active           bool        `json:"active"`
		BillingScheme    string      `json:"billing_scheme"`
		Created          int         `json:"created"`
		Currency         string      `json:"currency"`
		CustomUnitAmount interface{} `json:"custom_unit_amount"`
		Livemode         bool        `json:"livemode"`
		LookupKey        interface{} `json:"lookup_key"`
		Metadata         struct {
		} `json:"metadata"`
		Nickname  interface{} `json:"nickname"`
		Product   string      `json:"product"`
		Recurring struct {
			AggregateUsage  interface{} `json:"aggregate_usage"`
			Interval        string      `json:"interval"`
			IntervalCount   int         `json:"interval_count"`
			TrialPeriodDays interface{} `json:"trial_period_days"`
			UsageType       string      `json:"usage_type"`
		} `json:"recurring"`
		TaxBehavior       string      `json:"tax_behavior"`
		TiersMode         interface{} `json:"tiers_mode"`
		TransformQuantity interface{} `json:"transform_quantity"`
		Type              string      `json:"type"`
		UnitAmount        int         `json:"unit_amount"`
		UnitAmountDecimal string      `json:"unit_amount_decimal"`
	} `json:"price"`
	Quantity     int           `json:"quantity"`
	Subscription string        `json:"subscription"`
	TaxRates     []interface{} `json:"tax_rates"`
}

type StripeSubscriptionItemInputUpdate struct {
	Price    *string            `json:"price"`
	Metadata *map[string]string `json:"metadata"`
}

type StripeSubscriptionItemInputCreate struct {
	Price    string            `json:"price"`
	Metadata map[string]string `json:"metadata"`
}
