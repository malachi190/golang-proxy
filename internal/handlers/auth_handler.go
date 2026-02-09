package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/malachi190/proxy-creds-backend/internal/config"
	"github.com/malachi190/proxy-creds-backend/internal/database/db"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/internal/services"
	"github.com/malachi190/proxy-creds-backend/pkg/errors"
	"github.com/malachi190/proxy-creds-backend/pkg/utils"
	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

type AuthHandler struct {
	repos       *repositories.Repositories
	authService *services.AuthService
	oauthConfig *oauth2.Config
}

type githubUser struct {
	ID        int64  `json:"id"`
	Login     string `json:"login"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
}

func NewAuthHandler(repos *repositories.Repositories, authService *services.AuthService, cfg *config.Config) *AuthHandler {
	oauthConfig := &oauth2.Config{
		ClientID:     cfg.GithubClientID,
		ClientSecret: cfg.GithubClientSecret,
		RedirectURL:  "http://localhost:8080/api/auth/callback",
		Scopes:       []string{"read:user", "user:email"},
		Endpoint:     github.Endpoint,
	}

	return &AuthHandler{
		repos:       repos,
		authService: authService,
		oauthConfig: oauthConfig,
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	state, err := utils.GenerateRandomeString(16)

	if err != nil {
		h.repos.Logger.Error().Msg("state generation failed")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	stateKey := utils.GetStateKey(state)

	// store in redis for 5 mins
	err = h.repos.Redis.Set(r.Context(), stateKey, "pending", 5*time.Minute).Err()

	if err != nil {
		h.repos.Logger.Error().Msg("failed to store state in redis")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	url := h.oauthConfig.AuthCodeURL(state)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func (h *AuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// get state from url param
	state := r.URL.Query().Get("state")

	if state == "" {
		h.repos.Logger.Error().Msg("oauth state not set")
		appErrorResponse(w, errors.NewBadRequestError("missing state"))
		return
	}

	// validate state
	stateKey := utils.GetStateKey(state)

	// verify state exists and delete it at the same time
	exists, err := h.repos.Redis.GetDel(ctx, stateKey).Result()

	if err == redis.Nil || exists == "" {
		h.repos.Logger.Error().Err(err).Msg("state invalid or expired")
		appErrorResponse(w, errors.NewBadRequestError("Invalid or expired state"))
		return
	}

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to verify state")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	// exchange state for token
	token, err := h.oauthConfig.Exchange(ctx, state)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to complete state exchange")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	// fetch user info from github
	client := h.oauthConfig.Client(ctx, token)

	resp, err := client.Get("https://api.github.com/user")

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to complete request")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	defer resp.Body.Close()

	var githubUser githubUser

	if err := json.NewDecoder(resp.Body).Decode(&githubUser); err != nil {
		h.repos.Logger.Error().Err(err).Msg("json decode error")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	// get primary email if not public
	if githubUser.Email == "" {
		githubUser.Email = h.getPrimaryEmail(client)
	}

	// find or create user
	userGithubID := fmt.Sprintf("%d", githubUser.ID)
	user, err := h.repos.Queries.GetUserByGithubID(ctx, &userGithubID)

	if err != nil {
		// create new user
		user, err := h.repos.Queries.CreateUser(ctx, db.CreateUserParams{
			Email:          githubUser.Email,
			GithubID:       &userGithubID,
			GithubUsername: &githubUser.Login,
			AvatarUrl:      &githubUser.AvatarURL,
		})

		if err != nil {
			h.repos.Logger.Error().Err(err).Msg("failed to create user account")
			appErrorResponse(w, errors.NewInternalError("Something went wrong"))
			return
		}

		// create credit account for new user
		_, err = h.repos.Queries.CreateCreditAccount(ctx, user.ID)

		if err != nil {
			h.repos.Logger.Error().Err(err).Msg("failed to create credit account")
			appErrorResponse(w, errors.NewInternalError("Something went wrong"))
			return
		}
	}

	// generate JWT
	jwtToken, err := h.authService.GenerateToken(user)

	if err != nil {
		h.repos.Logger.Error().Err(err).Msg("failed to create jwt token")
		appErrorResponse(w, errors.NewInternalError("Something went wrong"))
		return
	}

	// return response (redirect to frontend in prod)
	jsonResponse(w, http.StatusOK, map[string]string{
		"access_token": jwtToken,
		"message":      "Login successful",
	})
}

func (h *AuthHandler) getPrimaryEmail(client *http.Client) string {
	resp, err := client.Get("https://api.github.com/user/emails")

	if err != nil {
		return ""
	}

	defer resp.Body.Close()

	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}

	json.NewDecoder(resp.Body).Decode(&emails)

	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email
		}
	}

	return ""
}
