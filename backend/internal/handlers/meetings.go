// Встречи студента и ментора: список, создание, изменение, отмена.
package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"teenteched/backend/internal/httpx"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

// MeetingDTO — форма Meeting из frontend/src/api/types.ts.
type MeetingDTO struct {
	ID            string    `json:"id"`
	ApplicantID   string    `json:"applicantId"`
	ApplicantName string    `json:"applicantName"`
	MentorID      string    `json:"mentorId"`
	MentorName    string    `json:"mentorName"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	StartsAt      time.Time `json:"startsAt"`
	EndsAt        time.Time `json:"endsAt"`
	MeetingLink   string    `json:"meetingLink"`
	RecordingURL  string    `json:"recordingUrl"`
	TranscriptURL string    `json:"transcriptUrl"`
	Status        string    `json:"status"`
}

const meetingCols = `m.id, m.applicant_id, trim(a.first_name || ' ' || a.last_name),
	m.mentor_id, trim(mu.first_name || ' ' || mu.last_name),
	m.title, m.description, m.starts_at, m.ends_at,
	m.meeting_link, m.recording_url, m.transcript_url, m.status`

const meetingFrom = ` FROM meetings m
	JOIN users a ON a.id = m.applicant_id
	JOIN users mu ON mu.id = m.mentor_id`

func scanMeeting(row pgx.Row) (MeetingDTO, error) {
	var m MeetingDTO
	err := row.Scan(&m.ID, &m.ApplicantID, &m.ApplicantName, &m.MentorID, &m.MentorName,
		&m.Title, &m.Description, &m.StartsAt, &m.EndsAt,
		&m.MeetingLink, &m.RecordingURL, &m.TranscriptURL, &m.Status)
	return m, err
}

func (h *H) getMeetingByID(ctx context.Context, id string) (MeetingDTO, error) {
	return scanMeeting(h.App.Pool.QueryRow(ctx,
		`SELECT `+meetingCols+meetingFrom+` WHERE m.id=$1`, id))
}

// parseMeetingTime: сначала RFC3339, при неудаче — дата YYYY-MM-DD.
func parseMeetingTime(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02", s)
}

// isMeetingID — проверка формата UUID, чтобы кривой id не превращался в SQL-ошибку.
func isMeetingID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, ch := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if ch != '-' {
				return false
			}
			continue
		}
		isHex := (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
		if !isHex {
			return false
		}
	}
	return true
}

// meetingWhen — дата встречи для текста уведомления.
func meetingWhen(t time.Time) string {
	return t.Format("02.01.2006 в 15:04")
}

// ListMeetings — GET /api/meetings?from=&to=
// applicant видит свои встречи, mentor — свои, staff — все.
func (h *H) ListMeetings(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)

	where := make([]string, 0, 3)
	args := make([]any, 0, 3)

	switch {
	case httpx.IsStaff(role):
		// без ограничений
	case role == httpx.RoleMentor:
		args = append(args, uid)
		where = append(where, fmt.Sprintf("m.mentor_id=$%d", len(args)))
	case role == httpx.RoleApplicant:
		args = append(args, uid)
		where = append(where, fmt.Sprintf("m.applicant_id=$%d", len(args)))
	default:
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав")
	}

	if v := c.QueryParam("from"); v != "" {
		t, err := parseMeetingTime(v)
		if err != nil {
			return httpx.Err(c, http.StatusBadRequest, "некорректный параметр from")
		}
		args = append(args, t)
		where = append(where, fmt.Sprintf("m.starts_at >= $%d", len(args)))
	}
	if v := c.QueryParam("to"); v != "" {
		t, err := parseMeetingTime(v)
		if err != nil {
			return httpx.Err(c, http.StatusBadRequest, "некорректный параметр to")
		}
		args = append(args, t)
		where = append(where, fmt.Sprintf("m.starts_at <= $%d", len(args)))
	}

	q := `SELECT ` + meetingCols + meetingFrom
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += " ORDER BY m.starts_at"

	rows, err := h.App.Pool.Query(ctx, q, args...)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить встречи")
	}
	defer rows.Close()

	list := make([]MeetingDTO, 0)
	for rows.Next() {
		m, err := scanMeeting(rows)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать встречу")
		}
		list = append(list, m)
	}
	if rows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить встречи")
	}
	return c.JSON(http.StatusOK, list)
}

// CreateMeeting — POST /api/meetings. Право: staff или ментор (только своим студентам).
func (h *H) CreateMeeting(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)

	if !httpx.IsStaff(role) && role != httpx.RoleMentor {
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав")
	}

	var in struct {
		ApplicantID string `json:"applicantId"`
		Title       string `json:"title"`
		Description string `json:"description"`
		StartsAt    string `json:"startsAt"`
		EndsAt      string `json:"endsAt"`
		MeetingLink string `json:"meetingLink"`
	}
	if err := c.Bind(&in); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.ApplicantID == "" || in.Title == "" || in.StartsAt == "" || in.EndsAt == "" {
		return httpx.Err(c, http.StatusBadRequest, "обязательные поля: applicantId, title, startsAt, endsAt")
	}
	if !isMeetingID(in.ApplicantID) {
		return httpx.Err(c, http.StatusBadRequest, "некорректный applicantId")
	}
	starts, err := parseMeetingTime(in.StartsAt)
	if err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректная дата startsAt")
	}
	ends, err := parseMeetingTime(in.EndsAt)
	if err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректная дата endsAt")
	}
	if !ends.After(starts) {
		return httpx.Err(c, http.StatusBadRequest, "окончание встречи должно быть позже начала")
	}

	var exists bool
	if err := h.App.Pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND role='applicant')`,
		in.ApplicantID).Scan(&exists); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить студента")
	}
	if !exists {
		return httpx.Err(c, http.StatusNotFound, "студент не найден")
	}

	// Кто будет ментором встречи.
	mentorID := uid
	if role == httpx.RoleMentor {
		ok, err := h.canAccessApplicant(ctx, uid, role, in.ApplicantID)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить доступ")
		}
		if !ok {
			return httpx.Err(c, http.StatusForbidden, "можно создавать встречи только со своими студентами")
		}
	} else {
		// staff: действующий ментор студента из назначений, если его нет — сам создатель.
		err := h.App.Pool.QueryRow(ctx,
			`SELECT ma.mentor_id FROM mentor_assignments ma
			 JOIN users u ON u.id = ma.mentor_id AND u.role='mentor' AND u.is_active
			 WHERE ma.applicant_id=$1
			 ORDER BY ma.created_at DESC LIMIT 1`, in.ApplicantID).Scan(&mentorID)
		if errors.Is(err, pgx.ErrNoRows) {
			mentorID = uid
		} else if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось определить ментора")
		}
	}

	var id string
	err = h.App.Pool.QueryRow(ctx,
		`INSERT INTO meetings (applicant_id, mentor_id, title, description, starts_at, ends_at, meeting_link, created_by)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		in.ApplicantID, mentorID, in.Title, in.Description, starts, ends, in.MeetingLink, uid).Scan(&id)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось создать встречу")
	}

	m, err := h.getMeetingByID(ctx, id)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить встречу")
	}

	h.Notify(ctx, []string{in.ApplicantID}, "meeting",
		"Встреча: "+in.Title,
		"Запланирована встреча "+meetingWhen(starts), "/meetings")

	return c.JSON(http.StatusCreated, m)
}

// UpdateMeeting — PATCH /api/meetings/:id. Право: staff или ментор встречи.
func (h *H) UpdateMeeting(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)

	id := c.Param("id")
	if !isMeetingID(id) {
		return httpx.Err(c, http.StatusNotFound, "встреча не найдена")
	}

	var mentorID string
	var curStarts, curEnds time.Time
	err := h.App.Pool.QueryRow(ctx,
		`SELECT mentor_id, starts_at, ends_at FROM meetings WHERE id=$1`, id).
		Scan(&mentorID, &curStarts, &curEnds)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "встреча не найдена")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить встречу")
	}
	if !httpx.IsStaff(role) && uid != mentorID {
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав")
	}

	var in struct {
		Title         *string `json:"title"`
		Description   *string `json:"description"`
		StartsAt      *string `json:"startsAt"`
		EndsAt        *string `json:"endsAt"`
		MeetingLink   *string `json:"meetingLink"`
		RecordingURL  *string `json:"recordingUrl"`
		TranscriptURL *string `json:"transcriptUrl"`
		Status        *string `json:"status"`
	}
	if err := c.Bind(&in); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}

	set := make([]string, 0, 8)
	args := make([]any, 0, 9)
	add := func(col string, v any) {
		args = append(args, v)
		set = append(set, fmt.Sprintf("%s=$%d", col, len(args)))
	}

	if in.Title != nil {
		t := strings.TrimSpace(*in.Title)
		if t == "" {
			return httpx.Err(c, http.StatusBadRequest, "название не может быть пустым")
		}
		add("title", t)
	}
	if in.Description != nil {
		add("description", *in.Description)
	}
	newStarts, newEnds := curStarts, curEnds
	if in.StartsAt != nil {
		t, err := parseMeetingTime(*in.StartsAt)
		if err != nil {
			return httpx.Err(c, http.StatusBadRequest, "некорректная дата startsAt")
		}
		newStarts = t
		add("starts_at", t)
	}
	if in.EndsAt != nil {
		t, err := parseMeetingTime(*in.EndsAt)
		if err != nil {
			return httpx.Err(c, http.StatusBadRequest, "некорректная дата endsAt")
		}
		newEnds = t
		add("ends_at", t)
	}
	if (in.StartsAt != nil || in.EndsAt != nil) && !newEnds.After(newStarts) {
		return httpx.Err(c, http.StatusBadRequest, "окончание встречи должно быть позже начала")
	}
	if in.MeetingLink != nil {
		add("meeting_link", *in.MeetingLink)
	}
	if in.RecordingURL != nil {
		add("recording_url", *in.RecordingURL)
	}
	if in.TranscriptURL != nil {
		add("transcript_url", *in.TranscriptURL)
	}
	if in.Status != nil {
		switch *in.Status {
		case "scheduled", "completed", "cancelled":
		default:
			return httpx.Err(c, http.StatusBadRequest, "некорректный статус встречи")
		}
		add("status", *in.Status)
	}

	if len(set) > 0 {
		args = append(args, id)
		_, err = h.App.Pool.Exec(ctx,
			fmt.Sprintf(`UPDATE meetings SET %s WHERE id=$%d`, strings.Join(set, ", "), len(args)),
			args...)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось обновить встречу")
		}
	}

	m, err := h.getMeetingByID(ctx, id)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить встречу")
	}
	return c.JSON(http.StatusOK, m)
}

// DeleteMeeting — DELETE /api/meetings/:id. Право: staff или ментор встречи.
func (h *H) DeleteMeeting(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)

	id := c.Param("id")
	if !isMeetingID(id) {
		return httpx.Err(c, http.StatusNotFound, "встреча не найдена")
	}

	var mentorID, applicantID, title string
	var starts time.Time
	err := h.App.Pool.QueryRow(ctx,
		`SELECT mentor_id, applicant_id, title, starts_at FROM meetings WHERE id=$1`, id).
		Scan(&mentorID, &applicantID, &title, &starts)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "встреча не найдена")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить встречу")
	}
	if !httpx.IsStaff(role) && uid != mentorID {
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав")
	}

	if _, err := h.App.Pool.Exec(ctx, `DELETE FROM meetings WHERE id=$1`, id); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось удалить встречу")
	}

	h.Notify(ctx, []string{applicantID}, "meeting",
		"Встреча отменена: "+title,
		"Встреча "+meetingWhen(starts)+" отменена", "/meetings")

	return c.NoContent(http.StatusNoContent)
}
