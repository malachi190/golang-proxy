package handlers

import (
	"context"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"time"

	"github.com/malachi190/proxy-creds-backend/internal/database/db"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/internal/services"
	"github.com/malachi190/proxy-creds-backend/pkg/errors"
)

type GatewayHandler struct {
	repos  *repositories.Repositories
	credit *services.CreditService
	stripe *services.StripeService
}

func NewGatewayHandler(repos *repositories.Repositories, credit *services.CreditService, stripe *services.StripeService) *GatewayHandler {
	return &GatewayHandler{
		repos:  repos,
		credit: credit,
		stripe: stripe,
	}
}

type responseRecoder struct {
	http.ResponseWriter
	statusCode int
}

func (h *GatewayHandler) ProxyRequest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	apiKey := ctx.Value("api_key").(db.GetActiveAPIKeyByHashRow)

	// parse target url
	target, err := url.Parse(apiKey.TargetUrl)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("url parse error")
		errors.NewInternalError("Something went wrong").HTTPError(w)
		return
	}

	// create reverse proxy
	proxy := httputil.NewSingleHostReverseProxy(target)

	proxy.Director = func(req *http.Request) {
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		req.Host = target.Host
		req.URL.Path = r.URL.Path
		req.URL.RawQuery = r.URL.RawQuery

		// strip our headers
		req.Header.Del("X-API-Key")
	}

	// capture response and store in request logs
	start := time.Now()

	recorder := &responseRecoder{ResponseWriter: w, statusCode: http.StatusOK}

	proxy.ModifyResponse = func(resp *http.Response) error {
		// log request asynchronously
		go h.logRequest(ctx, apiKey, r, int32(recorder.statusCode), start)

		// deduct credits on success (2xx-4xx, not 5xx)
		if resp.StatusCode < 500 {
			go h.deductCredit(ctx, apiKey, r.URL.Path)
		}

		return nil
	}

	proxy.ServeHTTP(recorder, r)
}

// Helpers
func (h *GatewayHandler) deductCredit(ctx context.Context, apiKey db.GetActiveAPIKeyByHashRow, path string) {
	credits := h.stripe.CalculateCredits(int64(apiKey.CostPerRequestKobo))
	if err := h.credit.DeductCredits(ctx, apiKey.OwnerID, int64(apiKey.CostPerRequestKobo), int32(credits), path); err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to deduct credits")
	}
}

func (h *GatewayHandler) logRequest(ctx context.Context, apiKey db.GetActiveAPIKeyByHashRow, r *http.Request, status int32, start time.Time) {
	duration := time.Since(start).Milliseconds()
	d := int32(duration)

	addr := h.parseIP(r.RemoteAddr)

	_, err := h.repos.Queries.CreateRequestLog(ctx, db.CreateRequestLogParams{
		ProxyID:             apiKey.ProxyID,
		ApiKeyID:            apiKey.ID,
		CreditsDeductedKobo: apiKey.CostPerRequestKobo,
		RequestMethod:       r.Method,
		RequestPath:         r.URL.Path,
		ResponseStatus:      &status,
		DurationMs:          &d,
		IpAddress:           addr,
	})

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to create request log")
	}
}

func (h *GatewayHandler) parseIP(remote string) *netip.Addr {
	if remote == "" {
		return nil
	}

	host, _, err := net.SplitHostPort(remote)

	if err != nil {
		return nil
	}

	addr, err := netip.ParseAddr(host)

	if err != nil {
		return nil
	}

	return &addr
}
