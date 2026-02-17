package services

import (
	"fmt"

	"github.com/malachi190/proxy-creds-backend/internal/config"
	"github.com/stripe/stripe-go/v84"
	"github.com/stripe/stripe-go/v84/checkout/session"
	"github.com/stripe/stripe-go/v84/webhook"
)

type StripeService struct {
	config *config.Config
}

func NewStripeService(cfg *config.Config) *StripeService {
	stripe.Key = cfg.StripeSecretKey
	return &StripeService{config: cfg}
}

// CreditsRate: ₦50 NGN = 100 credits
// Therefore: 1 NGN = 2 credits, or 1 kobo = 0.02 credits
// Simplified: credits = kobo * 2 / 100 = kobo / 50
const CreditsRateNaira = 50   // ₦50
const CreditsRateAmount = 100 // 100 credits

func (s *StripeService) CalculateCredits(kobo int64) int64 {
	return kobo / CreditsRateNaira // kobo / 50 = credits
}

// CreateChekoutSession creates a new checkout session
func (s *StripeService) CreateCheckoutSession(creditAccountID string, kobo int64, customerEmail string) (*stripe.CheckoutSession, error) {
	// minimum ₦1 = 100 kobo
	if kobo < 100 {
		return nil, fmt.Errorf("minimum purchase is ₦1")
	}

	// maximum (anti-fraud) ₦5000 = 500000 kobo
	if kobo > 500000 {
		return nil, fmt.Errorf("maximum purchase is ₦5000")
	}

	params := &stripe.CheckoutSessionParams{
		CustomerEmail: stripe.String(customerEmail),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency:   stripe.String("ngn"),
					UnitAmount: stripe.Int64(kobo),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name:        stripe.String("ProxyCreds Credits"),
						Description: stripe.String(fmt.Sprintf("%d credits", s.CalculateCredits(kobo))),
					},
				},
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL: stripe.String("http://localhost:3000/dashboard?success=true&session_id={CHECKOUT_SESSION_ID}"), // frontend url
		CancelURL:  stripe.String("http://localhost:3000/dashboard?canceled=true"),
		Metadata: map[string]string{
			"credit_account_id":  creditAccountID,
			"amount_kobo": fmt.Sprintf("%d", kobo),
			"credits":     fmt.Sprintf("%d", s.CalculateCredits(kobo)),
		},
	}

	return session.New(params)
}

func (s *StripeService) GetSession(sessionID string) (*stripe.CheckoutSession, error) {
	return session.Get(sessionID, nil)
}

func (s *StripeService) ConstructEvent(payload []byte, signature string) (stripe.Event, error) {
	return webhook.ConstructEventWithOptions(payload, signature, s.config.StripeWebhookSecret, webhook.ConstructEventOptions{
		IgnoreAPIVersionMismatch: true,
	})
}
