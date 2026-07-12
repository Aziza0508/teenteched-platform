// Дашборд: сводные показатели по роли + ближайшие задачи и встречи.
// Все типы и хелперы здесь намеренно с префиксом dash*, чтобы не
// конфликтовать с соседними модулями пакета.
package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"teenteched/backend/internal/httpx"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

// dashStat — StatItem из frontend/src/api/types.ts.
type dashStat struct {
	Key   string `json:"key"`
	Icon  string `json:"icon"` // task | cal | users | bell | map | file | chat
	Label string `json:"label"`
	Value string `json:"value"`
	Sub   string `json:"sub"`
	Warn  bool   `json:"warn,omitempty"`
}

// dashSubtask — Subtask из types.ts.
type dashSubtask struct {
	ID       string `json:"id"`
	TaskID   string `json:"taskId"`
	Title    string `json:"title"`
	IsDone   bool   `json:"isDone"`
	Position int    `json:"position"`
}

// dashTask — Task из types.ts.
type dashTask struct {
	ID           string        `json:"id"`
	StageID      string        `json:"stageId"`
	RoadmapID    string        `json:"roadmapId"`
	Title        string        `json:"title"`
	Description  string        `json:"description"`
	AssigneeID   *string       `json:"assigneeId"`
	AssigneeName string        `json:"assigneeName"`
	Priority     string        `json:"priority"`
	Audience     string        `json:"audience"`
	Status       string        `json:"status"`
	DueDate      *string       `json:"dueDate"` // YYYY-MM-DD
	Position     int           `json:"position"`
	Subtasks     []dashSubtask `json:"subtasks"`
	StageName    string        `json:"stageName"`
	CreatedAt    time.Time     `json:"createdAt"`
}

// dashMeeting — Meeting из types.ts.
type dashMeeting struct {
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

// dashData — DashboardData из types.ts.
type dashData struct {
	Stats            []dashStat    `json:"stats"`
	UpcomingTasks    []dashTask    `json:"upcomingTasks"`
	UpcomingMeetings []dashMeeting `json:"upcomingMeetings"`
}

const dashTaskCols = `t.id, t.stage_id, t.roadmap_id, t.title, t.description,
	t.assignee_id, COALESCE(trim(u.first_name || ' ' || u.last_name), ''),
	t.priority, t.audience, t.status, to_char(t.due_date,'YYYY-MM-DD'),
	t.position, s.name, t.created_at`

const dashTaskFrom = ` FROM tasks t
	JOIN stages s ON s.id = t.stage_id
	LEFT JOIN users u ON u.id = t.assignee_id`

// dashTasks возвращает до limit задач по условию where, ближайшие по due_date.
func (h *H) dashTasks(ctx context.Context, where string, args []any, limit int) ([]dashTask, error) {
	q := `SELECT ` + dashTaskCols + dashTaskFrom + ` WHERE ` + where +
		fmt.Sprintf(` ORDER BY t.due_date ASC NULLS LAST, t.created_at ASC LIMIT %d`, limit)
	rows, err := h.App.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]dashTask, 0, limit)
	for rows.Next() {
		var t dashTask
		if err := rows.Scan(&t.ID, &t.StageID, &t.RoadmapID, &t.Title, &t.Description,
			&t.AssigneeID, &t.AssigneeName, &t.Priority, &t.Audience, &t.Status,
			&t.DueDate, &t.Position, &t.StageName, &t.CreatedAt); err != nil {
			return nil, err
		}
		t.Subtasks = make([]dashSubtask, 0)
		list = append(list, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	if len(list) == 0 {
		return list, nil
	}

	// подзадачи всех выбранных задач одним запросом
	ids := make([]string, len(list))
	byID := make(map[string]int, len(list))
	for i, t := range list {
		ids[i] = t.ID
		byID[t.ID] = i
	}
	srows, err := h.App.Pool.Query(ctx,
		`SELECT id, task_id, title, is_done, position FROM subtasks
		 WHERE task_id = ANY($1) ORDER BY position, id`, ids)
	if err != nil {
		return nil, err
	}
	defer srows.Close()
	for srows.Next() {
		var st dashSubtask
		if err := srows.Scan(&st.ID, &st.TaskID, &st.Title, &st.IsDone, &st.Position); err != nil {
			return nil, err
		}
		if i, ok := byID[st.TaskID]; ok {
			list[i].Subtasks = append(list[i].Subtasks, st)
		}
	}
	return list, srows.Err()
}

const dashMeetingCols = `m.id, m.applicant_id, trim(a.first_name || ' ' || a.last_name),
	m.mentor_id, trim(mu.first_name || ' ' || mu.last_name),
	m.title, m.description, m.starts_at, m.ends_at,
	m.meeting_link, m.recording_url, m.transcript_url, m.status`

const dashMeetingFrom = ` FROM meetings m
	JOIN users a ON a.id = m.applicant_id
	JOIN users mu ON mu.id = m.mentor_id`

// dashMeetings возвращает до limit встреч по условию where, ближайшие по starts_at.
func (h *H) dashMeetings(ctx context.Context, where string, args []any, limit int) ([]dashMeeting, error) {
	q := `SELECT ` + dashMeetingCols + dashMeetingFrom + ` WHERE ` + where +
		fmt.Sprintf(` ORDER BY m.starts_at ASC LIMIT %d`, limit)
	rows, err := h.App.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]dashMeeting, 0, limit)
	for rows.Next() {
		var m dashMeeting
		if err := rows.Scan(&m.ID, &m.ApplicantID, &m.ApplicantName, &m.MentorID, &m.MentorName,
			&m.Title, &m.Description, &m.StartsAt, &m.EndsAt,
			&m.MeetingLink, &m.RecordingURL, &m.TranscriptURL, &m.Status); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (h *H) dashCount(ctx context.Context, q string, args ...any) (int, error) {
	var n int
	err := h.App.Pool.QueryRow(ctx, q, args...).Scan(&n)
	return n, err
}

// Dashboard — GET /api/dashboard. Форма ответа одна, наполнение зависит от роли.
func (h *H) Dashboard(c echo.Context) error {
	switch role := httpx.Role(c); role {
	case httpx.RoleApplicant:
		return h.dashApplicant(c)
	case httpx.RoleMentor:
		return h.dashMentor(c)
	case httpx.RoleAdmin, httpx.RoleSuperAdmin:
		return h.dashStaff(c)
	default:
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав")
	}
}

// dashApplicant — дашборд абитуриента.
func (h *H) dashApplicant(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)

	var derr error
	count := func(q string, args ...any) int {
		if derr != nil {
			return 0
		}
		n, err := h.dashCount(ctx, q, args...)
		if err != nil {
			derr = err
		}
		return n
	}

	active := count(`SELECT COUNT(*) FROM tasks
		WHERE assignee_id=$1 AND audience='applicant' AND status<>'done'`, uid)
	newWeek := count(`SELECT COUNT(*) FROM tasks
		WHERE assignee_id=$1 AND audience='applicant' AND status<>'done'
		  AND created_at >= now() - interval '7 days'`, uid)
	deadlines := count(`SELECT COUNT(*) FROM tasks
		WHERE assignee_id=$1 AND audience='applicant' AND status<>'done'
		  AND due_date IS NOT NULL AND due_date BETWEEN CURRENT_DATE AND CURRENT_DATE + 7`, uid)
	upcoming := count(`SELECT COUNT(*) FROM meetings
		WHERE applicant_id=$1 AND status='scheduled' AND starts_at >= now()`, uid)
	if derr != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить дашборд")
	}

	// прогресс активного roadmap
	progressVal, progressSub := "—", "нет активного роадмапа"
	var rmID, rmName string
	err := h.App.Pool.QueryRow(ctx,
		`SELECT id, name FROM roadmaps WHERE applicant_id=$1 AND status='active'
		 ORDER BY created_at DESC LIMIT 1`, uid).Scan(&rmID, &rmName)
	switch {
	case err == nil:
		var total, done int
		if err := h.App.Pool.QueryRow(ctx,
			`SELECT COUNT(*), COUNT(*) FILTER (WHERE status='done') FROM tasks WHERE roadmap_id=$1`,
			rmID).Scan(&total, &done); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить дашборд")
		}
		pct := 0
		if total > 0 {
			pct = done * 100 / total
		}
		progressVal, progressSub = fmt.Sprintf("%d%%", pct), rmName
	case errors.Is(err, pgx.ErrNoRows):
		// активного роадмапа нет — оставляем заглушку
	default:
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить дашборд")
	}

	stats := []dashStat{
		{Key: "activeTasks", Icon: "task", Label: "Активные задачи",
			Value: fmt.Sprintf("%d", active), Sub: fmt.Sprintf("+%d на этой неделе", newWeek)},
		{Key: "deadlines", Icon: "bell", Label: "Дедлайны",
			Value: fmt.Sprintf("%d", deadlines), Sub: "ближайшие 7 дней", Warn: deadlines > 0},
		{Key: "meetings", Icon: "cal", Label: "Встречи",
			Value: fmt.Sprintf("%d", upcoming), Sub: "предстоящие"},
		{Key: "progress", Icon: "map", Label: "Прогресс роадмапа",
			Value: progressVal, Sub: progressSub},
	}

	tasks, err := h.dashTasks(ctx,
		`t.roadmap_id IN (SELECT id FROM roadmaps WHERE applicant_id=$1)
		 AND t.audience='applicant' AND t.status<>'done'`, []any{uid}, 5)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить задачи")
	}
	meetings, err := h.dashMeetings(ctx,
		`m.applicant_id=$1 AND m.status='scheduled' AND m.starts_at >= now()`, []any{uid}, 3)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить встречи")
	}
	return c.JSON(http.StatusOK, dashData{Stats: stats, UpcomingTasks: tasks, UpcomingMeetings: meetings})
}

// dashStudentRoadmaps — подзапрос: роадмапы студентов, назначенных ментору ($1).
const dashStudentRoadmaps = `SELECT r.id FROM roadmaps r
	JOIN mentor_assignments ma ON ma.applicant_id = r.applicant_id
	WHERE ma.mentor_id = $1`

// dashMentor — дашборд ментора.
func (h *H) dashMentor(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)

	var derr error
	count := func(q string, args ...any) int {
		if derr != nil {
			return 0
		}
		n, err := h.dashCount(ctx, q, args...)
		if err != nil {
			derr = err
		}
		return n
	}

	students := count(`SELECT COUNT(*) FROM mentor_assignments WHERE mentor_id=$1`, uid)
	today := count(`SELECT COUNT(*) FROM meetings
		WHERE mentor_id=$1 AND status='scheduled' AND starts_at::date = CURRENT_DATE`, uid)
	inProgress := count(`SELECT COUNT(*) FROM tasks t
		WHERE t.roadmap_id IN (`+dashStudentRoadmaps+`) AND t.status='in_progress'`, uid)
	overdue := count(`SELECT COUNT(*) FROM tasks t
		WHERE t.roadmap_id IN (`+dashStudentRoadmaps+`) AND t.status<>'done'
		  AND t.due_date IS NOT NULL AND t.due_date < CURRENT_DATE`, uid)
	if derr != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить дашборд")
	}

	stats := []dashStat{
		{Key: "students", Icon: "users", Label: "Мои студенты",
			Value: fmt.Sprintf("%d", students), Sub: "назначены вам"},
		{Key: "meetingsToday", Icon: "cal", Label: "Встречи сегодня",
			Value: fmt.Sprintf("%d", today), Sub: "запланированные"},
		{Key: "inProgress", Icon: "task", Label: "Задачи в работе",
			Value: fmt.Sprintf("%d", inProgress), Sub: "у ваших студентов"},
		{Key: "overdue", Icon: "bell", Label: "Просроченные задачи",
			Value: fmt.Sprintf("%d", overdue), Sub: "требуют внимания", Warn: overdue > 0},
	}

	tasks, err := h.dashTasks(ctx,
		`t.roadmap_id IN (`+dashStudentRoadmaps+`) AND t.status<>'done'`, []any{uid}, 5)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить задачи")
	}
	meetings, err := h.dashMeetings(ctx,
		`m.mentor_id=$1 AND m.status='scheduled' AND m.starts_at >= now()`, []any{uid}, 3)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить встречи")
	}
	return c.JSON(http.StatusOK, dashData{Stats: stats, UpcomingTasks: tasks, UpcomingMeetings: meetings})
}

// dashStaff — дашборд администратора и суперадмина.
func (h *H) dashStaff(c echo.Context) error {
	ctx := c.Request().Context()

	var derr error
	count := func(q string, args ...any) int {
		if derr != nil {
			return 0
		}
		n, err := h.dashCount(ctx, q, args...)
		if err != nil {
			derr = err
		}
		return n
	}

	applicants := count(`SELECT COUNT(*) FROM users WHERE role='applicant' AND is_active`)
	mentors := count(`SELECT COUNT(*) FROM users WHERE role='mentor'`)
	roadmaps := count(`SELECT COUNT(*) FROM roadmaps WHERE status='active'`)
	templates := count(`SELECT COUNT(*) FROM roadmap_templates`)
	if derr != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить дашборд")
	}

	stats := []dashStat{
		{Key: "applicants", Icon: "users", Label: "Абитуриенты",
			Value: fmt.Sprintf("%d", applicants), Sub: "активные"},
		{Key: "mentors", Icon: "users", Label: "Менторы",
			Value: fmt.Sprintf("%d", mentors), Sub: "в команде"},
		{Key: "activeRoadmaps", Icon: "map", Label: "Активные роадмапы",
			Value: fmt.Sprintf("%d", roadmaps), Sub: "в работе"},
		{Key: "templates", Icon: "file", Label: "Шаблоны",
			Value: fmt.Sprintf("%d", templates), Sub: "роадмапов"},
	}

	tasks, err := h.dashTasks(ctx,
		`t.audience='coordinator' AND t.status<>'done'`, nil, 5)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить задачи")
	}
	meetings, err := h.dashMeetings(ctx,
		`m.status='scheduled' AND m.starts_at >= now()`, nil, 3)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить встречи")
	}
	return c.JSON(http.StatusOK, dashData{Stats: stats, UpcomingTasks: tasks, UpcomingMeetings: meetings})
}
