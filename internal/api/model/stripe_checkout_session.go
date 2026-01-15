package model

type CreateStripeCheckoutSessionRequest struct {
	PriceID string  `json:"price_id" binding:"required"`
	Limit   *uint64 `json:"limit"`
}

type CreateStripeCheckoutSessionResponse struct {
	AfterExpiration     interface{} `json:"after_expiration"`
	AllowPromotionCodes bool        `json:"allow_promotion_codes"`
	AmountSubtotal      int         `json:"amount_subtotal"`
	AmountTotal         int         `json:"amount_total"`
	AutomaticTax        struct {
		Enabled bool   `json:"enabled"`
		Status  string `json:"status"`
	} `json:"automatic_tax"`
	BillingAddressCollection string      `json:"billing_address_collection"`
	CancelUrl                string      `json:"cancel_url"`
	ClientReferenceId        string      `json:"client_reference_id"`
	ClientSecret             string      `json:"client_secret"`
	Consent                  interface{} `json:"consent"`
	ConsentCollection        interface{} `json:"consent_collection"`
	Created                  int         `json:"created"`
	Currency                 string      `json:"currency"`
	CurrencyConversion       interface{} `json:"currency_conversion"`
	Customer                 struct {
		Address              interface{} `json:"address"`
		Balance              int         `json:"balance"`
		CashBalance          interface{} `json:"cash_balance"`
		Created              int         `json:"created"`
		Currency             string      `json:"currency"`
		DefaultSource        interface{} `json:"default_source"`
		Deleted              bool        `json:"deleted"`
		Delinquent           bool        `json:"delinquent"`
		Description          string      `json:"description"`
		Discount             interface{} `json:"discount"`
		Email                string      `json:"email"`
		Id                   string      `json:"id"`
		InvoiceCreditBalance interface{} `json:"invoice_credit_balance"`
		InvoicePrefix        string      `json:"invoice_prefix"`
		InvoiceSettings      interface{} `json:"invoice_settings"`
		Livemode             bool        `json:"livemode"`
		Metadata             interface{} `json:"metadata"`
		Name                 string      `json:"name"`
		NextInvoiceSequence  int         `json:"next_invoice_sequence"`
		Object               string      `json:"object"`
		Phone                string      `json:"phone"`
		PreferredLocales     interface{} `json:"preferred_locales"`
		Shipping             interface{} `json:"shipping"`
		Sources              interface{} `json:"sources"`
		Subscriptions        interface{} `json:"subscriptions"`
		Tax                  interface{} `json:"tax"`
		TaxExempt            string      `json:"tax_exempt"`
		TaxIds               interface{} `json:"tax_ids"`
		TestClock            interface{} `json:"test_clock"`
	} `json:"customer"`
	CustomerCreation string `json:"customer_creation"`
	CustomerDetails  struct {
		Address   interface{} `json:"address"`
		Email     string      `json:"email"`
		Name      string      `json:"name"`
		Phone     string      `json:"phone"`
		TaxExempt string      `json:"tax_exempt"`
		TaxIds    interface{} `json:"tax_ids"`
	} `json:"customer_details"`
	CustomerEmail string        `json:"customer_email"`
	CustomFields  []interface{} `json:"custom_fields"`
	CustomText    struct {
		ShippingAddress          interface{} `json:"shipping_address"`
		Submit                   interface{} `json:"submit"`
		TermsOfServiceAcceptance interface{} `json:"terms_of_service_acceptance"`
	} `json:"custom_text"`
	ExpiresAt       int         `json:"expires_at"`
	Id              string      `json:"id"`
	Invoice         interface{} `json:"invoice"`
	InvoiceCreation interface{} `json:"invoice_creation"`
	LineItems       interface{} `json:"line_items"`
	Livemode        bool        `json:"livemode"`
	Locale          string      `json:"locale"`
	Metadata        struct {
	} `json:"metadata"`
	Mode                              string      `json:"mode"`
	Object                            string      `json:"object"`
	PaymentIntent                     interface{} `json:"payment_intent"`
	PaymentLink                       interface{} `json:"payment_link"`
	PaymentMethodCollection           string      `json:"payment_method_collection"`
	PaymentMethodConfigurationDetails struct {
		Id     string `json:"id"`
		Parent string `json:"parent"`
	} `json:"payment_method_configuration_details"`
	PaymentMethodOptions  interface{} `json:"payment_method_options"`
	PaymentMethodTypes    []string    `json:"payment_method_types"`
	PaymentStatus         string      `json:"payment_status"`
	PhoneNumberCollection struct {
		Enabled bool `json:"enabled"`
	} `json:"phone_number_collection"`
	RecoveredFrom             string        `json:"recovered_from"`
	RedirectOnCompletion      string        `json:"redirect_on_completion"`
	ReturnUrl                 string        `json:"return_url"`
	SetupIntent               interface{}   `json:"setup_intent"`
	ShippingAddressCollection interface{}   `json:"shipping_address_collection"`
	ShippingCost              interface{}   `json:"shipping_cost"`
	ShippingDetails           interface{}   `json:"shipping_details"`
	ShippingOptions           []interface{} `json:"shipping_options"`
	Status                    string        `json:"status"`
	SubmitType                string        `json:"submit_type"`
	Subscription              interface{}   `json:"subscription"`
	SuccessUrl                string        `json:"success_url"`
	TaxIdCollection           interface{}   `json:"tax_id_collection"`
	TotalDetails              struct {
		AmountDiscount int         `json:"amount_discount"`
		AmountShipping int         `json:"amount_shipping"`
		AmountTax      int         `json:"amount_tax"`
		Breakdown      interface{} `json:"breakdown"`
	} `json:"total_details"`
	UiMode string `json:"ui_mode"`
	Url    string `json:"url"`
}
