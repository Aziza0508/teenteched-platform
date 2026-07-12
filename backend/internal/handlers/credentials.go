// Учётные данные порталов вузов. Логин и пароль хранятся зашифрованными
// (pgcrypto, pgp_sym_encrypt) с ключом Cfg.CredSecret. Пароль отдаётся
// только через RevealCredential.
package handlers

import (
	"bytes"
	"context"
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
)

// CredentialDTO — контракт Credential из types.ts (без пароля).
type CredentialDTO struct {
	ID             string    `json:"id"`
	ApplicantID    string    `json:"applicantId"`
	UniversityID   *string   `json:"universityId"`
	UniversityName string    `json:"universityName"`
	PortalName     string    `json:"portalName"`
	Login          string    `json:"login"`
	Notes          string    `json:"notes"`
	CreatedAt      time.Time `json:"createdAt"`
}

// credCols/credFrom: ключ шифрования — всегда параметр $1.
const credCols = `c.id, c.applicant_id, c.university_id, COALESCE(u.name,''),
	c.portal_name, pgp_sym_decrypt(c.login_enc, $1), c.notes, c.created_at`

const credFrom = ` FROM credentials c LEFT JOIN universities u ON u.id=c.university_id `

func scanCredential(row pgx.Row) (CredentialDTO, error) {
	var cr CredentialDTO
	err := row.Scan(&cr.ID, &cr.ApplicantID, &cr.UniversityID, &cr.UniversityName,
		&cr.PortalName, &cr.Login, &cr.Notes, &cr.CreatedAt)
	return cr, err
}

func (h *H) getCredential(ctx context.Context, id string) (CredentialDTO, error) {
	return scanCredential(h.App.Pool.QueryRow(ctx,
		`SELECT `+credCols+credFrom+`WHERE c.id=$2`, h.App.Cfg.CredSecret, id))
}

// credIsUUID — проверка формата UUID (8-4-4-4-12 hex); pgx не даёт SQLSTATE
// на кривой UUID-параметр, поэтому валидируем до запроса.
func credIsUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
				return false
			}
		}
	}
	return true
}

// credAccess: права на запись — владелец, назначенный ментор или staff.
// Возвращает applicant_id записи. Несуществующий/кривой id → pgx.ErrNoRows.
func (h *H) credAccess(ctx context.Context, uid, role, credID string) (string, bool, error) {
	if !credIsUUID(credID) {
		return "", false, pgx.ErrNoRows
	}
	var applicantID string
	err := h.App.Pool.QueryRow(ctx,
		`SELECT applicant_id FROM credentials WHERE id=$1`, credID).Scan(&applicantID)
	if err != nil {
		return "", false, err
	}
	ok, err := h.canAccessApplicant(ctx, uid, role, applicantID)
	if err != nil {
		return "", false, err
	}
	return applicantID, ok, nil
}

// ListCredentials — GET /api/credentials?applicantId=...
func (h *H) ListCredentials(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)

	applicantID := strings.TrimSpace(c.QueryParam("applicantId"))
	if applicantID == "" {
		applicantID = uid
	}
	if !credIsUUID(applicantID) {
		return httpx.Err(c, http.StatusBadRequest, "некорректный applicantId")
	}
	ok, err := h.canAccessApplicant(ctx, uid, role, applicantID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить доступ")
	}
	if !ok {
		return httpx.Err(c, http.StatusForbidden, "нет доступа к данным этого студента")
	}

	rows, err := h.App.Pool.Query(ctx,
		`SELECT `+credCols+credFrom+`WHERE c.applicant_id=$2 ORDER BY c.created_at`,
		h.App.Cfg.CredSecret, applicantID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить учётные данные")
	}
	defer rows.Close()

	out := make([]CredentialDTO, 0)
	for rows.Next() {
		cr, err := scanCredential(rows)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать учётные данные")
		}
		out = append(out, cr)
	}
	if rows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить учётные данные")
	}
	return c.JSON(http.StatusOK, out)
}

// CreateCredential — POST /api/credentials.
func (h *H) CreateCredential(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)

	var body struct {
		ApplicantID  *string `json:"applicantId"`
		UniversityID *string `json:"universityId"`
		PortalName   string  `json:"portalName"`
		Login        string  `json:"login"`
		Password     string  `json:"password"`
		Notes        string  `json:"notes"`
	}
	if err := c.Bind(&body); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}

	portalName := strings.TrimSpace(body.PortalName)
	if portalName == "" {
		return httpx.Err(c, http.StatusBadRequest, "укажите название портала")
	}
	if body.Login == "" {
		return httpx.Err(c, http.StatusBadRequest, "укажите логин")
	}
	if body.Password == "" {
		return httpx.Err(c, http.StatusBadRequest, "укажите пароль")
	}

	applicantID := uid
	if body.ApplicantID != nil && strings.TrimSpace(*body.ApplicantID) != "" {
		applicantID = strings.TrimSpace(*body.ApplicantID)
	}
	if !credIsUUID(applicantID) {
		return httpx.Err(c, http.StatusBadRequest, "некорректный applicantId")
	}
	ok, err := h.canAccessApplicant(ctx, uid, role, applicantID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить доступ")
	}
	if !ok {
		return httpx.Err(c, http.StatusForbidden, "нет доступа к данным этого студента")
	}

	// Пустая строка universityId — как NULL.
	var universityID *string
	if body.UniversityID != nil && strings.TrimSpace(*body.UniversityID) != "" {
		v := strings.TrimSpace(*body.UniversityID)
		if !credIsUUID(v) {
			return httpx.Err(c, http.StatusBadRequest, "некорректный universityId")
		}
		universityID = &v
	}

	var id string
	err = h.App.Pool.QueryRow(ctx,
		`INSERT INTO credentials (applicant_id, university_id, portal_name, login_enc, password_enc, notes)
		 VALUES ($1, $2, $3, pgp_sym_encrypt($4,$6), pgp_sym_encrypt($5,$6), $7)
		 RETURNING id`,
		applicantID, universityID, portalName, body.Login, body.Password,
		h.App.Cfg.CredSecret, body.Notes).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" { // нарушение FK
			return httpx.Err(c, http.StatusBadRequest, "студент или университет не найден")
		}
		return httpx.Err(c, http.StatusInternalServerError, "не удалось сохранить учётные данные")
	}

	cr, err := h.getCredential(ctx, id)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить учётные данные")
	}
	return c.JSON(http.StatusCreated, cr)
}

// UpdateCredential — PATCH /api/credentials/:id. Обновляет только присланные
// поля; login/password перешифровываются.
func (h *H) UpdateCredential(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)
	credID := c.Param("id")

	_, allowed, err := h.credAccess(ctx, uid, role, credID)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "запись не найдена")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить доступ")
	}
	if !allowed {
		return httpx.Err(c, http.StatusForbidden, "нет доступа к этой записи")
	}

	// json.RawMessage — отличаем «не прислано» от «прислан null».
	var body map[string]json.RawMessage
	if err := json.NewDecoder(c.Request().Body).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}

	sets := make([]string, 0, 5)
	args := make([]any, 0, 7)
	add := func(expr string, v any) {
		args = append(args, v)
		sets = append(sets, fmt.Sprintf(expr, len(args)))
	}
	// Ключ шифрования добавляем в args лениво — только если он нужен.
	keyPos := 0
	keyArg := func() int {
		if keyPos == 0 {
			args = append(args, h.App.Cfg.CredSecret)
			keyPos = len(args)
		}
		return keyPos
	}

	if raw, ok := body["universityId"]; ok {
		if string(bytes.TrimSpace(raw)) == "null" {
			add("university_id=$%d", (*string)(nil))
		} else {
			var s string
			if err := json.Unmarshal(raw, &s); err != nil {
				return httpx.Err(c, http.StatusBadRequest, "universityId должен быть строкой или null")
			}
			if s = strings.TrimSpace(s); s == "" {
				add("university_id=$%d", (*string)(nil))
			} else {
				if !credIsUUID(s) {
					return httpx.Err(c, http.StatusBadRequest, "некорректный universityId")
				}
				add("university_id=$%d", s)
			}
		}
	}
	if raw, ok := body["portalName"]; ok {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return httpx.Err(c, http.StatusBadRequest, "поле portalName должно быть строкой")
		}
		if s = strings.TrimSpace(s); s == "" {
			return httpx.Err(c, http.StatusBadRequest, "название портала не может быть пустым")
		}
		add("portal_name=$%d", s)
	}
	if raw, ok := body["login"]; ok {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return httpx.Err(c, http.StatusBadRequest, "поле login должно быть строкой")
		}
		if s == "" {
			return httpx.Err(c, http.StatusBadRequest, "логин не может быть пустым")
		}
		args = append(args, s)
		sets = append(sets, fmt.Sprintf("login_enc=pgp_sym_encrypt($%d,$%d)", len(args), keyArg()))
	}
	if raw, ok := body["password"]; ok {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return httpx.Err(c, http.StatusBadRequest, "поле password должно быть строкой")
		}
		if s == "" {
			return httpx.Err(c, http.StatusBadRequest, "пароль не может быть пустым")
		}
		args = append(args, s)
		sets = append(sets, fmt.Sprintf("password_enc=pgp_sym_encrypt($%d,$%d)", len(args), keyArg()))
	}
	if raw, ok := body["notes"]; ok {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return httpx.Err(c, http.StatusBadRequest, "поле notes должно быть строкой")
		}
		add("notes=$%d", s)
	}

	if len(sets) > 0 {
		args = append(args, credID)
		q := fmt.Sprintf(`UPDATE credentials SET %s, updated_at=now() WHERE id=$%d`,
			strings.Join(sets, ", "), len(args))
		if _, err := h.App.Pool.Exec(ctx, q, args...); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" { // нарушение FK
				return httpx.Err(c, http.StatusBadRequest, "университет не найден")
			}
			return httpx.Err(c, http.StatusInternalServerError, "не удалось обновить учётные данные")
		}
	}

	cr, err := h.getCredential(ctx, credID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить учётные данные")
	}
	return c.JSON(http.StatusOK, cr)
}

// DeleteCredential — DELETE /api/credentials/:id.
func (h *H) DeleteCredential(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)
	credID := c.Param("id")

	_, allowed, err := h.credAccess(ctx, uid, role, credID)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "запись не найдена")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить доступ")
	}
	if !allowed {
		return httpx.Err(c, http.StatusForbidden, "нет доступа к этой записи")
	}

	if _, err := h.App.Pool.Exec(ctx, `DELETE FROM credentials WHERE id=$1`, credID); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось удалить учётные данные")
	}
	return c.NoContent(http.StatusNoContent)
}

// RevealCredential — GET /api/credentials/:id/reveal. Единственное место,
// где расшифрованный пароль покидает БД.
func (h *H) RevealCredential(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)
	credID := c.Param("id")

	_, allowed, err := h.credAccess(ctx, uid, role, credID)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "запись не найдена")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить доступ")
	}
	if !allowed {
		return httpx.Err(c, http.StatusForbidden, "нет доступа к этой записи")
	}

	var password string
	err = h.App.Pool.QueryRow(ctx,
		`SELECT pgp_sym_decrypt(password_enc, $1) FROM credentials WHERE id=$2`,
		h.App.Cfg.CredSecret, credID).Scan(&password)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "запись не найдена")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось расшифровать пароль")
	}
	return c.JSON(http.StatusOK, map[string]string{"password": password})
}
