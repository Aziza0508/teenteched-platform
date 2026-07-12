// Package handlers — HTTP-хендлеры. Общие помощники и DTO — здесь,
// модули (auth, users, roadmaps, tasks, ...) — в соседних файлах.
package handlers

import (
	"context"
	"regexp"
	"time"

	"teenteched/backend/internal/app"
	"teenteched/backend/internal/httpx"

	"github.com/jackc/pgx/v5"
)

type H struct {
	App *app.App
}

func New(a *app.App) *H { return &H{App: a} }

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// validUUID — предварительная проверка формата, чтобы кривой id давал 404,
// а не 500 от постгреса (22P02).
func validUUID(s string) bool { return uuidRe.MatchString(s) }

// Country — общий DTO страны (id отдаётся строкой, контракт types.ts).
type Country struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	FlagEmoji string `json:"flagEmoji"`
	FlagURL   string `json:"flagUrl"`
}

// UserDTO — публичное представление пользователя (без пароля).
type UserDTO struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	FirstName   string    `json:"firstName"`
	LastName    string    `json:"lastName"`
	Phone       string    `json:"phone"`
	BirthDate   *string   `json:"birthDate"` // YYYY-MM-DD
	Address     string    `json:"address"`
	AvatarColor string    `json:"avatarColor"`
	IsActive    bool      `json:"isActive"`
	CreatedAt   time.Time `json:"createdAt"`
}

// UserCols — колонки для scanUser (использовать в SELECT ... FROM users).
const UserCols = `id, email, role, first_name, last_name, phone,
	to_char(birth_date,'YYYY-MM-DD'), address, avatar_color, is_active, created_at`

func scanUser(row pgx.Row) (UserDTO, error) {
	var u UserDTO
	err := row.Scan(&u.ID, &u.Email, &u.Role, &u.FirstName, &u.LastName, &u.Phone,
		&u.BirthDate, &u.Address, &u.AvatarColor, &u.IsActive, &u.CreatedAt)
	return u, err
}

func (h *H) getUserByID(ctx context.Context, id string) (UserDTO, error) {
	return scanUser(h.App.Pool.QueryRow(ctx,
		`SELECT `+UserCols+` FROM users WHERE id=$1`, id))
}

// canAccessApplicant: staff — всегда; ментор — если студент назначен ему;
// студент — только сам себя.
func (h *H) canAccessApplicant(ctx context.Context, viewerID, viewerRole, applicantID string) (bool, error) {
	if httpx.IsStaff(viewerRole) {
		return true, nil
	}
	if viewerID == applicantID {
		return true, nil
	}
	if viewerRole == httpx.RoleMentor {
		var ok bool
		err := h.App.Pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM mentor_assignments WHERE mentor_id=$1 AND applicant_id=$2)`,
			viewerID, applicantID).Scan(&ok)
		return ok, err
	}
	return false, nil
}

// Notify создаёт внутренние уведомления и пушит их в WebSocket.
// Здесь же — задел под Telegram: если у получателя есть telegram_chat_id,
// сообщение уйдёт и туда (реализация бота — отдельная фаза).
func (h *H) Notify(ctx context.Context, userIDs []string, kind, title, body, link string) {
	for _, uid := range userIDs {
		var id string
		var createdAt time.Time
		err := h.App.Pool.QueryRow(ctx,
			`INSERT INTO notifications (user_id, kind, title, body, link)
			 VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at`,
			uid, kind, title, body, link).Scan(&id, &createdAt)
		if err != nil {
			continue
		}
		h.App.Hub.SendToUsers([]string{uid}, "notification.new", map[string]any{
			"id": id, "kind": kind, "title": title, "body": body,
			"link": link, "isRead": false, "createdAt": createdAt,
		})
	}
}
