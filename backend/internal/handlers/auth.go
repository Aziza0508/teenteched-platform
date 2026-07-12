// Аутентификация и профиль текущего пользователя: Login, Me, UpdateProfile.
package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"teenteched/backend/internal/httpx"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

// loginResponse — контракт api.login: {token, user}.
type loginResponse struct {
	Token string  `json:"token"`
	User  UserDTO `json:"user"`
}

// Login — POST /api/auth/login.
func (h *H) Login(c echo.Context) error {
	ctx := c.Request().Context()

	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.Bind(&body); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	email := strings.ToLower(strings.TrimSpace(body.Email))
	if email == "" || body.Password == "" {
		return httpx.Err(c, http.StatusBadRequest, "укажите email и пароль")
	}

	var (
		id, role, hash string
		isActive       bool
	)
	err := h.App.Pool.QueryRow(ctx,
		`SELECT id, role, password_hash, is_active FROM users WHERE lower(email)=$1`, email).
		Scan(&id, &role, &hash, &isActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusUnauthorized, "неверный email или пароль")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось выполнить вход")
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(body.Password)) != nil {
		return httpx.Err(c, http.StatusUnauthorized, "неверный email или пароль")
	}
	if !isActive {
		return httpx.Err(c, http.StatusForbidden, "аккаунт деактивирован")
	}

	token, err := httpx.SignToken(h.App.Cfg.JWTSecret, id, role)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось выпустить токен")
	}
	user, err := h.getUserByID(ctx, id)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить профиль")
	}
	return c.JSON(http.StatusOK, loginResponse{Token: token, User: user})
}

// Me — GET /api/auth/me.
func (h *H) Me(c echo.Context) error {
	ctx := c.Request().Context()
	u, err := h.getUserByID(ctx, httpx.UserID(c))
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "пользователь не найден")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить профиль")
	}
	return c.JSON(http.StatusOK, u)
}

// UpdateProfile — PATCH /api/profile. Обновляет только присланные поля;
// сырые json.RawMessage нужны, чтобы отличить «поле не прислано» от «прислан null».
func (h *H) UpdateProfile(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)

	var body map[string]json.RawMessage
	if err := json.NewDecoder(c.Request().Body).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}

	sets := make([]string, 0, 6)
	args := make([]any, 0, 7)
	add := func(expr string, v any) {
		args = append(args, v)
		sets = append(sets, fmt.Sprintf(expr, len(args)))
	}

	// Простые строковые поля.
	for _, f := range []struct{ key, col string }{
		{"firstName", "first_name"},
		{"lastName", "last_name"},
		{"phone", "phone"},
		{"address", "address"},
	} {
		raw, ok := body[f.key]
		if !ok {
			continue
		}
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return httpx.Err(c, http.StatusBadRequest, "поле "+f.key+" должно быть строкой")
		}
		s = strings.TrimSpace(s)
		if f.key == "firstName" && s == "" {
			return httpx.Err(c, http.StatusBadRequest, "имя не может быть пустым")
		}
		add(f.col+"=$%d", s)
	}

	// birthDate: строка YYYY-MM-DD или null (очистить).
	if raw, ok := body["birthDate"]; ok {
		if string(bytes.TrimSpace(raw)) == "null" {
			add("birth_date=$%d::date", (*string)(nil))
		} else {
			var s string
			if err := json.Unmarshal(raw, &s); err != nil {
				return httpx.Err(c, http.StatusBadRequest, "birthDate должен быть строкой YYYY-MM-DD или null")
			}
			if _, err := time.Parse("2006-01-02", s); err != nil {
				return httpx.Err(c, http.StatusBadRequest, "birthDate должен быть в формате YYYY-MM-DD")
			}
			add("birth_date=$%d::date", &s)
		}
	}

	// email: нормализуем в нижний регистр и проверяем уникальность.
	if raw, ok := body["email"]; ok {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return httpx.Err(c, http.StatusBadRequest, "поле email должно быть строкой")
		}
		email := strings.ToLower(strings.TrimSpace(s))
		if email == "" || !strings.Contains(email, "@") {
			return httpx.Err(c, http.StatusBadRequest, "некорректный email")
		}
		var taken bool
		if err := h.App.Pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM users WHERE lower(email)=$1 AND id<>$2)`,
			email, uid).Scan(&taken); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить email")
		}
		if taken {
			return httpx.Err(c, http.StatusBadRequest, "этот email уже используется")
		}
		add("email=$%d", email)
	}

	// Нечего обновлять — просто вернуть текущий профиль.
	if len(sets) == 0 {
		u, err := h.getUserByID(ctx, uid)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить профиль")
		}
		return c.JSON(http.StatusOK, u)
	}

	args = append(args, uid)
	q := fmt.Sprintf(`UPDATE users SET %s, updated_at=now() WHERE id=$%d RETURNING `+UserCols,
		strings.Join(sets, ", "), len(args))
	u, err := scanUser(h.App.Pool.QueryRow(ctx, q, args...))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.Err(c, http.StatusNotFound, "пользователь не найден")
		}
		var pgErr *pgconn.PgError
		// Гонка по уникальности email между проверкой и UPDATE.
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return httpx.Err(c, http.StatusBadRequest, "этот email уже используется")
		}
		return httpx.Err(c, http.StatusInternalServerError, "не удалось обновить профиль")
	}
	return c.JSON(http.StatusOK, u)
}
