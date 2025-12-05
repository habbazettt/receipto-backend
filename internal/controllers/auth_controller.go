package controllers

import (
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"gorm.io/gorm"

	"github.com/habbazettt/receipto-backend/internal/consts"
	"github.com/habbazettt/receipto-backend/internal/dto"
	"github.com/habbazettt/receipto-backend/internal/oauth"
	"github.com/habbazettt/receipto-backend/internal/response"
	"github.com/habbazettt/receipto-backend/internal/services"
	"github.com/habbazettt/receipto-backend/internal/utils"
)

type AuthController struct {
	authSvc *services.AuthService
	logger  *zap.Logger
}

func NewAuthController(authSvc *services.AuthService, logger *zap.Logger) *AuthController {
	return &AuthController{authSvc: authSvc, logger: logger}
}

// Register godoc
// @Summary Register new user
// @Description Create a new user account using email and password.
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body dto.RegisterRequest true "User registration payload"
// @Success 200 {object} response.SuccessEnvelope
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 409 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /auth/register [post]
func (a *AuthController) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.SendError(c, consts.StatusBadRequest, 0, "invalid payload", nil, a.logger)
	}

	user, code, err := a.authSvc.Register(req.Email, req.Password, req.Name)
	if err != nil {
		switch code {
		case consts.StatusUserAlreadyExists:
			return response.SendError(c, consts.StatusUserAlreadyExists, 0, "user already exists", nil, a.logger)
		case consts.StatusBadRequest:
			return response.SendError(c, consts.StatusBadRequest, 0, err.Error(), nil, a.logger)
		default:
			return response.SendError(c, consts.StatusInternalServerError, 0, "failed to register", nil, a.logger)
		}
	}

	resp := map[string]interface{}{
		"id":    user.ID,
		"email": user.Email,
		"name":  user.Name,
	}

	return response.SendSuccess(c, resp, "registered", consts.StatusOK, nil)
}

// Login godoc
// @Summary Login with email & password
// @Description Authenticate user and return JWT access token.
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body dto.LoginRequest true "Login payload"
// @Success 200 {object} response.SuccessEnvelope
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /auth/login [post]
func (a *AuthController) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.SendError(c, consts.StatusBadRequest, 0, "invalid payload", nil, a.logger)
	}

	jwtSecret := ""
	jwtSecret = getenv("JWT_SECRET", "")

	token, user, code, err := a.authSvc.Login(req.Email, req.Password, jwtSecret)
	if err != nil {
		if code == consts.StatusUnauthorized {
			return response.SendError(c, consts.StatusUnauthorized, 0, "invalid credentials", nil, a.logger)
		}
		if code == consts.StatusBadRequest {
			return response.SendError(c, consts.StatusBadRequest, 0, err.Error(), nil, a.logger)
		}
		return response.SendError(c, consts.StatusInternalServerError, 0, "failed to login", nil, a.logger)
	}

	resp := map[string]interface{}{
		"token": token,
		"user": map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
		},
	}
	return response.SendSuccess(c, resp, "authenticated", consts.StatusOK, nil)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// GoogleLogin redirects to Google consent screen
// @Summary Redirect to Google OAuth2
// @Tags Auth
// @Produce json
// @Router /auth/oauth/google/login [get]
func (a *AuthController) 	GoogleLogin(c *fiber.Ctx) error {
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	redirectURL := os.Getenv("GOOGLE_OAUTH_REDIRECT_URL")
	cfg := oauth.NewGoogleOAuthConfig(clientID, clientSecret, redirectURL, nil)

	state := oauth.NewState()
	// optional: include return URL in state or cookie for post-auth redirect
	authURL := cfg.AuthCodeURL(state, oauth2.AccessTypeOffline)
	// store state server-side (in-memory or redis)
	// here NewState() already stored state in memory
	return c.Redirect(authURL, fiber.StatusFound)
}

// GoogleCallback handles provider callback
// @Summary Google OAuth2 callback
// @Tags Auth
// @Produce json
// @Param state query string true "state"
// @Param code query string true "code"
// @Router /auth/oauth/google/callback [get]
func (a *AuthController) GoogleCallback(c *fiber.Ctx) error {
	state := c.Query("state")
	code := c.Query("code")
	if state == "" || !oauth.ValidateState(state) {
		return response.SendError(c, consts.StatusBadRequest, 0, "invalid state", nil, a.logger)
	}
	if code == "" {
		return response.SendError(c, consts.StatusBadRequest, 0, "code missing", nil, a.logger)
	}

	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	redirectURL := os.Getenv("GOOGLE_OAUTH_REDIRECT_URL")
	cfg := oauth.NewGoogleOAuthConfig(clientID, clientSecret, redirectURL, nil)

	info, err := oauth.FetchGoogleUser(c.Context(), cfg, code)
	if err != nil {
		a.logger.Error("google_fetch_user", zap.Error(err))
		return response.SendError(c, consts.StatusInternalServerError, 0, "failed to get userinfo", nil, a.logger)
	}
	if !info.EmailVerified {
		return response.SendError(c, consts.StatusBadRequest, 0, "email not verified by provider", nil, a.logger)
	}

	user, codeStatus, err := a.authSvc.ProvisionOAuthUser("google", info.Sub, info.Email, info.Name)
	if err != nil {
		return response.SendError(c, codeStatus, 0, "failed to provision user", nil, a.logger)
	}

	// generate JWT
	jwtSecret := os.Getenv("JWT_SECRET")
	token, err := utils.GenerateToken(jwtSecret, user.ID, "user", 15*time.Minute)
	if err != nil {
		return response.SendError(c, consts.StatusInternalServerError, 0, "failed to generate token", nil, a.logger)
	}

	resp := map[string]interface{}{
		"token": token,
		"user": map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
		},
	}
	return response.SendSuccess(c, resp, "authenticated", consts.StatusOK, nil)
}

// GetMe godoc
// @Summary Get current authenticated user
// @Tags Auth
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {object} response.SuccessEnvelope
// @Router /auth/me [get]
func (a *AuthController) GetMe(c *fiber.Ctx) error {
	uid, ok := getUserIDFromCtx(c)
	if !ok {
		return response.SendError(c, consts.StatusUnauthorized, 0, "unauthenticated", nil, a.logger)
	}
	user, err := a.authSvc.GetCurrentUser(uid)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return response.SendError(c, consts.StatusUserNotFound, 0, "user not found", nil, a.logger)
		}
		return response.SendError(c, consts.StatusInternalServerError, 0, "failed to load user", nil, a.logger)
	}

	// build response payload
	name := ""
	if user.Name != nil {
		name = *user.Name
	}
	resp := map[string]interface{}{
		"id":    user.ID,
		"email": user.Email,
		"name":  name,
	}
	return response.SendSuccess(c, resp, "ok", consts.StatusOK, nil)
}

// GetOAuthAccounts godoc
// @Summary List linked OAuth accounts for current user
// @Tags Auth
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {object} response.SuccessEnvelope
// @Router /auth/oauth/accounts [get]
func (a *AuthController) GetOAuthAccounts(c *fiber.Ctx) error {
	uid, ok := getUserIDFromCtx(c)
	if !ok {
		return response.SendError(c, consts.StatusUnauthorized, 0, "unauthenticated", nil, a.logger)
	}
	list, err := a.authSvc.ListOAuthAccounts(uid)
	if err != nil {
		return response.SendError(c, consts.StatusInternalServerError, 0, "failed to list oauth accounts", nil, a.logger)
	}
	return response.SendSuccess(c, list, "ok", consts.StatusOK, nil)
}

// DeleteOAuthAccount godoc
// @Summary Unlink OAuth account
// @Tags Auth
// @Security ApiKeyAuth
// @Param id path string true "oauth account id"
// @Produce json
// @Success 200 {object} response.SuccessEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Router /auth/oauth/accounts/{id} [delete]
func (a *AuthController) DeleteOAuthAccount(c *fiber.Ctx) error {
	uid, ok := getUserIDFromCtx(c)
	if !ok {
		return response.SendError(c, consts.StatusUnauthorized, 0, "unauthenticated", nil, a.logger)
	}
	id := c.Params("id")
	if id == "" {
		return response.SendError(c, consts.StatusBadRequest, 0, "id required", nil, a.logger)
	}
	if err := a.authSvc.UnlinkOAuthAccount(uid, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return response.SendError(c, consts.StatusNotFound, 0, "oauth account not found", nil, a.logger)
		}
		return response.SendError(c, consts.StatusInternalServerError, 0, "failed to unlink", nil, a.logger)
	}
	return response.SendSuccess(c, nil, "unlinked", consts.StatusOK, nil)
}
