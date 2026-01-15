package model

type StripeCustomer struct {
	Id              string      `json:"id"`
	Object          string      `json:"object"`
	Address         interface{} `json:"address"`
	Balance         int         `json:"balance"`
	Created         int         `json:"created"`
	Currency        interface{} `json:"currency"`
	DefaultSource   interface{} `json:"default_source"`
	Delinquent      bool        `json:"delinquent"`
	Description     interface{} `json:"description"`
	Discount        interface{} `json:"discount"`
	Email           string      `json:"email"`
	InvoicePrefix   string      `json:"invoice_prefix"`
	InvoiceSettings struct {
		CustomFields         interface{} `json:"custom_fields"`
		DefaultPaymentMethod interface{} `json:"default_payment_method"`
		Footer               interface{} `json:"footer"`
		RenderingOptions     interface{} `json:"rendering_options"`
	} `json:"invoice_settings"`
	Livemode bool `json:"livemode"`
	Metadata struct {
	} `json:"metadata"`
	Name                string        `json:"name"`
	NextInvoiceSequence int           `json:"next_invoice_sequence"`
	Phone               interface{}   `json:"phone"`
	PreferredLocales    []interface{} `json:"preferred_locales"`
	Shipping            interface{}   `json:"shipping"`
	TaxExempt           string        `json:"tax_exempt"`
	TestClock           interface{}   `json:"test_clock"`
}
