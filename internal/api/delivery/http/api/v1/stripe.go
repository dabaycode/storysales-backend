package v1

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

const MaxBodyBytes = int64(65536)

func (h *Handler) stripeRoutesInit(api *gin.RouterGroup) {
	stripe := api.Group("/stripe")
	{
		stripe.GET("/customer", h.bearerIdentity, h.customer)
		stripe.GET("/product", h.mauProduct)
		stripe.GET("/products/:product_id/prices", h.prices)
		stripe.GET("/payment_methods", h.bearerIdentity, h.paymentMethods)

		stripe.POST("/checkout_session", h.bearerIdentity, h.checkoutSession)

		stripe.GET("/subscriptions", h.bearerIdentity, h.getSubscriptions)
		stripe.POST("/subscriptions", h.bearerIdentity, h.createSubscription)
		stripe.GET("/subscriptions/:subscription_id", h.bearerIdentity, h.showSubscription)
		stripe.POST("/subscriptions/:subscription_id/resume", h.bearerIdentity, h.resumeSubscription)
		stripe.GET("/subscriptions/:subscription_id/pause", h.bearerIdentity, h.pauseSubscriptions)
		stripe.GET("/subscriptions/:subscription_id/unpause", h.bearerIdentity, h.unpauseSubscriptions)
		stripe.DELETE("/subscriptions/:subscription_id/cancel", h.bearerIdentity, h.cancelSubscriptions)
		stripe.POST("/webhook", h.webhook)
	}
}

// @Summary Stripe customer
// @Tags stripe
// @Security ApiKeyAuth
// @Description Retrieve Stripe Customer
// @ModuleID customer
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseData{data=model.StripeCustomer}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/stripe/customer [get]
func (h *Handler) customer(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	stripeCustomer, err := h.stripeService.FindOrCreateCustomer(c, userID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, stripeCustomer)
}

// @Summary MAU Product
// @Tags stripe
// @Description Get Stripe Product for MAU Subscription
// @ModuleID mauProduct
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseData{data=model.StripeProduct}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/stripe/product [get]
func (h *Handler) mauProduct(c *gin.Context) {
	product, err := h.stripeService.GetMauProduct(c)

	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, product)
}

// @Summary Stripe prices
// @Tags stripe
// @Description Get Stripe Prices for Product
// @ModuleID stripePrices
// @Accept  json
// @Produce json
// @Param product_id path string true "Product ID"
// @Success 200 {object} ResponseData{data=[]model.StripePrice}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/stripe/products/:product_id/prices [get]
func (h *Handler) prices(c *gin.Context) {
	productID := c.Params.ByName("product_id")

	prices, err := h.stripeService.Prices(c, productID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, prices)
}

// @Summary Stripe payment methods
// @Tags stripe
// @Security ApiKeyAuth
// @Description Returns a list of PaymentMethods for the authenticated user
// @ModuleID paymentMethods
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseData{data=[]model.StripePaymentMethod}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/stripe/payment_methods [get]
func (h *Handler) paymentMethods(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	paymentMethods, err := h.stripeService.PaymentMethods(c, userID)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	renderData(c, http.StatusOK, paymentMethods)
}

// @Summary Stripe subscriptions
// @Tags stripe
// @Description Get Stripe Subscriptions for the authenticated user
// @ModuleID stripeSubscriptions
// @Accept  json
// @Produce json
// @Success 200 {object} ResponseData{data=[]model.StripeSubscription}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/stripe/subscriptions [get]
func (h *Handler) getSubscriptions(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	stripeSubscriptions, err := h.stripeService.GetSubscriptions(c, userID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, stripeSubscriptions)
}

// @Summary Stripe subscription
// @Tags stripe
// @Description Get Stripe Subscription for the authenticated user by ID
// @ModuleID stripeSubscription
// @Accept  json
// @Produce json
// @Param subscription_id path string true "Subscription ID"
// @Success 200 {object} ResponseData{data=model.StripeSubscription}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/stripe/subscriptions/:subscription_id [get]
func (h *Handler) showSubscription(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	subscriptionID := c.Params.ByName("subscription_id")

	stripeSubscription, err := h.stripeService.ShowSubscription(c, userID, subscriptionID)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	renderData(c, http.StatusOK, stripeSubscription)
}

// @Summary Stripe create subscription
// @Tags stripe
// @Security ApiKeyAuth
// @Description create subscription
// @ModuleID createSubscription
// @Accept  json
// @Produce json
// @Param input body model.CreateStripeSubscriptionRequest true "create subscription"
// @Success 200 {object} ResponseData{data=model.StripeSubscription}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/stripe/subscriptions [post]
func (h *Handler) createSubscription(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	var inp model.CreateStripeSubscriptionRequest
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	stripeSubscription, err := h.stripeService.CreateSubscription(c, userID, &inp)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	renderData(c, http.StatusOK, stripeSubscription)
}

// @Summary Stripe resume subscription
// @Tags stripe
// @Security ApiKeyAuth
// @Description resume subscription
// @ModuleID resumeSubscription
// @Accept  json
// @Produce json
// @Param subscription_id path string true "Subscription ID"
// @Param input body model.StripeSubscriptionResumeRequest true "resume subscription"
// @Success 200 {object} ResponseData{data=model.StripeSubscription}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/stripe/subscriptions/:subscription_id/resume [post]
func (h *Handler) resumeSubscription(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	var inp model.StripeSubscriptionResumeRequest
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	subscriptionID := c.Params.ByName("subscription_id")
	inp.SubscriptionID = subscriptionID

	stripeSubscription, err := h.stripeService.ResumeSubscription(c, userID, &inp)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	renderData(c, http.StatusOK, stripeSubscription)
}

// @Summary Stripe pause subscription
// @Tags stripe
// @Security ApiKeyAuth
// @Description pause subscription
// @ModuleID pauseSubscriptions
// @Accept  json
// @Produce json
// @Param subscription_id path string true "Subscription ID"
// @Success 200 {object} ResponseData{data=model.StripeSubscription}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/stripe/subscriptions/:subscription_id/pause [get]
func (h *Handler) pauseSubscriptions(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	subscriptionID := c.Params.ByName("subscription_id")

	stripeSubscription, err := h.stripeService.PauseSubscription(c, userID, subscriptionID)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	renderData(c, http.StatusOK, stripeSubscription)
}

// @Summary Stripe unpause subscription
// @Tags stripe
// @Security ApiKeyAuth
// @Description unpause subscription
// @ModuleID unpauseSubscriptions
// @Accept  json
// @Produce json
// @Param subscription_id path string true "Subscription ID"
// @Success 200 {object} ResponseData{data=model.StripeSubscription}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/stripe/subscriptions/:subscription_id/unpause [get]
func (h *Handler) unpauseSubscriptions(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	subscriptionID := c.Params.ByName("subscription_id")

	stripeSubscription, err := h.stripeService.UnpauseSubscription(c, userID, subscriptionID)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	renderData(c, http.StatusOK, stripeSubscription)
}

// @Summary Stripe cancel subscription
// @Tags stripe
// @Security ApiKeyAuth
// @Description cancel subscription
// @ModuleID cancelSubscriptions
// @Accept  json
// @Produce json
// @Param subscription_id path string true "Subscription ID"
// @Success 200 {object} ResponseData{data=model.StripeSubscription}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/stripe/subscriptions/:subscription_id/cancel [delete]
func (h *Handler) cancelSubscriptions(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	subscriptionID := c.Params.ByName("subscription_id")

	var inp model.StripeSubscriptionCancelRequest
	inp.SubscriptionID = subscriptionID

	stripeSubscription, err := h.stripeService.CancelSubscription(c, userID, &inp)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	renderData(c, http.StatusOK, stripeSubscription)
}

// @Summary Stripe checkout session
// @Tags stripe
// @Security ApiKeyAuth
// @Description checkout session
// @ModuleID checkoutSession
// @Accept  json
// @Produce json
// @Param input body model.CreateStripeCheckoutSessionRequest true "checkout session"
// @Success 200 {object} ResponseData{data=model.CreateStripeCheckoutSessionResponse}
// @Failure 400 {object} ResponseError
// @Failure 500 {object} ResponseError
// @Router /api/v1/stripe/checkout_session [post]
func (h *Handler) checkoutSession(c *gin.Context) {
	userID, err := h.getUserID(c)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	var inp model.CreateStripeCheckoutSessionRequest
	if err = c.BindJSON(&inp); err != nil {
		logrus.Error(err)
		renderError(c, http.StatusBadRequest, "invalid params")
		return
	}

	stripeCheckoutSession, err := h.stripeService.CreateCheckoutSession(c, userID, &inp)
	if err != nil {
		renderError(c, http.StatusBadRequest, err.Error())
		return
	}

	renderData(c, http.StatusOK, stripeCheckoutSession)
}

func (h *Handler) webhook(c *gin.Context) {
	stripeSignature := c.GetHeader("Stripe-Signature")

	body := http.MaxBytesReader(c.Writer, c.Request.Body, MaxBodyBytes)

	payload, err := io.ReadAll(body)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	err = h.stripeService.HandleWebhook(c, payload, stripeSignature)
	if err != nil {
		renderError(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, nil)
}
