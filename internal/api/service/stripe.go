package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/webhook"

	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v81/client"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/config"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StripeService struct {
	stripeClient *client.API
	config       *config.StripeConfig
	usageControl UsageControl
	userRepo     repository.Users
}

func NewStripeService(
	stripeConfig *config.StripeConfig,
	userRepo repository.Users,
	usageControl UsageControl,
) *StripeService {
	stripeClient := &client.API{}
	stripeClient.Init(stripeConfig.SecretKey, nil)

	return &StripeService{
		stripeClient: stripeClient,
		config:       stripeConfig,
		userRepo:     userRepo,
		usageControl: usageControl,
	}
}

func (s *StripeService) FindOrCreateCustomer(ctx context.Context, userID primitive.ObjectID) (*stripe.Customer, error) {
	user, err := s.userRepo.UserFindByID(ctx, userID)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	if len(user.CustomerID) > 0 {
		return s.FindCustomer(ctx, user)
	} else {
		return s.CreateCustomer(ctx, user)
	}
}

func (s *StripeService) FindCustomer(ctx context.Context, user *model.User) (*stripe.Customer, error) {
	if len(user.CustomerID) > 0 {
		return s.stripeClient.Customers.Get(user.CustomerID, nil)
	}

	return nil, errors.New("you don't have a Stripe account")
}

func (s *StripeService) CreateCustomer(ctx context.Context, user *model.User) (*stripe.Customer, error) {
	if len(user.CustomerID) > 0 {
		errorMessage := fmt.Sprintf("User has customerID is %s", user.CustomerID)
		logrus.Error(errorMessage)
		return nil, errors.New(errorMessage)
	}

	params := &stripe.CustomerParams{
		Name:  &user.FullName,
		Email: &user.Email,
	}

	stripeCustomer, err := s.stripeClient.Customers.New(params)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	filter := bson.M{"_id": user.ID}
	update := bson.M{"$set": bson.M{"customer_id": stripeCustomer.ID, "updated_at": time.Now()}}

	err = s.userRepo.UpdateUser(ctx, &filter, &update)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	return stripeCustomer, nil
}

func (s *StripeService) GetMauProduct(ctx context.Context) (*stripe.Product, error) {
	productID := s.config.UsageProductID
	if productID == "" {
		err := errors.New("usage product id is not set")
		logrus.Error(err)
		return nil, err
	}
	expandsDataPrices := "prices"
	expandsDataTiers := "prices.data.tiers"
	expandsDefaultTiers := "default_price.tiers"
	expands := []*string{&expandsDataPrices, &expandsDataTiers, &expandsDefaultTiers}
	params := &stripe.ProductParams{Expand: expands}

	return s.stripeClient.Products.Get(productID, params)
}

func (s *StripeService) Products(ctx context.Context) ([]*stripe.Product, error) {
	products := make([]*stripe.Product, 0)

	expandsDataPrices := "data.prices"
	expands := []*string{&expandsDataPrices}
	params := &stripe.ProductListParams{Expand: expands}
	i := s.stripeClient.Products.List(params)
	for i.Next() {
		products = append(products, i.Product())
	}

	if err := i.Err(); err != nil {
		return products, err
	}

	return products, nil
}

func (s *StripeService) Prices(ctx context.Context, productID string) ([]*stripe.Price, error) {
	prices := make([]*stripe.Price, 0)

	priceListParams := &stripe.PriceListParams{Product: stripe.String(productID)}
	i := s.stripeClient.Prices.List(priceListParams)
	for i.Next() {
		prices = append(prices, i.Price())
	}

	if err := i.Err(); err != nil {
		return prices, err
	}

	return prices, nil
}

func (s *StripeService) PaymentMethods(ctx context.Context, userID primitive.ObjectID) ([]*stripe.PaymentMethod, error) {
	paymentMethods := make([]*stripe.PaymentMethod, 0)

	user, err := s.userRepo.UserFindByID(ctx, userID)
	if err != nil {
		logrus.Error(err.Error())
		return paymentMethods, err
	}

	params := &stripe.PaymentMethodListParams{
		Customer: stripe.String(user.CustomerID),
		Type:     stripe.String("card"),
	}
	i := s.stripeClient.PaymentMethods.List(params)
	for i.Next() {
		paymentMethods = append(paymentMethods, i.PaymentMethod())
	}
	if err = i.Err(); err != nil {
		return nil, err
	}

	return paymentMethods, nil
}

func (s *StripeService) CreateSubscription(ctx context.Context, userID primitive.ObjectID, createSubscriptionRequest *model.CreateStripeSubscriptionRequest) (*stripe.Subscription, error) {
	user, err := s.userRepo.UserFindByID(ctx, userID)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	if user.SubscriptionID != "" && user.SubscriptionStatus == "active" {
		err = errors.New("you already have a subscription")
		logrus.Error(err.Error())
		return nil, err
	}

	paymentMethodAttachParams := &stripe.PaymentMethodAttachParams{
		Customer: stripe.String(user.CustomerID),
	}
	paymentMethod, err := s.stripeClient.PaymentMethods.Attach(
		createSubscriptionRequest.PaymentMethodID,
		paymentMethodAttachParams,
	)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	customerParams := &stripe.CustomerParams{
		InvoiceSettings: &stripe.CustomerInvoiceSettingsParams{
			DefaultPaymentMethod: stripe.String(paymentMethod.ID),
		},
	}
	customer, err := s.stripeClient.Customers.Update(
		user.CustomerID,
		customerParams,
	)

	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	limit := int64(0)
	if createSubscriptionRequest.Limit != nil {
		limit = int64(*createSubscriptionRequest.Limit)
	}

	var itemParam *stripe.SubscriptionItemsParams
	if limit > 0 {
		itemParam = &stripe.SubscriptionItemsParams{
			Price:    stripe.String(createSubscriptionRequest.PriceID),
			Quantity: stripe.Int64(limit),
		}
	} else {
		itemParam = &stripe.SubscriptionItemsParams{
			Price:    stripe.String(s.config.UnlimitedMauPriceID),
			Quantity: stripe.Int64(1),
		}
	}

	subscriptionParams := &stripe.SubscriptionParams{
		Customer: stripe.String(customer.ID),
		Items:    []*stripe.SubscriptionItemsParams{itemParam},
	}
	subscriptionParams.AddExpand("latest_invoice.payment_intent")
	subscriptionParams.AddExpand("pending_setup_intent")
	stripeSubscription, err := s.stripeClient.Subscriptions.New(subscriptionParams)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	return stripeSubscription, nil
}

func (s *StripeService) GetSubscriptions(ctx context.Context, userID primitive.ObjectID) ([]*stripe.Subscription, error) {
	user, err := s.userRepo.UserFindByID(ctx, userID)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	params := &stripe.SubscriptionListParams{Customer: stripe.String(user.CustomerID), Expand: []*string{stripe.String("data.latest_invoice")}}
	params.Limit = stripe.Int64(10)
	result := s.stripeClient.Subscriptions.List(params)
	if result.Err() != nil {
		logrus.Error(result.Err())
		return nil, result.Err()
	}

	stripeSubscriptions := make([]*stripe.Subscription, 0)
	for result.Next() {
		stripeSubscription := result.Subscription()
		if stripeSubscription == nil {
			return stripeSubscriptions, nil
		}

		stripeSubscriptions = append(stripeSubscriptions, stripeSubscription)
	}

	return stripeSubscriptions, nil
}

func (s *StripeService) ShowSubscription(ctx context.Context, userID primitive.ObjectID, subscriptionID string) (*stripe.Subscription, error) {
	_, err := s.checkUserSubscription(ctx, userID, subscriptionID)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	params := &stripe.SubscriptionParams{}
	params.AddExpand("default_payment_method")
	params.AddExpand("items.data.plan.product")
	params.AddExpand("latest_invoice")

	stripeSubscription, err := s.stripeClient.Subscriptions.Get(
		subscriptionID,
		params,
	)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	return stripeSubscription, nil
}

func (s *StripeService) ResumeSubscription(ctx context.Context, userID primitive.ObjectID, resumeSubscriptionRequest *model.StripeSubscriptionResumeRequest) (*stripe.Subscription, error) {
	_, err := s.checkUserSubscription(ctx, userID, resumeSubscriptionRequest.SubscriptionID)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	if resumeSubscriptionRequest.BillingCycleAnchor == nil {
		defaultBillingCycleAnchor := model.StripeSubscriptionBillingCycleAnchorTypeNow
		resumeSubscriptionRequest.BillingCycleAnchor = &defaultBillingCycleAnchor
	}

	if resumeSubscriptionRequest.ProrationBehavior == nil {
		defaultProrationBehavior := model.StripeSubscriptionProrationBehaviorTypeCreateProrations
		resumeSubscriptionRequest.ProrationBehavior = &defaultProrationBehavior
	}

	params := &stripe.SubscriptionResumeParams{
		BillingCycleAnchor: stripe.String(string(*resumeSubscriptionRequest.BillingCycleAnchor)),
		ProrationBehavior:  stripe.String(string(*resumeSubscriptionRequest.ProrationBehavior)),
	}
	return s.stripeClient.Subscriptions.Resume(resumeSubscriptionRequest.SubscriptionID, params)
}

func (s *StripeService) PauseSubscription(ctx context.Context, userID primitive.ObjectID, stripeSubscriptionID string) (*stripe.Subscription, error) {
	_, err := s.checkUserSubscription(ctx, userID, stripeSubscriptionID)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	params := &stripe.SubscriptionParams{
		PauseCollection: &stripe.SubscriptionPauseCollectionParams{
			Behavior: stripe.String(string(stripe.SubscriptionPauseCollectionBehaviorVoid)),
		},
	}

	stripeSubscription, err := s.stripeClient.Subscriptions.Update(stripeSubscriptionID, params)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	return stripeSubscription, nil
}

func (s *StripeService) UnpauseSubscription(ctx context.Context, userID primitive.ObjectID, stripeSubscriptionID string) (*stripe.Subscription, error) {
	_, err := s.checkUserSubscription(ctx, userID, stripeSubscriptionID)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	params := &stripe.SubscriptionParams{}
	params.AddExtra("pause_collection", "")

	stripeSubscription, err := s.stripeClient.Subscriptions.Update(stripeSubscriptionID, params)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	return stripeSubscription, nil
}

func (s *StripeService) CancelSubscription(ctx context.Context, userID primitive.ObjectID, cancelSubscriptionRequest *model.StripeSubscriptionCancelRequest) (*stripe.Subscription, error) {
	_, err := s.checkUserSubscription(ctx, userID, cancelSubscriptionRequest.SubscriptionID)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	stripeSubscription, err := s.stripeClient.Subscriptions.Cancel(cancelSubscriptionRequest.SubscriptionID, nil)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	return stripeSubscription, nil
}

func (s *StripeService) CreateCheckoutSession(ctx context.Context, userID primitive.ObjectID, inp *model.CreateStripeCheckoutSessionRequest) (*stripe.CheckoutSession, error) {
	customer, err := s.FindOrCreateCustomer(ctx, userID)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	var subscriptionDataParams stripe.CheckoutSessionSubscriptionDataParams

	limit := int64(0)
	if inp.Limit != nil {
		limit = int64(*inp.Limit)
	}

	var itemParam *stripe.CheckoutSessionLineItemParams
	if limit > 0 {
		itemParam = &stripe.CheckoutSessionLineItemParams{
			Price:    stripe.String(inp.PriceID),
			Quantity: stripe.Int64(limit),
		}
	} else {
		itemParam = &stripe.CheckoutSessionLineItemParams{
			Price:    stripe.String(s.config.UnlimitedMauPriceID),
			Quantity: stripe.Int64(1),
		}
	}

	params := &stripe.CheckoutSessionParams{
		LineItems:           []*stripe.CheckoutSessionLineItemParams{itemParam},
		SubscriptionData:    &subscriptionDataParams,
		Customer:            stripe.String(customer.ID),
		AllowPromotionCodes: stripe.Bool(true),
		Mode:                stripe.String("subscription"),
		SuccessURL:          stripe.String(s.config.SuccessURL),
		CancelURL:           stripe.String(s.config.CancelURL),
	}

	return s.stripeClient.CheckoutSessions.New(params)
}

func (s *StripeService) checkUserSubscription(ctx context.Context, userID primitive.ObjectID, subscriptionID string) (*model.User, error) {
	user, err := s.userRepo.UserFindByID(ctx, userID)
	if err != nil {
		logrus.Error(err.Error())
		return nil, err
	}

	if user.SubscriptionID != subscriptionID {
		err = errors.New("you do not have access to the subscription")
		logrus.Error(err.Error())
		return nil, err
	}

	return user, nil
}

func (s *StripeService) cancelUserSubscription(ctx context.Context, userID primitive.ObjectID) error {
	user, err := s.userRepo.UserFindByID(ctx, userID)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	_, err = s.stripeClient.Subscriptions.Cancel(user.SubscriptionID, nil)
	if err != nil {
		logrus.Error(err.Error())
		return err
	}

	return nil
}

type WebhookUpdateData struct {
	userID primitive.ObjectID
	update bson.M
}

func (s *StripeService) HandleWebhook(ctx context.Context, payload []byte, stripeSignature string) error {
	event, err := webhook.ConstructEventWithOptions(
		payload,
		stripeSignature,
		s.config.SecretWebhook,
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true},
	)
	if err != nil {
		logrus.Error(err)
		return err
	}

	switch event.Type {
	case "customer.subscription.created", "customer.subscription.updated", "customer.subscription.deleted":
		wud, needCancel, err := s.parsingSubscriptionEvent(ctx, event)
		if err != nil {
			return err
		}

		if needCancel {
			err = s.cancelUserSubscription(ctx, wud.userID)
			if err != nil {
				logrus.Error(err)
				err = nil
			}
		}

		if len(wud.update) == 0 {
			return nil
		}

		err = s.userRepo.UpdateUser(
			ctx,
			&bson.M{"_id": wud.userID},
			&bson.M{"$set": wud.update},
		)
		if err != nil {
			return err
		}
		return s.updateStoriesStatus(ctx, wud.userID)
	}

	return nil
}

type SubscriptionParams struct {
	SubscriptionID     string
	SubscriptionStatus string
	SubscriptionStart  *int64
	SubscriptionFinish *int64
	PriceID            string
	Limit              uint64
}

func (s *StripeService) updateStoriesStatus(ctx context.Context, userID primitive.ObjectID) error {
	limit, err := s.usageControl.GetUserMauLimit(ctx, userID)
	if err != nil {
		return err
	}
	mau, err := s.usageControl.GetUserMau(ctx, userID)
	if err != nil {
		return err
	}
	if limit > 0 && mau > limit {
		updated, err := s.usageControl.DeactivateStories(ctx, userID)
		if err != nil {
			return err
		}
		if updated == 0 {
			return nil
		}
		return s.usageControl.NotifyBlockedUser(ctx, userID)
	} else {
		updated, err := s.usageControl.ActivateStories(ctx, userID)
		if err != nil {
			return err
		}
		if updated == 0 {
			return nil
		}
		return s.usageControl.NotifyUnblockedUser(ctx, userID)
	}
}

func (s *StripeService) getSubscriptionParams(event stripe.Event) SubscriptionParams {
	limitString := event.GetObjectValue("quantity")
	intLimit, err := strconv.ParseFloat(limitString, 64)
	var limit uint64
	if err != nil {
		limit = s.config.DefaultLimit
		logrus.Error(err)
	} else {
		limit = uint64(intLimit)
	}
	priceID := event.GetObjectValue("plan", "id")
	if priceID == s.config.UnlimitedMauPriceID {
		limit = 0
	}
	return SubscriptionParams{
		SubscriptionID:     event.GetObjectValue("id"),
		SubscriptionStatus: event.GetObjectValue("status"),
		SubscriptionStart:  stringToUnixTime(event.GetObjectValue("current_period_start")),
		SubscriptionFinish: stringToUnixTime(event.GetObjectValue("current_period_end")),
		PriceID:            event.GetObjectValue("plan", "id"),
		Limit:              limit,
	}
}

func (s *StripeService) parsingSubscriptionEvent(ctx context.Context, event stripe.Event) (WebhookUpdateData, bool, error) {
	wud := WebhookUpdateData{}
	wud.update = make(bson.M)

	customerID := event.GetObjectValue("customer")

	user, err := s.userRepo.UserFindByCustomerID(ctx, customerID)
	if err != nil {
		logrus.Error(err)
		return wud, false, err
	}

	wud.userID = user.ID

	subscriptionParams := s.getSubscriptionParams(event)
	if subscriptionParams.SubscriptionStatus == string(stripe.SubscriptionStatusCanceled) {
		if user.SubscriptionID != subscriptionParams.SubscriptionID {
			return wud, false, nil
		}
	}

	wud.update["price_id"] = subscriptionParams.PriceID
	wud.update["subscription_id"] = subscriptionParams.SubscriptionID
	wud.update["subscription_status"] = subscriptionParams.SubscriptionStatus
	if subscriptionParams.SubscriptionStart != nil {
		wud.update["subscription_start"] = *subscriptionParams.SubscriptionStart
	}
	if subscriptionParams.SubscriptionFinish != nil {
		wud.update["subscription_finish"] = *subscriptionParams.SubscriptionFinish
	}
	isActive := subscriptionParams.SubscriptionStatus == string(stripe.SubscriptionStatusActive)
	if isActive {
		wud.update["mau_limit"] = subscriptionParams.Limit
	} else {
		wud.update["mau_limit"] = s.config.DefaultLimit
	}
	needCancel := checkIfNeedToCancel(user, subscriptionParams)
	return wud, needCancel, nil
}

func checkIfNeedToCancel(user model.User, params SubscriptionParams) bool {
	isActive := params.SubscriptionStatus == string(stripe.SubscriptionStatusActive)
	if !isActive {
		return false
	}
	if user.SubscriptionID == "" {
		return false
	}
	if user.SubscriptionID == params.SubscriptionID {
		return false
	}
	finishUnixtime := user.SubscriptionFinish
	if finishUnixtime != nil && *finishUnixtime < time.Now().Unix() {
		return false
	}
	return user.SubscriptionStatus != string(stripe.SubscriptionStatusCanceled)
}

func stringToUnixTime(t string) *int64 {
	var unixTime int64

	unixTimeF, err := strconv.ParseFloat(t, 64)
	if err == nil {
		unixTime = int64(unixTimeF)
	} else {
		logrus.Error(err.Error())
	}

	return &unixTime
}
