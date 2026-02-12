package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/internal/services"
	"github.com/malachi190/proxy-creds-backend/pkg/errors"
	"github.com/stripe/stripe-go/v84"
)

type WebhookHandler struct {
	repos  *repositories.Repositories
	stripe *services.StripeService
	credit *services.CreditService
}

func NewWebhookHandler(repos *repositories.Repositories, stripe *services.StripeService, credit *services.CreditService) *WebhookHandler {
	return &WebhookHandler{
		repos:  repos,
		stripe: stripe,
		credit: credit,
	}
}

func (h *WebhookHandler) HandleStripeWebhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(r.Body)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("payload error")
		errorResponse(w, http.StatusBadRequest, "invalid payload")
		return
	}

	signature := r.Header.Get("Stripe-Signature")

	event, err := h.stripe.ConstructEvent(payload, signature)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("event error")
		errorResponse(w, http.StatusBadRequest, "invalid signature")
		return
	}

	// Idempotency check, prevent duplicate processing
	ctx := r.Context()
	if processed, _ := h.credit.IsWebhookProcessed(ctx, event.ID); processed {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch event.Type {
	case "checkout.session.completed":
		h.checkoutCompleted(ctx, w, event)
	case "checkout.session.expired":
		h.handleCheckoutExpired(ctx, w, event)
	default:
		w.WriteHeader(http.StatusOK)
	}
}

func (h *WebhookHandler) checkoutCompleted(ctx context.Context, w http.ResponseWriter, event stripe.Event) {
	var session stripe.CheckoutSession

	if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to unmarshall session data")
		errorResponse(w, http.StatusBadRequest, "invalid session data")
		return
	}

	// extract metadata
	accountID := session.Metadata["account_id"]
	amountInKobo := session.AmountTotal

	credits := h.stripe.CalculateCredits(amountInKobo)

	var accountUUID pgtype.UUID

	// parse account id
	err := accountUUID.Scan(accountID)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to parse account id")
		errorResponse(w, http.StatusBadRequest, "invalid account id")
		return
	}

	// top up account (idempoent through user id)
	err = h.credit.TopUpAccount(ctx, accountUUID, amountInKobo, int32(credits), session.ID)

	if err != nil {
		if appErr, ok := errors.IsAppError(err); ok {
			appErr.HTTPError(w)
			return
		}
		errorResponse(w, http.StatusInternalServerError, "top up failed")
		return
	}

	// record processed webhook
	h.credit.CreateWebhookRecord(ctx, event.ID, "stripe", string(event.Type))

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "checkout completed"})
}

func (h *WebhookHandler) handleCheckoutExpired(ctx context.Context, w http.ResponseWriter, event stripe.Event) {
	// Mark purchase as failed if expired
	h.repos.Logger.Info().Msg("Webhook checkout expired")
	w.WriteHeader(http.StatusOK)
}
