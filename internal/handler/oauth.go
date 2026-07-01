package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"

	"aggregator/internal/service"
	"aggregator/pkg/config"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
)

type OAuthHandler struct {
	auth        *service.AuthService
	google      *oauth2.Config
	github      *oauth2.Config
	frontendURL string
}

func NewOAuthHandler(auth *service.AuthService, cfg *config.Config) *OAuthHandler {
	h := &OAuthHandler{auth: auth, frontendURL: cfg.FrontendURL}

	if cfg.GoogleClientID != "" {
		h.google = &oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  cfg.OAuthRedirectBase + "/api/auth/google/callback",
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		}
	}
	if cfg.GitHubClientID != "" {
		h.github = &oauth2.Config{
			ClientID:     cfg.GitHubClientID,
			ClientSecret: cfg.GitHubClientSecret,
			RedirectURL:  cfg.OAuthRedirectBase + "/api/auth/github/callback",
			Scopes:       []string{"read:user", "user:email"},
			Endpoint:     github.Endpoint,
		}
	}
	return h
}

func (h *OAuthHandler) RegisterRoutes(r gin.IRouter) {
	g := r.Group("/api/auth")
	g.GET("/google/redirect", h.redirect(h.google, "google"))
	g.GET("/google/callback", h.callbackGoogle)
	g.GET("/github/redirect", h.redirect(h.github, "github"))
	g.GET("/github/callback", h.callbackGitHub)
}

func (h *OAuthHandler) redirect(conf *oauth2.Config, provider string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if conf == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": provider + " oauth not configured"})
			return
		}
		state := randomState()
		// state в httpOnly-cookie на короткое время (CSRF-защита)
		c.SetCookie("oauth_state", state, 600, "/", "", false, true)
		c.Redirect(http.StatusFound, conf.AuthCodeURL(state, oauth2.AccessTypeOffline))
	}
}

// exchangeAndCheck проверяет state и обменивает code на токен.
func (h *OAuthHandler) exchangeAndCheck(c *gin.Context, conf *oauth2.Config) (*oauth2.Token, bool) {
	if conf == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "oauth not configured"})
		return nil, false
	}
	wantState, _ := c.Cookie("oauth_state")
	if wantState == "" || c.Query("state") != wantState {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid oauth state"})
		return nil, false
	}
	c.SetCookie("oauth_state", "", -1, "/", "", false, true)

	token, err := conf.Exchange(c.Request.Context(), c.Query("code"))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "oauth exchange failed"})
		return nil, false
	}
	return token, true
}

func (h *OAuthHandler) callbackGoogle(c *gin.Context) {
	token, ok := h.exchangeAndCheck(c, h.google)
	if !ok {
		return
	}

	var info struct {
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := fetchJSON(c.Request.Context(), h.google, token, "https://www.googleapis.com/oauth2/v2/userinfo", &info); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch google profile"})
		return
	}

	h.finish(c, service.OAuthProfile{Email: info.Email, Name: info.Name, Avatar: info.Picture, Provider: "google"})
}

func (h *OAuthHandler) callbackGitHub(c *gin.Context) {
	token, ok := h.exchangeAndCheck(c, h.github)
	if !ok {
		return
	}

	var profile struct {
		Login     string `json:"login"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
		Email     string `json:"email"`
	}
	if err := fetchJSON(c.Request.Context(), h.github, token, "https://api.github.com/user", &profile); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch github profile"})
		return
	}

	email := profile.Email
	if email == "" {
		email = h.githubPrimaryEmail(c.Request.Context(), token)
	}
	name := profile.Name
	if name == "" {
		name = profile.Login
	}

	h.finish(c, service.OAuthProfile{Email: email, Name: name, Avatar: profile.AvatarURL, Provider: "github"})
}

// githubPrimaryEmail достаёт основной верифицированный email (когда он скрыт в профиле).
func (h *OAuthHandler) githubPrimaryEmail(ctx context.Context, token *oauth2.Token) string {
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := fetchJSON(ctx, h.github, token, "https://api.github.com/user/emails", &emails); err != nil {
		return ""
	}
	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email
		}
	}
	return ""
}

// finish создаёт/связывает аккаунт и редиректит на фронтенд с токенами во фрагменте.
func (h *OAuthHandler) finish(c *gin.Context, profile service.OAuthProfile) {
	tokens, err := h.auth.LoginOAuth(c.Request.Context(), profile)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "oauth login failed: " + err.Error()})
		return
	}
	redirect := h.frontendURL + "/auth/callback#access_token=" +
		url.QueryEscape(tokens.AccessToken) + "&refresh_token=" + url.QueryEscape(tokens.RefreshToken)
	c.Redirect(http.StatusFound, redirect)
}

func fetchJSON(ctx context.Context, conf *oauth2.Config, token *oauth2.Token, endpoint string, dst any) error {
	client := conf.Client(ctx, token)
	resp, err := client.Get(endpoint)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(dst)
}

func randomState() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
