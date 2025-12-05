package middleware

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"

	"github.com/habbazettt/receipto-backend/internal/consts"
	"github.com/habbazettt/receipto-backend/internal/response"
)

// JWTProtected returns a Fiber middleware that validates "Authorization: Bearer <token>".
func JWTProtected(secret string, logger *zap.Logger) fiber.Handler {
	if secret == "" {
		// Defensive fallback - middleware will reject all requests if no secret provided.
		return func(c *fiber.Ctx) error {
			return response.SendError(c, consts.StatusUnauthorized, 0, "authentication disabled (missing JWT secret)", nil, logger)
		}
	}

	return func(c *fiber.Ctx) error {
		auth := c.Get("Authorization", "")
		if auth == "" {
			return response.SendError(c, consts.StatusUnauthorized, 0, "missing authorization header", nil, logger)
		}

		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return response.SendError(c, consts.StatusUnauthorized, 0, "invalid authorization header format", nil, logger)
		}
		tokenStr := strings.TrimSpace(parts[1])
		if tokenStr == "" {
			return response.SendError(c, consts.StatusUnauthorized, 0, "empty bearer token", nil, logger)
		}

		// parse token
		parsed, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			// ensure signing method is HMAC
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenUnverifiable
			}
			return []byte(secret), nil
		})
		if err != nil {
			if logger != nil {
				logger.Debug("jwt_parse_failed", zap.Error(err))
			}
			return response.SendError(c, consts.StatusAuthTokenInvalid, 0, "invalid token", nil, logger)
		}

		if !parsed.Valid {
			return response.SendError(c, consts.StatusAuthTokenInvalid, 0, "invalid token", nil, logger)
		}

		// extract claims as map
		claims, ok := parsed.Claims.(jwt.MapClaims)
		if !ok {
			return response.SendError(c, consts.StatusAuthTokenInvalid, 0, "invalid token claims", nil, logger)
		}

		// check expiration explicitly if present
		if expRaw, found := claims["exp"]; found {
			expired := false
			switch v := expRaw.(type) {
			case float64:
				if time.Unix(int64(v), 0).Before(time.Now()) {
					expired = true
				}
			case json.Number:
				if i, err := v.Int64(); err == nil {
					if time.Unix(i, 0).Before(time.Now()) {
						expired = true
					}
				}
			case string:
				if i, err := strconv.ParseInt(v, 10, 64); err == nil {
					if time.Unix(i, 0).Before(time.Now()) {
						expired = true
					}
				}
			default:
				// ignore unknown formats
			}
			if expired {
				return response.SendError(c, consts.StatusAuthTokenExpired, 0, "token expired", nil, logger)
			}
		}

		// sub -> user id, role optional
		var userID string
		if sub, found := claims["sub"]; found {
			userID = toString(sub)
		}
		if userID == "" {
			return response.SendError(c, consts.StatusAuthTokenInvalid, 0, "token missing sub claim", nil, logger)
		}

		// set locals for downstream handlers
		c.Locals("user_id", userID)
		if role, found := claims["role"]; found {
			c.Locals("role", toString(role))
		}
		c.Locals("jwt_claims", claims)

		return c.Next()
	}
}

func toString(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	case []byte:
		return string(t)
	case float64:
		return strconv.FormatInt(int64(t), 10)
	case int64:
		return strconv.FormatInt(t, 10)
	case int:
		return strconv.Itoa(t)
	case json.Number:
		if i, err := t.Int64(); err == nil {
			return strconv.FormatInt(i, 10)
		}
		return t.String()
	default:
		return ""
	}
}