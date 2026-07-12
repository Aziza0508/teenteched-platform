// roadmaps.go — roadmap'ы: список по роли, деталка (этапы + задачи + подзадачи),
// смена статуса этапа.
package handlers

import (
	"context"
	"errors"
	"math"
	"net/http"
	"time"

	"teenteched/backend/internal/httpx"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

// Progress — прогресс roadmap'а по задачам (все audience).
type Progress struct {
	Total   int `json:"total"`
	Done    int `json:"done"`
	Percent int `json:"percent"`
}

// Roadmap — карточка roadmap'а (контракт types.ts).
type Roadmap struct {
	ID            string    `json:"id"`
	ApplicantID   string    `json:"applicantId"`
	ApplicantName string    `json:"applicantName"`
	MentorID      *string   `json:"mentorId"`
	MentorName    string    `json:"mentorName"`
	Name          string    `json:"name"`
	Degree        string    `json:"degree"`
	Year          int       `json:"year"`
	Status        string    `json:"status"`
	Country       Country   `json:"country"`
	Progress      Progress  `json:"progress"`
	CreatedAt     time.Time `json:"createdAt"`
}

// Subtask — пункт чек-листа задачи.
type Subtask struct {
	ID       string `json:"id"`
	TaskID   string `json:"taskId"`
	Title    string `json:"title"`
	IsDone   bool   `json:"isDone"`
	Position int    `json:"position"`
}

// Task — задача roadmap'а (контракт types.ts).
type Task struct {
	ID           string    `json:"id"`
	StageID      string    `json:"stageId"`
	RoadmapID    string    `json:"roadmapId"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	AssigneeID   *string   `json:"assigneeId"`
	AssigneeName string    `json:"assigneeName"`
	Priority     string    `json:"priority"`
	Audience     string    `json:"audience"`
	Status       string    `json:"status"`
	DueDate      *string   `json:"dueDate"` // YYYY-MM-DD
	Position     int       `json:"position"`
	Subtasks     []Subtask `json:"subtasks"`
	StageName    string    `json:"stageName"`
	CreatedAt    time.Time `json:"createdAt"`
}

// Stage — этап roadmap'а с задачами.
type Stage struct {
	ID          string `json:"id"`
	RoadmapID   string `json:"roadmapId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Position    int    `json:"position"`
	Status      string `json:"status"`
	Tasks       []Task `json:"tasks"`
}

// RoadmapDetail — ответ GET /roadmaps/:id.
type RoadmapDetail struct {
	Roadmap Roadmap `json:"roadmap"`
	Stages  []Stage `json:"stages"`
}

// Колонки и FROM для выборки Roadmap DTO одной строкой.
const roadmapCols = `
	r.id, r.applicant_id, trim(a.first_name || ' ' || a.last_name),
	r.mentor_id, COALESCE(trim(m.first_name || ' ' || m.last_name), ''),
	r.name, r.degree, r.year, r.status,
	c.id::text, c.code, c.name, c.flag_emoji, c.flag_url,
	(SELECT count(*) FROM tasks t WHERE t.roadmap_id = r.id),
	(SELECT count(*) FROM tasks t WHERE t.roadmap_id = r.id AND t.status = 'done'),
	r.created_at`

const roadmapFromClause = `
	FROM roadmaps r
	JOIN users a ON a.id = r.applicant_id
	LEFT JOIN users m ON m.id = r.mentor_id
	JOIN countries c ON c.id = r.country_id`

func roadmapProgress(total, done int) Progress {
	p := Progress{Total: total, Done: done}
	if total > 0 {
		p.Percent = int(math.Round(float64(done) * 100 / float64(total)))
	}
	return p
}

func scanRoadmapDTO(row pgx.Row) (Roadmap, error) {
	var r Roadmap
	var total, done int
	err := row.Scan(&r.ID, &r.ApplicantID, &r.ApplicantName, &r.MentorID, &r.MentorName,
		&r.Name, &r.Degree, &r.Year, &r.Status,
		&r.Country.ID, &r.Country.Code, &r.Country.Name, &r.Country.FlagEmoji, &r.Country.FlagURL,
		&total, &done, &r.CreatedAt)
	r.Progress = roadmapProgress(total, done)
	return r, err
}

// fetchRoadmapDTO — один roadmap по id (сравнение через ::text,
// чтобы мусорный id давал ErrNoRows, а не ошибку парсинга uuid).
func (h *H) fetchRoadmapDTO(ctx context.Context, id string) (Roadmap, error) {
	return scanRoadmapDTO(h.App.Pool.QueryRow(ctx,
		`SELECT `+roadmapCols+roadmapFromClause+` WHERE r.id::text = $1`, id))
}

// ListRoadmaps — GET /roadmaps. Скоупинг: applicant — свои; mentor — студенты
// из mentor_assignments или где он mentor_id; staff — все.
func (h *H) ListRoadmaps(c echo.Context) error {
	ctx := c.Request().Context()
	uid, role := httpx.UserID(c), httpx.Role(c)

	base := `SELECT ` + roadmapCols + roadmapFromClause
	order := ` ORDER BY (r.status = 'active') DESC, r.created_at`

	var (
		rows pgx.Rows
		err  error
	)
	switch {
	case role == httpx.RoleApplicant:
		rows, err = h.App.Pool.Query(ctx, base+` WHERE r.applicant_id = $1`+order, uid)
	case role == httpx.RoleMentor:
		rows, err = h.App.Pool.Query(ctx, base+` WHERE (r.mentor_id = $1 OR EXISTS (
			SELECT 1 FROM mentor_assignments ma
			WHERE ma.mentor_id = $1 AND ma.applicant_id = r.applicant_id))`+order, uid)
	case httpx.IsStaff(role):
		rows, err = h.App.Pool.Query(ctx, base+order)
	default:
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка базы данных")
	}
	defer rows.Close()

	out := make([]Roadmap, 0)
	for rows.Next() {
		r, err := scanRoadmapDTO(rows)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "ошибка чтения roadmap'ов")
		}
		out = append(out, r)
	}
	if rows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка чтения roadmap'ов")
	}
	return c.JSON(http.StatusOK, out)
}

// GetRoadmap — GET /roadmaps/:id: roadmap + этапы + задачи + подзадачи.
func (h *H) GetRoadmap(c echo.Context) error {
	ctx := c.Request().Context()

	rm, err := h.fetchRoadmapDTO(ctx, c.Param("id"))
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "roadmap не найден")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка базы данных")
	}

	ok, err := h.canAccessApplicant(ctx, httpx.UserID(c), httpx.Role(c), rm.ApplicantID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка базы данных")
	}
	if !ok {
		return httpx.Err(c, http.StatusForbidden, "нет доступа к этому roadmap")
	}

	// Этапы.
	stages := make([]Stage, 0)
	stageIdx := map[string]int{} // id этапа → индекс в stages
	srows, err := h.App.Pool.Query(ctx,
		`SELECT id, roadmap_id, name, description, position, status
		 FROM stages WHERE roadmap_id = $1 ORDER BY position`, rm.ID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка базы данных")
	}
	defer srows.Close()
	for srows.Next() {
		var s Stage
		s.Tasks = make([]Task, 0)
		if err := srows.Scan(&s.ID, &s.RoadmapID, &s.Name, &s.Description, &s.Position, &s.Status); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "ошибка чтения этапов")
		}
		stageIdx[s.ID] = len(stages)
		stages = append(stages, s)
	}
	if srows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка чтения этапов")
	}

	// Студенту внутренние (координаторские) задачи не показываем;
	// прогресс roadmap'а при этом считается по всем задачам.
	audienceFilter := ``
	if httpx.Role(c) == httpx.RoleApplicant {
		audienceFilter = ` AND t.audience = 'applicant'`
	}

	// Задачи всего roadmap'а одним запросом.
	tasks := make([]Task, 0)
	taskIdx := map[string]int{} // id задачи → индекс в tasks
	trows, err := h.App.Pool.Query(ctx,
		`SELECT t.id, t.stage_id, t.roadmap_id, t.title, t.description,
		        t.assignee_id, COALESCE(trim(u.first_name || ' ' || u.last_name), ''),
		        t.priority, t.audience, t.status,
		        to_char(t.due_date,'YYYY-MM-DD'), t.position, s.name, t.created_at
		 FROM tasks t
		 JOIN stages s ON s.id = t.stage_id
		 LEFT JOIN users u ON u.id = t.assignee_id
		 WHERE t.roadmap_id = $1`+audienceFilter+`
		 ORDER BY t.position, t.created_at`, rm.ID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка базы данных")
	}
	defer trows.Close()
	for trows.Next() {
		var t Task
		t.Subtasks = make([]Subtask, 0)
		if err := trows.Scan(&t.ID, &t.StageID, &t.RoadmapID, &t.Title, &t.Description,
			&t.AssigneeID, &t.AssigneeName, &t.Priority, &t.Audience, &t.Status,
			&t.DueDate, &t.Position, &t.StageName, &t.CreatedAt); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "ошибка чтения задач")
		}
		taskIdx[t.ID] = len(tasks)
		tasks = append(tasks, t)
	}
	if trows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка чтения задач")
	}

	// Подзадачи.
	sbrows, err := h.App.Pool.Query(ctx,
		`SELECT st.id, st.task_id, st.title, st.is_done, st.position
		 FROM subtasks st
		 JOIN tasks t ON t.id = st.task_id
		 WHERE t.roadmap_id = $1`+audienceFilter+`
		 ORDER BY st.position`, rm.ID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка базы данных")
	}
	defer sbrows.Close()
	for sbrows.Next() {
		var sub Subtask
		if err := sbrows.Scan(&sub.ID, &sub.TaskID, &sub.Title, &sub.IsDone, &sub.Position); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "ошибка чтения подзадач")
		}
		if i, ok := taskIdx[sub.TaskID]; ok {
			tasks[i].Subtasks = append(tasks[i].Subtasks, sub)
		}
	}
	if sbrows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка чтения подзадач")
	}

	// Раскладываем задачи по этапам (порядок уже по position).
	for _, t := range tasks {
		if i, ok := stageIdx[t.StageID]; ok {
			stages[i].Tasks = append(stages[i].Tasks, t)
		}
	}

	return c.JSON(http.StatusOK, RoadmapDetail{Roadmap: rm, Stages: stages})
}

// UpdateStage — PATCH /stages/:id {status}. Право: staff или ментор,
// назначенный студенту-владельцу roadmap'а.
func (h *H) UpdateStage(c echo.Context) error {
	ctx := c.Request().Context()
	id := c.Param("id")
	uid, role := httpx.UserID(c), httpx.Role(c)

	var body struct {
		Status string `json:"status"`
	}
	if err := c.Bind(&body); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	switch body.Status {
	case "planned", "in_progress", "done":
	default:
		return httpx.Err(c, http.StatusBadRequest, "некорректный статус этапа")
	}

	// Студент менять статус этапа не может.
	if role == httpx.RoleApplicant {
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав")
	}

	var applicantID string
	err := h.App.Pool.QueryRow(ctx,
		`SELECT r.applicant_id
		 FROM stages s JOIN roadmaps r ON r.id = s.roadmap_id
		 WHERE s.id::text = $1`, id).Scan(&applicantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "этап не найден")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка базы данных")
	}

	ok, err := h.canAccessApplicant(ctx, uid, role, applicantID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка базы данных")
	}
	if !ok {
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав")
	}

	var s Stage
	s.Tasks = make([]Task, 0) // фронт перезагружает roadmap, задачи не нужны
	err = h.App.Pool.QueryRow(ctx,
		`UPDATE stages SET status = $2 WHERE id::text = $1
		 RETURNING id, roadmap_id, name, description, position, status`, id, body.Status).
		Scan(&s.ID, &s.RoadmapID, &s.Name, &s.Description, &s.Position, &s.Status)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка обновления этапа")
	}

	return c.JSON(http.StatusOK, s)
}
