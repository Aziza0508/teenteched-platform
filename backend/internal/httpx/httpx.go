// Package httpx — JWT-аутентификация, ролевые guard'ы и ответы об ошибках.
package httpx

import (
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

const (
	CtxUserID = "userID"
	CtxRole   = "role"
)

// Роли
const (
	RoleSuperAdmin = "super_admin"
	RoleAdmin      = "admin"
	RoleMentor     = "mentor"
	RoleApplicant  = "applicant"
)

type ErrorBody struct {
	Error string `json:"error"`
}

func Err(c echo.Context, code int, msg string) error {
	return c.JSON(code, ErrorBody{Error: msg})
}

// SignToken выпускает JWT на 7 дней.
func SignToken(secret, userID, role string) (string, error) {
	claims := jwt.MapClaims{
		"sub":  userID,
		"role": role,
		"exp":  time.Now().Add(7 * 24 * time.Hour).Unix(),
		"iat":  time.Now().Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// AuthMiddleware проверяет Bearer-токен (или ?token= — для WebSocket).
func AuthMiddleware(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			raw := ""
			if h := c.Request().Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
				raw = strings.TrimPrefix(h, "Bearer ")
			} else if q := c.QueryParam("token"); q != "" {
				raw = q
			}
			if raw == "" {
				return Err(c, http.StatusUnauthorized, "требуется авторизация")
			}
			tok, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(secret), nil
			})
			if err != nil || !tok.Valid {
				return Err(c, http.StatusUnauthorized, "недействительный токен")
			}
			claims, ok := tok.Claims.(jwt.MapClaims)
			if !ok {
				return Err(c, http.StatusUnauthorized, "недействительный токен")
			}
			sub, _ := claims["sub"].(string)
			role, _ := claims["role"].(string)
			if sub == "" || role == "" {
				return Err(c, http.StatusUnauthorized, "недействительный токен")
			}
			c.Set(CtxUserID, sub)
			c.Set(CtxRole, role)
			return next(c)
		}
	}
}

// RequireRoles пускает только перечисленные роли (super_admin проходит всегда).
func RequireRoles(roles ...string) echo.MiddlewareFunc {
	allowed := map[string]bool{RoleSuperAdmin: true}
	for _, r := range roles {
		allowed[r] = true
	}
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if !allowed[Role(c)] {
				return Err(c, http.StatusForbidden, "недостаточно прав")
			}
			return next(c)
		}
	}
}

func UserID(c echo.Context) string { v, _ := c.Get(CtxUserID).(string); return v }
func Role(c echo.Context) string   { v, _ := c.Get(CtxRole).(string); return v }

// IsStaff — админ или суперадмин.
func IsStaff(role string) bool { return role == RoleAdmin || role == RoleSuperAdmin }
