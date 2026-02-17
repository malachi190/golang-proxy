package handlers

import (
	"context"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"strings"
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

func (h *GatewayHandler) ProxyRequest() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		apiKey := ctx.Value("api_key").(db.GetAPIKeyByPrefixRow)

		// get target path from query param
		targetPath := r.URL.Query().Get("path")

		if targetPath == "" {
			targetPath = "/"
		}

		// parse target url
		targetUrl, err := url.Parse(apiKey.TargetUrl)

		if err != nil {
			h.repos.Logger.Error().Err(err).Msg("invalid target url")
			errors.NewInternalError("Something went wrong").HTTPError(w)
			return
		}

		// build full target url
		targetQuery := r.URL.Query()
		targetQuery.Del("path") // remove our path para

		// create reverse proxy
		proxy := &httputil.ReverseProxy{
			Director: func(req *http.Request) {
				req.URL.Scheme = targetUrl.Scheme
				req.URL.Host = targetUrl.Host
				req.Host = targetUrl.Host
				req.URL.Path = singleJoiningSlash(targetUrl.Path, targetPath)
				req.URL.RawQuery = targetQuery.Encode()
				// strip our headers
				req.Header.Del("X-API-Key")
				req.Header.Del("Authorization")
			},
		}

		// capture response and store in request logs
		start := time.Now()

		bgCtx := context.Background()

		recorder := &responseRecoder{ResponseWriter: w, statusCode: http.StatusOK}

		proxy.ModifyResponse = func(resp *http.Response) error {
			// log request asynchronously
			go h.logRequest(bgCtx, apiKey, r, int32(recorder.statusCode), start)

			// deduct credits on success (2xx-4xx, not 5xx)
			if resp.StatusCode < 500 {
				go h.deductCredit(bgCtx, apiKey, targetPath)
			}

			return nil
		}

		proxy.ServeHTTP(recorder, r)
	})

}

// Helpers
func (h *GatewayHandler) deductCredit(ctx context.Context, apiKey db.GetAPIKeyByPrefixRow, path string) {
	credits := h.stripe.CalculateCredits(int64(apiKey.CostPerRequestKobo))

	creditAccount, err := h.repos.Queries.GetCreditAccountByUserID(ctx, apiKey.OwnerID)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to fetch credit account")
	}

	if err := h.credit.DeductCredits(ctx, creditAccount.ID, int64(apiKey.CostPerRequestKobo), int32(credits), path); err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to deduct credits")
	}
}

// Helper to avoid double slashes
func singleJoiningSlash(a, b string) string {
	aslash := strings.HasSuffix(a, "/")
	bslash := strings.HasPrefix(b, "/")
	switch {
	case aslash && bslash:
		return a + b[1:]
	case !aslash && !bslash:
		return a + "/" + b
	}
	return a + b
}

func (h *GatewayHandler) logRequest(ctx context.Context, apiKey db.GetAPIKeyByPrefixRow, r *http.Request, status int32, start time.Time) {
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
