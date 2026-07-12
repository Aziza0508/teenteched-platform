// Модуль users: администрирование пользователей, назначение менторов,
// сводка студентов ментора и список контактов для чатов.
package handlers

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"teenteched/backend/internal/httpx"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

// contactDTO — с кем можно начать чат (Contact из types.ts).
type contactDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	AvatarColor string `json:"avatarColor"`
}

// Локальные DTO для сводки студентов ментора — формы Roadmap/Meeting из types.ts.
type studentCountryDTO struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	FlagEmoji string `json:"flagEmoji"`
	FlagURL   string `json:"flagUrl"`
}

type studentProgressDTO struct {
	Total   int `json:"total"`
	Done    int `json:"done"`
	Percent int `json:"percent"`
}

type studentRoadmapDTO struct {
	ID            string             `json:"id"`
	ApplicantID   string             `json:"applicantId"`
	ApplicantName string             `json:"applicantName"`
	MentorID      *string            `json:"mentorId"`
	MentorName    string             `json:"mentorName"`
	Name          string             `json:"name"`
	Degree        string             `json:"degree"`
	Year          int                `json:"year"`
	Status        string             `json:"status"`
	Country       studentCountryDTO  `json:"country"`
	Progress      studentProgressDTO `json:"progress"`
	CreatedAt     time.Time          `json:"createdAt"`
}

type studentMeetingDTO struct {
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

type studentSummaryDTO struct {
	Student     UserDTO            `json:"student"`
	Roadmap     *studentRoadmapDTO `json:"roadmap"`
	OpenTasks   int                `json:"openTasks"`
	NextMeeting *studentMeetingDTO `json:"nextMeeting"`
}

// userLookupErr переводит ошибку выборки пользователя в HTTP-ответ:
// не найден / кривой UUID → 404, иначе 500.
func userLookupErr(c echo.Context, err error, notFoundMsg string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, notFoundMsg)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "22P02" { // invalid_text_representation
		return httpx.Err(c, http.StatusNotFound, notFoundMsg)
	}
	return httpx.Err(c, http.StatusInternalServerError, "ошибка базы данных")
}

// ListUsers — GET /api/users?role=&q=&active=
func (h *H) ListUsers(c echo.Context) error {
	ctx := c.Request().Context()

	sql := `SELECT ` + UserCols + ` FROM users WHERE TRUE`
	args := make([]any, 0, 3)

	if role := c.QueryParam("role"); role != "" {
		args = append(args, role)
		sql += fmt.Sprintf(" AND role=$%d", len(args))
	}
	if q := c.QueryParam("q"); q != "" {
		args = append(args, "%"+q+"%")
		n := len(args)
		sql += fmt.Sprintf(" AND (first_name ILIKE $%d OR last_name ILIKE $%d OR email ILIKE $%d)", n, n, n)
	}
	if active := c.QueryParam("active"); active == "true" || active == "false" {
		args = append(args, active == "true")
		sql += fmt.Sprintf(" AND is_active=$%d", len(args))
	}
	sql += " ORDER BY created_at"

	rows, err := h.App.Pool.Query(ctx, sql, args...)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить список пользователей")
	}
	defer rows.Close()

	users := make([]UserDTO, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать данные пользователя")
		}
		users = append(users, u)
	}
	if rows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить список пользователей")
	}
	return c.JSON(http.StatusOK, users)
}

// CreateUser — POST /api/users
func (h *H) CreateUser(c echo.Context) error {
	ctx := c.Request().Context()

	var req struct {
		Email     string `json:"email"`
		Password  string `json:"password"`
		Role      string `json:"role"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Phone     string `json:"phone"`
	}
	if err := c.Bind(&req); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	req.Email = strings.TrimSpace(req.Email)
	req.FirstName = strings.TrimSpace(req.FirstName)
	if req.Email == "" || req.Password == "" || req.Role == "" || req.FirstName == "" {
		return httpx.Err(c, http.StatusBadRequest, "заполните email, пароль, роль и имя")
	}

	switch req.Role {
	case httpx.RoleSuperAdmin:
		return httpx.Err(c, http.StatusForbidden, "создавать пользователей с ролью super_admin запрещено")
	case httpx.RoleAdmin:
		if httpx.Role(c) != httpx.RoleSuperAdmin {
			return httpx.Err(c, http.StatusForbidden, "создавать администраторов может только super_admin")
		}
	case httpx.RoleMentor, httpx.RoleApplicant:
		// допустимые роли
	default:
		return httpx.Err(c, http.StatusBadRequest, "недопустимая роль")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось обработать пароль")
	}

	u, err := scanUser(h.App.Pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, role, first_name, last_name, phone)
		 VALUES ($1,$2,$3,$4,$5,$6)
		 RETURNING `+UserCols,
		req.Email, string(hash), req.Role,
		req.FirstName, strings.TrimSpace(req.LastName), strings.TrimSpace(req.Phone)))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			return httpx.Err(c, http.StatusBadRequest, "пользователь с таким email уже существует")
		}
		return httpx.Err(c, http.StatusInternalServerError, "не удалось создать пользователя")
	}

	h.Notify(ctx, []string{u.ID}, "info", "Добро пожаловать в TeenTechEd", "Ваш аккаунт создан", "")
	return c.JSON(http.StatusCreated, u)
}

// UpdateUser — PATCH /api/users/:id
func (h *H) UpdateUser(c echo.Context) error {
	ctx := c.Request().Context()
	id := c.Param("id")

	var req struct {
		FirstName *string `json:"firstName"`
		LastName  *string `json:"lastName"`
		Phone     *string `json:"phone"`
		Role      *string `json:"role"`
		IsActive  *bool   `json:"isActive"`
	}
	if err := c.Bind(&req); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}

	target, err := h.getUserByID(ctx, id)
	if err != nil {
		return userLookupErr(c, err, "пользователь не найден")
	}

	if req.Role != nil && *req.Role != target.Role {
		if httpx.Role(c) != httpx.RoleSuperAdmin {
			return httpx.Err(c, http.StatusForbidden, "менять роль может только super_admin")
		}
		switch *req.Role {
		case httpx.RoleAdmin, httpx.RoleMentor, httpx.RoleApplicant:
			// допустимые роли
		case httpx.RoleSuperAdmin:
			return httpx.Err(c, http.StatusForbidden, "назначать роль super_admin запрещено")
		default:
			return httpx.Err(c, http.StatusBadRequest, "недопустимая роль")
		}
	}
	if req.IsActive != nil && !*req.IsActive && target.Role == httpx.RoleSuperAdmin {
		return httpx.Err(c, http.StatusForbidden, "нельзя деактивировать super_admin")
	}
	if req.FirstName != nil && strings.TrimSpace(*req.FirstName) == "" {
		return httpx.Err(c, http.StatusBadRequest, "имя не может быть пустым")
	}

	set := make([]string, 0, 6)
	args := make([]any, 0, 6)
	add := func(col string, v any) {
		args = append(args, v)
		set = append(set, fmt.Sprintf("%s=$%d", col, len(args)))
	}
	if req.FirstName != nil {
		add("first_name", strings.TrimSpace(*req.FirstName))
	}
	if req.LastName != nil {
		add("last_name", strings.TrimSpace(*req.LastName))
	}
	if req.Phone != nil {
		add("phone", strings.TrimSpace(*req.Phone))
	}
	if req.Role != nil {
		add("role", *req.Role)
	}
	if req.IsActive != nil {
		add("is_active", *req.IsActive)
	}
	if len(set) == 0 {
		return c.JSON(http.StatusOK, target)
	}
	set = append(set, "updated_at=now()")
	args = append(args, id)

	u, err := scanUser(h.App.Pool.QueryRow(ctx,
		fmt.Sprintf(`UPDATE users SET %s WHERE id=$%d RETURNING `+UserCols,
			strings.Join(set, ", "), len(args)),
		args...))
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось обновить пользователя")
	}

	// Пользователь перестал быть действующим ментором (сменил роль или деактивирован) —
	// убираем висячие связи, иначе фолбэки назначат «ментором» не-ментора.
	wasActingMentor := target.Role == httpx.RoleMentor && target.IsActive
	if wasActingMentor && (u.Role != httpx.RoleMentor || !u.IsActive) {
		if _, err := h.App.Pool.Exec(ctx,
			`DELETE FROM mentor_assignments WHERE mentor_id=$1`, id); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось снять назначения ментора")
		}
		if _, err := h.App.Pool.Exec(ctx,
			`UPDATE roadmaps SET mentor_id=NULL WHERE mentor_id=$1`, id); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось обновить roadmap студентов")
		}
	}
	// Роль сменилась со студента на другую — назначение ментора больше не имеет смысла.
	if target.Role == httpx.RoleApplicant && u.Role != httpx.RoleApplicant {
		if _, err := h.App.Pool.Exec(ctx,
			`DELETE FROM mentor_assignments WHERE applicant_id=$1`, id); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось снять назначение ментора")
		}
	}

	return c.JSON(http.StatusOK, u)
}

// AssignMentor — POST /api/users/:id/assign-mentor (id = студент)
func (h *H) AssignMentor(c echo.Context) error {
	ctx := c.Request().Context()
	applicantID := c.Param("id")

	var req struct {
		MentorID string `json:"mentorId"`
	}
	if err := c.Bind(&req); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	req.MentorID = strings.TrimSpace(req.MentorID)
	if req.MentorID == "" {
		return httpx.Err(c, http.StatusBadRequest, "укажите mentorId")
	}

	var (
		role, applicantName, mentorName string
		isActive                        bool
	)
	err := h.App.Pool.QueryRow(ctx,
		`SELECT role, is_active, TRIM(first_name||' '||last_name) FROM users WHERE id=$1`,
		applicantID).Scan(&role, &isActive, &applicantName)
	if err != nil {
		return userLookupErr(c, err, "студент не найден")
	}
	if role != httpx.RoleApplicant {
		return httpx.Err(c, http.StatusBadRequest, "пользователь не является студентом")
	}
	if !isActive {
		return httpx.Err(c, http.StatusBadRequest, "студент деактивирован")
	}

	err = h.App.Pool.QueryRow(ctx,
		`SELECT role, is_active, TRIM(first_name||' '||last_name) FROM users WHERE id=$1`,
		req.MentorID).Scan(&role, &isActive, &mentorName)
	if err != nil {
		return userLookupErr(c, err, "ментор не найден")
	}
	if role != httpx.RoleMentor {
		return httpx.Err(c, http.StatusBadRequest, "пользователь не является ментором")
	}
	if !isActive {
		return httpx.Err(c, http.StatusBadRequest, "ментор деактивирован")
	}

	// Переназначение атомарно: старые связи убираем, новую добавляем,
	// активные roadmap студента переводим на нового ментора.
	tx, err := h.App.Pool.Begin(ctx)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка базы данных")
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`DELETE FROM mentor_assignments WHERE applicant_id=$1`, applicantID); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось назначить ментора")
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO mentor_assignments (mentor_id, applicant_id, assigned_by) VALUES ($1,$2,$3)`,
		req.MentorID, applicantID, httpx.UserID(c)); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось назначить ментора")
	}
	if _, err := tx.Exec(ctx,
		`UPDATE roadmaps SET mentor_id=$1 WHERE applicant_id=$2 AND status='active'`,
		req.MentorID, applicantID); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось обновить roadmap студента")
	}
	if err := tx.Commit(ctx); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось назначить ментора")
	}

	h.Notify(ctx, []string{req.MentorID}, "mentor_assigned",
		"Вам назначен студент", "Ваш новый студент — "+applicantName, "")
	h.Notify(ctx, []string{applicantID}, "mentor_assigned",
		"Вам назначен ментор", "Ваш ментор — "+mentorName, "")

	return c.NoContent(http.StatusNoContent)
}

// MentorStudents — GET /api/mentor/students (только mentor)
func (h *H) MentorStudents(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)

	rows, err := h.App.Pool.Query(ctx,
		`SELECT `+UserCols+` FROM users
		 WHERE id IN (SELECT applicant_id FROM mentor_assignments WHERE mentor_id=$1)
		 ORDER BY created_at`, uid)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить список студентов")
	}
	defer rows.Close()

	students := make([]UserDTO, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать данные студента")
		}
		students = append(students, u)
	}
	if rows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить список студентов")
	}
	rows.Close() // освобождаем соединение перед под-запросами

	res := make([]studentSummaryDTO, 0, len(students))
	for _, st := range students {
		item := studentSummaryDTO{Student: st}

		// Активный roadmap студента со страной и прогрессом.
		var (
			r           studentRoadmapDTO
			total, done int
		)
		err := h.App.Pool.QueryRow(ctx, `
			SELECT r.id, r.applicant_id, TRIM(a.first_name||' '||a.last_name),
			       r.mentor_id, COALESCE(TRIM(m.first_name||' '||m.last_name), ''),
			       r.name, r.degree, r.year, r.status,
			       c.id::text, c.code, c.name, c.flag_emoji, c.flag_url,
			       r.created_at,
			       (SELECT COUNT(*) FROM tasks t WHERE t.roadmap_id=r.id),
			       (SELECT COUNT(*) FROM tasks t WHERE t.roadmap_id=r.id AND t.status='done')
			FROM roadmaps r
			JOIN users a ON a.id=r.applicant_id
			LEFT JOIN users m ON m.id=r.mentor_id
			JOIN countries c ON c.id=r.country_id
			WHERE r.applicant_id=$1 AND r.status='active'
			ORDER BY r.created_at DESC
			LIMIT 1`, st.ID).Scan(
			&r.ID, &r.ApplicantID, &r.ApplicantName,
			&r.MentorID, &r.MentorName,
			&r.Name, &r.Degree, &r.Year, &r.Status,
			&r.Country.ID, &r.Country.Code, &r.Country.Name, &r.Country.FlagEmoji, &r.Country.FlagURL,
			&r.CreatedAt, &total, &done)
		switch {
		case err == nil:
			percent := 0
			if total > 0 {
				percent = int(math.Round(float64(done) * 100 / float64(total)))
			}
			r.Progress = studentProgressDTO{Total: total, Done: done, Percent: percent}
			item.Roadmap = &r
		case errors.Is(err, pgx.ErrNoRows):
			// активного roadmap нет
		default:
			return httpx.Err(c, http.StatusInternalServerError, "не удалось получить roadmap студента")
		}

		// Открытые задачи студента в его roadmap.
		if item.Roadmap != nil {
			if err := h.App.Pool.QueryRow(ctx,
				`SELECT COUNT(*) FROM tasks
				 WHERE roadmap_id=$1 AND status<>'done' AND audience='applicant'`,
				item.Roadmap.ID).Scan(&item.OpenTasks); err != nil {
				return httpx.Err(c, http.StatusInternalServerError, "не удалось посчитать задачи студента")
			}
		}

		// Ближайшая запланированная встреча в будущем.
		var m studentMeetingDTO
		err = h.App.Pool.QueryRow(ctx, `
			SELECT mt.id, mt.applicant_id, TRIM(a.first_name||' '||a.last_name),
			       mt.mentor_id, TRIM(mm.first_name||' '||mm.last_name),
			       mt.title, mt.description, mt.starts_at, mt.ends_at,
			       mt.meeting_link, mt.recording_url, mt.transcript_url, mt.status
			FROM meetings mt
			JOIN users a ON a.id=mt.applicant_id
			JOIN users mm ON mm.id=mt.mentor_id
			WHERE mt.applicant_id=$1 AND mt.status='scheduled' AND mt.starts_at > now()
			ORDER BY mt.starts_at
			LIMIT 1`, st.ID).Scan(
			&m.ID, &m.ApplicantID, &m.ApplicantName, &m.MentorID, &m.MentorName,
			&m.Title, &m.Description, &m.StartsAt, &m.EndsAt,
			&m.MeetingLink, &m.RecordingURL, &m.TranscriptURL, &m.Status)
		switch {
		case err == nil:
			item.NextMeeting = &m
		case errors.Is(err, pgx.ErrNoRows):
			// встреч нет
		default:
			return httpx.Err(c, http.StatusInternalServerError, "не удалось получить встречи студента")
		}

		res = append(res, item)
	}
	return c.JSON(http.StatusOK, res)
}

// ListContacts — GET /api/contacts
func (h *H) ListContacts(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)
	role := httpx.Role(c)

	base := `SELECT id, TRIM(first_name||' '||last_name), role, avatar_color
	         FROM users WHERE is_active AND id<>$1`
	var sql string
	switch role {
	case httpx.RoleApplicant:
		// свои менторы + весь staff
		sql = base + ` AND (role IN ('admin','super_admin')
			OR id IN (SELECT mentor_id FROM mentor_assignments WHERE applicant_id=$1))`
	case httpx.RoleMentor:
		// свои студенты + staff + другие менторы
		sql = base + ` AND (role IN ('admin','super_admin','mentor')
			OR id IN (SELECT applicant_id FROM mentor_assignments WHERE mentor_id=$1))`
	default:
		// admin / super_admin — все активные, кроме себя
		sql = base
	}
	sql += ` ORDER BY first_name, last_name`

	rows, err := h.App.Pool.Query(ctx, sql, uid)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить контакты")
	}
	defer rows.Close()

	contacts := make([]contactDTO, 0)
	for rows.Next() {
		var ct contactDTO
		if err := rows.Scan(&ct.ID, &ct.Name, &ct.Role, &ct.AvatarColor); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать контакт")
		}
		contacts = append(contacts, ct)
	}
	if rows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить контакты")
	}
	return c.JSON(http.StatusOK, contacts)
}
