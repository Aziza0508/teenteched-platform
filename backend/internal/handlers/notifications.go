package handlers

// Уведомления текущего пользователя.

import (
	"net/http"
	"time"

	"teenteched/backend/internal/httpx"

	"github.com/labstack/echo/v4"
)

// NotificationDTO — контракт Notification из types.ts.
type NotificationDTO struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Link      string    `json:"link"`
	IsRead    bool      `json:"isRead"`
	CreatedAt time.Time `json:"createdAt"`
}

// ListNotifications — GET /api/notifications: последние 100 уведомлений пользователя.
func (h *H) ListNotifications(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)

	rows, err := h.App.Pool.Query(ctx,
		`SELECT id, kind, title, body, link, is_read, created_at
		 FROM notifications WHERE user_id=$1
		 ORDER BY created_at DESC LIMIT 100`, uid)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить уведомления")
	}
	defer rows.Close()

	out := make([]NotificationDTO, 0)
	for rows.Next() {
		var n NotificationDTO
		if err := rows.Scan(&n.ID, &n.Kind, &n.Title, &n.Body, &n.Link, &n.IsRead, &n.CreatedAt); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать уведомление")
		}
		out = append(out, n)
	}
	if rows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить уведомления")
	}
	return c.JSON(http.StatusOK, out)
}

// MarkAllNotificationsRead — POST /api/notifications/read-all.
func (h *H) MarkAllNotificationsRead(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)

	if _, err := h.App.Pool.Exec(ctx,
		`UPDATE notifications SET is_read=TRUE WHERE user_id=$1`, uid); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось отметить уведомления прочитанными")
	}
	return c.NoContent(http.StatusNoContent)
}
