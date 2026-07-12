package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"teenteched/backend/internal/httpx"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

const maxAttachmentSize = 25 << 20 // 25 МБ

// AttachmentDTO — контракт types.ts Attachment (file_key наружу не отдаём).
type AttachmentDTO struct {
	ID             string    `json:"id"`
	OwnerID        string    `json:"ownerId"`
	UploadedBy     *string   `json:"uploadedBy"`
	UploadedByName string    `json:"uploadedByName"`
	Kind           string    `json:"kind"`
	Title          string    `json:"title"`
	Category       string    `json:"category"`
	URL            string    `json:"url"`
	MimeType       string    `json:"mimeType"`
	SizeBytes      int64     `json:"sizeBytes"`
	CreatedAt      time.Time `json:"createdAt"`
}

const attCols = `a.id, a.owner_id, a.uploaded_by,
	COALESCE(TRIM(u.first_name || ' ' || u.last_name), ''),
	a.kind, a.title, a.category, a.url, a.mime_type, a.size_bytes, a.created_at`

const attFrom = ` FROM attachments a LEFT JOIN users u ON u.id = a.uploaded_by`

func scanAttachment(row pgx.Row) (AttachmentDTO, error) {
	var a AttachmentDTO
	err := row.Scan(&a.ID, &a.OwnerID, &a.UploadedBy, &a.UploadedByName,
		&a.Kind, &a.Title, &a.Category, &a.URL, &a.MimeType, &a.SizeBytes, &a.CreatedAt)
	return a, err
}

func (h *H) getAttachment(ctx context.Context, id string) (AttachmentDTO, error) {
	return scanAttachment(h.App.Pool.QueryRow(ctx,
		`SELECT `+attCols+attFrom+` WHERE a.id=$1`, id))
}

var attCategories = map[string]bool{
	"essay": true, "passport": true, "transcript": true, "motivation": true,
	"recommendation": true, "link": true, "other": true,
}

// safeFileName оставляет буквы/цифры/._- (в т.ч. кириллицу), остальное → '_'.
func safeFileName(name string) string {
	name = filepath.Base(name)
	name = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, name)
	if name == "" || name == "." || name == ".." {
		return "file"
	}
	return name
}

// GET /api/attachments?ownerId=
func (h *H) ListAttachments(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)

	ownerID := c.QueryParam("ownerId")
	if ownerID == "" {
		ownerID = uid
	}
	if !validUUID(ownerID) {
		return httpx.Err(c, http.StatusBadRequest, "некорректный идентификатор")
	}
	ok, err := h.canAccessApplicant(ctx, uid, role, ownerID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить доступ")
	}
	if !ok {
		return httpx.Err(c, http.StatusForbidden, "нет доступа к документам этого студента")
	}

	rows, err := h.App.Pool.Query(ctx,
		`SELECT `+attCols+attFrom+` WHERE a.owner_id=$1 ORDER BY a.created_at DESC`, ownerID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить документы")
	}
	defer rows.Close()

	list := make([]AttachmentDTO, 0)
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить документы")
		}
		list = append(list, a)
	}
	if rows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить документы")
	}
	return c.JSON(http.StatusOK, list)
}

// POST /api/attachments — multipart (файл) или JSON (ссылка).
func (h *H) CreateAttachment(c echo.Context) error {
	if strings.Contains(c.Request().Header.Get(echo.HeaderContentType), "multipart/form-data") {
		return h.createAttachmentFile(c)
	}
	return h.createAttachmentLink(c)
}

func (h *H) createAttachmentFile(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)

	file, err := c.FormFile("file")
	if err != nil {
		return httpx.Err(c, http.StatusBadRequest, "файл не передан")
	}
	if file.Size > maxAttachmentSize {
		return httpx.Err(c, http.StatusBadRequest, "файл слишком большой (максимум 25 МБ)")
	}

	title := strings.TrimSpace(c.FormValue("title"))
	if title == "" {
		title = file.Filename
	}
	category := c.FormValue("category")
	if category == "" {
		category = "other"
	}
	if !attCategories[category] {
		return httpx.Err(c, http.StatusBadRequest, "недопустимая категория документа")
	}
	ownerID := c.FormValue("ownerId")
	if ownerID == "" {
		ownerID = uid
	}
	if ownerID != uid {
		ok, err := h.canAccessApplicant(ctx, uid, role, ownerID)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить доступ")
		}
		if !ok {
			return httpx.Err(c, http.StatusForbidden, "нет доступа к документам этого студента")
		}
	}
	mime := file.Header.Get("Content-Type")

	// Сначала вставляем строку (получаем uuid), затем кладём файл под ключ с этим id.
	var id string
	err = h.App.Pool.QueryRow(ctx,
		`INSERT INTO attachments (owner_id, uploaded_by, kind, title, category, mime_type, size_bytes)
		 VALUES ($1,$2,'file',$3,$4,$5,$6) RETURNING id`,
		ownerID, uid, title, category, mime, file.Size).Scan(&id)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось создать документ")
	}
	key := fmt.Sprintf("attachments/%s/%s", id, safeFileName(file.Filename))

	src, err := file.Open()
	if err != nil {
		_, _ = h.App.Pool.Exec(ctx, `DELETE FROM attachments WHERE id=$1`, id)
		return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать файл")
	}
	defer src.Close()
	if err := h.App.Store.Put(key, src); err != nil {
		_, _ = h.App.Pool.Exec(ctx, `DELETE FROM attachments WHERE id=$1`, id)
		return httpx.Err(c, http.StatusInternalServerError, "не удалось сохранить файл")
	}
	if _, err := h.App.Pool.Exec(ctx, `UPDATE attachments SET file_key=$1 WHERE id=$2`, key, id); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось сохранить файл")
	}

	att, err := h.getAttachment(ctx, id)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить документ")
	}
	h.notifyAttachment(ctx, uid, role, ownerID, att)
	return c.JSON(http.StatusCreated, att)
}

func (h *H) createAttachmentLink(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)

	var body struct {
		Kind     string `json:"kind"`
		Title    string `json:"title"`
		URL      string `json:"url"`
		OwnerID  string `json:"ownerId"`
		Category string `json:"category"`
	}
	if err := c.Bind(&body); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректный запрос")
	}
	if body.Kind != "link" {
		return httpx.Err(c, http.StatusBadRequest, "ожидается файл (multipart) или ссылка (kind='link')")
	}
	if strings.TrimSpace(body.URL) == "" {
		return httpx.Err(c, http.StatusBadRequest, "укажите ссылку")
	}
	title := strings.TrimSpace(body.Title)
	if title == "" {
		return httpx.Err(c, http.StatusBadRequest, "укажите название")
	}
	category := body.Category
	if category == "" {
		category = "link"
	}
	if !attCategories[category] {
		return httpx.Err(c, http.StatusBadRequest, "недопустимая категория документа")
	}
	ownerID := body.OwnerID
	if ownerID == "" {
		ownerID = uid
	}
	if ownerID != uid {
		ok, err := h.canAccessApplicant(ctx, uid, role, ownerID)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить доступ")
		}
		if !ok {
			return httpx.Err(c, http.StatusForbidden, "нет доступа к документам этого студента")
		}
	}

	var id string
	err := h.App.Pool.QueryRow(ctx,
		`INSERT INTO attachments (owner_id, uploaded_by, kind, title, category, url)
		 VALUES ($1,$2,'link',$3,$4,$5) RETURNING id`,
		ownerID, uid, title, category, strings.TrimSpace(body.URL)).Scan(&id)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось создать ссылку")
	}

	att, err := h.getAttachment(ctx, id)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить документ")
	}
	h.notifyAttachment(ctx, uid, role, ownerID, att)
	return c.JSON(http.StatusCreated, att)
}

// notifyAttachment: чужая загрузка → владельцу; студент сам загрузил → его менторам.
func (h *H) notifyAttachment(ctx context.Context, uploaderID, uploaderRole, ownerID string, att AttachmentDTO) {
	if uploaderID != ownerID {
		h.Notify(ctx, []string{ownerID}, "info", "Новый документ", att.Title, "/attachments")
		return
	}
	if uploaderRole != httpx.RoleApplicant {
		return
	}
	rows, err := h.App.Pool.Query(ctx,
		`SELECT mentor_id FROM mentor_assignments WHERE applicant_id=$1`, ownerID)
	if err != nil {
		return
	}
	defer rows.Close()
	mentorIDs := make([]string, 0)
	for rows.Next() {
		var mid string
		if rows.Scan(&mid) == nil {
			mentorIDs = append(mentorIDs, mid)
		}
	}
	if len(mentorIDs) > 0 {
		h.Notify(ctx, mentorIDs, "info", "Новый документ от студента", att.Title, "/students/"+ownerID)
	}
}

// GET /api/attachments/:id/download
func (h *H) DownloadAttachment(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)
	id := c.Param("id")
	if !validUUID(id) {
		return httpx.Err(c, http.StatusNotFound, "вложение не найдено")
	}

	var ownerID, kind, title, fileKey, mime string
	err := h.App.Pool.QueryRow(ctx,
		`SELECT owner_id, kind, title, file_key, mime_type FROM attachments WHERE id=$1`,
		id).Scan(&ownerID, &kind, &title, &fileKey, &mime)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "документ не найден")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить документ")
	}

	ok, err := h.canAccessApplicant(ctx, uid, role, ownerID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить доступ")
	}
	if !ok {
		return httpx.Err(c, http.StatusForbidden, "нет доступа к этому документу")
	}
	if kind != "file" {
		return httpx.Err(c, http.StatusBadRequest, "это ссылка, а не файл")
	}

	rc, err := h.App.Store.Get(fileKey)
	if err != nil {
		return httpx.Err(c, http.StatusNotFound, "файл не найден в хранилище")
	}
	defer rc.Close()

	if mime == "" {
		mime = "application/octet-stream"
	}
	c.Response().Header().Set(echo.HeaderContentDisposition,
		"attachment; filename*=UTF-8''"+url.PathEscape(title))
	return c.Stream(http.StatusOK, mime, rc)
}

// DELETE /api/attachments/:id
func (h *H) DeleteAttachment(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)
	id := c.Param("id")
	if !validUUID(id) {
		return httpx.Err(c, http.StatusNotFound, "вложение не найдено")
	}

	var ownerID, kind, fileKey string
	var uploadedBy *string
	err := h.App.Pool.QueryRow(ctx,
		`SELECT owner_id, uploaded_by, kind, file_key FROM attachments WHERE id=$1`,
		id).Scan(&ownerID, &uploadedBy, &kind, &fileKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "документ не найден")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить документ")
	}

	// Разрешено: staff, владелец, его ментор (всё покрывает canAccessApplicant) или загрузивший.
	ok, err := h.canAccessApplicant(ctx, uid, role, ownerID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить доступ")
	}
	if !ok && !(uploadedBy != nil && *uploadedBy == uid) {
		return httpx.Err(c, http.StatusForbidden, "нет прав на удаление этого документа")
	}

	if kind == "file" && fileKey != "" {
		_ = h.App.Store.Delete(fileKey) // ошибку хранилища игнорируем
	}
	if _, err := h.App.Pool.Exec(ctx, `DELETE FROM attachments WHERE id=$1`, id); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось удалить документ")
	}
	return c.NoContent(http.StatusNoContent)
}
