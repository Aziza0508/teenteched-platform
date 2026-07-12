// Задачи и подзадачи roadmap'ов: список, создание, изменение, удаление.
package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"teenteched/backend/internal/httpx"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v4"
)

// SubtaskDTO — подзадача (контракт types.ts: Subtask).
type SubtaskDTO struct {
	ID       string `json:"id"`
	TaskID   string `json:"taskId"`
	Title    string `json:"title"`
	IsDone   bool   `json:"isDone"`
	Position int    `json:"position"`
}

// TaskDTO — задача (контракт types.ts: Task).
type TaskDTO struct {
	ID           string       `json:"id"`
	StageID      string       `json:"stageId"`
	RoadmapID    string       `json:"roadmapId"`
	Title        string       `json:"title"`
	Description  string       `json:"description"`
	AssigneeID   *string      `json:"assigneeId"`
	AssigneeName string       `json:"assigneeName"`
	Priority     string       `json:"priority"`
	Audience     string       `json:"audience"`
	Status       string       `json:"status"`
	DueDate      *string      `json:"dueDate"` // YYYY-MM-DD
	Position     int          `json:"position"`
	Subtasks     []SubtaskDTO `json:"subtasks"`
	StageName    string       `json:"stageName"`
	CreatedAt    time.Time    `json:"createdAt"`
}

var (
	taskPriorityEnum = map[string]bool{"required": true, "recommended": true, "optional": true}
	taskAudienceEnum = map[string]bool{"applicant": true, "coordinator": true}
	taskStatusEnum   = map[string]bool{"planned": true, "in_progress": true, "done": true}
)

// Колонки и JOIN'ы для scanTask (алиасы: t=tasks, s=stages, r=roadmaps, u=assignee).
const taskCols = `t.id, t.stage_id, t.roadmap_id, t.title, t.description, t.assignee_id,
	COALESCE(trim(u.first_name||' '||u.last_name),''),
	t.priority, t.audience, t.status, to_char(t.due_date,'YYYY-MM-DD'),
	t.position, s.name, t.created_at`

const taskFrom = ` FROM tasks t
	JOIN stages s ON s.id = t.stage_id
	JOIN roadmaps r ON r.id = t.roadmap_id
	LEFT JOIN users u ON u.id = t.assignee_id`

func scanTask(row pgx.Row) (TaskDTO, error) {
	t := TaskDTO{Subtasks: make([]SubtaskDTO, 0)}
	err := row.Scan(&t.ID, &t.StageID, &t.RoadmapID, &t.Title, &t.Description, &t.AssigneeID,
		&t.AssigneeName, &t.Priority, &t.Audience, &t.Status, &t.DueDate,
		&t.Position, &t.StageName, &t.CreatedAt)
	return t, err
}

// taskIsBadID: параметр не является валидным UUID (код Postgres 22P02).
func taskIsBadID(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "22P02"
}

// taskPermInfo — данные для проверки прав на задачу.
type taskPermInfo struct {
	roadmapID   string
	applicantID string
	assigneeID  *string
	isMentor    bool // viewer назначен ментором владельца roadmap'а
}

// full: полные права — staff или назначенный ментор.
func (p taskPermInfo) full(role string) bool {
	return httpx.IsStaff(role) || (role == httpx.RoleMentor && p.isMentor)
}

func (p taskPermInfo) isAssignee(uid string) bool {
	return p.assigneeID != nil && *p.assigneeID == uid
}

// taskPerm собирает права на задачу одним запросом.
func (h *H) taskPerm(ctx context.Context, taskID, viewerID string) (taskPermInfo, error) {
	var p taskPermInfo
	err := h.App.Pool.QueryRow(ctx, `
		SELECT t.roadmap_id, r.applicant_id, t.assignee_id,
		       EXISTS(SELECT 1 FROM mentor_assignments ma
		              WHERE ma.mentor_id=$2 AND ma.applicant_id=r.applicant_id)
		FROM tasks t JOIN roadmaps r ON r.id=t.roadmap_id
		WHERE t.id=$1`, taskID, viewerID).
		Scan(&p.roadmapID, &p.applicantID, &p.assigneeID, &p.isMentor)
	return p, err
}

// taskSubtasks: подзадачи для набора задач одним запросом, сгруппированные по task_id.
func (h *H) taskSubtasks(ctx context.Context, taskIDs []string) (map[string][]SubtaskDTO, error) {
	m := make(map[string][]SubtaskDTO)
	if len(taskIDs) == 0 {
		return m, nil
	}
	rows, err := h.App.Pool.Query(ctx,
		`SELECT id, task_id, title, is_done, position FROM subtasks
		 WHERE task_id = ANY($1) ORDER BY position, id`, taskIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var s SubtaskDTO
		if err := rows.Scan(&s.ID, &s.TaskID, &s.Title, &s.IsDone, &s.Position); err != nil {
			return nil, err
		}
		m[s.TaskID] = append(m[s.TaskID], s)
	}
	return m, rows.Err()
}

// taskByID возвращает задачу с подзадачами.
func (h *H) taskByID(ctx context.Context, id string) (TaskDTO, error) {
	t, err := scanTask(h.App.Pool.QueryRow(ctx,
		`SELECT `+taskCols+taskFrom+` WHERE t.id=$1`, id))
	if err != nil {
		return t, err
	}
	subs, err := h.taskSubtasks(ctx, []string{t.ID})
	if err != nil {
		return t, err
	}
	if s, ok := subs[t.ID]; ok {
		t.Subtasks = s
	}
	return t, nil
}

func (h *H) subtaskByID(ctx context.Context, id string) (SubtaskDTO, error) {
	var s SubtaskDTO
	err := h.App.Pool.QueryRow(ctx,
		`SELECT id, task_id, title, is_done, position FROM subtasks WHERE id=$1`, id).
		Scan(&s.ID, &s.TaskID, &s.Title, &s.IsDone, &s.Position)
	return s, err
}

// taskAssigneeAllowed: исполнитель относится к роадмапу — владелец (applicant),
// ментор роадмапа, ментор владельца из mentor_assignments либо admin/super_admin.
func (h *H) taskAssigneeAllowed(ctx context.Context, roadmapID, assigneeID string) (bool, error) {
	if !validUUID(assigneeID) {
		return false, nil
	}
	var ok bool
	err := h.App.Pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM roadmaps r
			WHERE r.id=$1 AND (
				r.applicant_id=$2 OR r.mentor_id=$2
				OR EXISTS(SELECT 1 FROM mentor_assignments ma
				          WHERE ma.mentor_id=$2 AND ma.applicant_id=r.applicant_id)
				OR EXISTS(SELECT 1 FROM users u
				          WHERE u.id=$2 AND u.role IN ('admin','super_admin'))))`,
		roadmapID, assigneeID).Scan(&ok)
	return ok, err
}

// GET /api/tasks?roadmapId=&audience=&assignee=me
func (h *H) ListTasks(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)
	role := httpx.Role(c)

	where := make([]string, 0, 4)
	args := make([]any, 0, 4)
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	// Скоупинг по роли.
	switch {
	case httpx.IsStaff(role):
		// staff видит все задачи
	case role == httpx.RoleMentor:
		p := arg(uid)
		where = append(where, "(t.assignee_id="+p+
			" OR EXISTS(SELECT 1 FROM mentor_assignments ma WHERE ma.mentor_id="+p+
			" AND ma.applicant_id=r.applicant_id))")
	case role == httpx.RoleApplicant:
		where = append(where, "r.applicant_id="+arg(uid), "t.audience='applicant'")
	default:
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав")
	}

	if v := c.QueryParam("roadmapId"); v != "" {
		where = append(where, "t.roadmap_id="+arg(v))
	}
	if v := c.QueryParam("audience"); v != "" {
		if !taskAudienceEnum[v] {
			return httpx.Err(c, http.StatusBadRequest, "недопустимое значение audience")
		}
		where = append(where, "t.audience="+arg(v))
	}
	if v := c.QueryParam("assignee"); v != "" {
		if v != "me" {
			return httpx.Err(c, http.StatusBadRequest, "поддерживается только assignee=me")
		}
		where = append(where, "t.assignee_id="+arg(uid))
	}

	q := `SELECT ` + taskCols + taskFrom
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += " ORDER BY t.due_date NULLS LAST, t.position, t.created_at"

	rows, err := h.App.Pool.Query(ctx, q, args...)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить задачи")
	}
	defer rows.Close()

	tasks := make([]TaskDTO, 0)
	ids := make([]string, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "ошибка чтения задач")
		}
		tasks = append(tasks, t)
		ids = append(ids, t.ID)
	}
	if err := rows.Err(); err != nil {
		if taskIsBadID(err) {
			return httpx.Err(c, http.StatusBadRequest, "некорректный roadmapId")
		}
		return httpx.Err(c, http.StatusInternalServerError, "ошибка чтения задач")
	}

	subs, err := h.taskSubtasks(ctx, ids)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить подзадачи")
	}
	for i := range tasks {
		if s, ok := subs[tasks[i].ID]; ok {
			tasks[i].Subtasks = s
		}
	}
	return c.JSON(http.StatusOK, tasks)
}

// POST /api/tasks
func (h *H) CreateTask(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)
	role := httpx.Role(c)

	var req struct {
		StageID     string  `json:"stageId"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		AssigneeID  string  `json:"assigneeId"`
		Priority    string  `json:"priority"`
		Audience    string  `json:"audience"`
		DueDate     *string `json:"dueDate"`
	}
	if err := c.Bind(&req); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.StageID == "" || req.Title == "" {
		return httpx.Err(c, http.StatusBadRequest, "stageId и title обязательны")
	}

	// Roadmap и его владелец — по этапу.
	var roadmapID, applicantID string
	err := h.App.Pool.QueryRow(ctx,
		`SELECT s.roadmap_id, r.applicant_id FROM stages s
		 JOIN roadmaps r ON r.id=s.roadmap_id WHERE s.id=$1`, req.StageID).
		Scan(&roadmapID, &applicantID)
	if errors.Is(err, pgx.ErrNoRows) || taskIsBadID(err) {
		return httpx.Err(c, http.StatusNotFound, "этап не найден")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось определить roadmap")
	}

	ok, err := h.canAccessApplicant(ctx, uid, role, applicantID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка проверки доступа")
	}
	if !ok {
		return httpx.Err(c, http.StatusForbidden, "нет доступа к этому roadmap")
	}

	if req.Priority == "" {
		req.Priority = "required"
	}
	if !taskPriorityEnum[req.Priority] {
		return httpx.Err(c, http.StatusBadRequest, "недопустимое значение priority")
	}
	if req.Audience == "" {
		req.Audience = "applicant"
	}
	if !taskAudienceEnum[req.Audience] {
		return httpx.Err(c, http.StatusBadRequest, "недопустимое значение audience")
	}

	// Исполнитель: студент назначает только себя; иначе — из тела либо дефолт.
	assigneeID := req.AssigneeID
	switch {
	case role == httpx.RoleApplicant:
		assigneeID = uid
	case assigneeID == "":
		if req.Audience == "applicant" {
			assigneeID = applicantID
		} else {
			assigneeID = uid
		}
	default:
		allowed, err := h.taskAssigneeAllowed(ctx, roadmapID, assigneeID)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "ошибка проверки исполнителя")
		}
		if !allowed {
			return httpx.Err(c, http.StatusBadRequest, "исполнитель не относится к этому roadmap")
		}
	}

	var due *time.Time
	if req.DueDate != nil && *req.DueDate != "" {
		d, err := time.Parse("2006-01-02", *req.DueDate)
		if err != nil {
			return httpx.Err(c, http.StatusBadRequest, "неверный формат dueDate, ожидается YYYY-MM-DD")
		}
		due = &d
	}

	var id string
	err = h.App.Pool.QueryRow(ctx,
		`INSERT INTO tasks (stage_id, roadmap_id, title, description, assignee_id, created_by,
		                    priority, audience, status, due_date, position)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'planned',$9,
		         (SELECT COALESCE(MAX(position),0)+1 FROM tasks WHERE stage_id=$1))
		 RETURNING id`,
		req.StageID, roadmapID, req.Title, req.Description, assigneeID, uid,
		req.Priority, req.Audience, due).Scan(&id)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось создать задачу")
	}

	if assigneeID != uid {
		body := ""
		if req.DueDate != nil && *req.DueDate != "" {
			body = "Срок: " + *req.DueDate
		}
		h.Notify(ctx, []string{assigneeID}, "task_assigned", "Новая задача: "+req.Title, body, "/tasks")
	}

	t, err := h.taskByID(ctx, id)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить созданную задачу")
	}
	return c.JSON(http.StatusCreated, t)
}

// PATCH /api/tasks/:id
func (h *H) UpdateTask(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)
	role := httpx.Role(c)
	taskID := c.Param("id")

	p, err := h.taskPerm(ctx, taskID, uid)
	if errors.Is(err, pgx.ErrNoRows) || taskIsBadID(err) {
		return httpx.Err(c, http.StatusNotFound, "задача не найдена")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка проверки доступа")
	}
	full := p.full(role)
	if !full && !p.isAssignee(uid) {
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав для изменения задачи")
	}

	// RawMessage — чтобы отличать «поле не прислано» от «прислан null».
	var body map[string]json.RawMessage
	if err := json.NewDecoder(c.Request().Body).Decode(&body); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	if !full {
		// Исполнителю доступен только статус.
		for k := range body {
			if k != "status" {
				return httpx.Err(c, http.StatusForbidden, "исполнителю доступно только изменение статуса")
			}
		}
	}

	sets := make([]string, 0, 8)
	args := make([]any, 0, 8)
	add := func(col string, v any) {
		args = append(args, v)
		sets = append(sets, fmt.Sprintf("%s=$%d", col, len(args)))
	}

	if raw, ok := body["title"]; ok {
		var v string
		if err := json.Unmarshal(raw, &v); err != nil || strings.TrimSpace(v) == "" {
			return httpx.Err(c, http.StatusBadRequest, "некорректный title")
		}
		add("title", strings.TrimSpace(v))
	}
	if raw, ok := body["description"]; ok {
		var v string
		if err := json.Unmarshal(raw, &v); err != nil {
			return httpx.Err(c, http.StatusBadRequest, "некорректный description")
		}
		add("description", v)
	}
	if raw, ok := body["assigneeId"]; ok {
		if string(raw) == "null" {
			add("assignee_id", nil)
		} else {
			var v string
			if err := json.Unmarshal(raw, &v); err != nil || v == "" {
				return httpx.Err(c, http.StatusBadRequest, "некорректный assigneeId")
			}
			allowed, err := h.taskAssigneeAllowed(ctx, p.roadmapID, v)
			if err != nil {
				return httpx.Err(c, http.StatusInternalServerError, "ошибка проверки исполнителя")
			}
			if !allowed {
				return httpx.Err(c, http.StatusBadRequest, "исполнитель не относится к этому roadmap")
			}
			add("assignee_id", v)
		}
	}
	if raw, ok := body["priority"]; ok {
		var v string
		if err := json.Unmarshal(raw, &v); err != nil || !taskPriorityEnum[v] {
			return httpx.Err(c, http.StatusBadRequest, "недопустимое значение priority")
		}
		add("priority", v)
	}
	if raw, ok := body["audience"]; ok {
		var v string
		if err := json.Unmarshal(raw, &v); err != nil || !taskAudienceEnum[v] {
			return httpx.Err(c, http.StatusBadRequest, "недопустимое значение audience")
		}
		add("audience", v)
	}
	if raw, ok := body["status"]; ok {
		var v string
		if err := json.Unmarshal(raw, &v); err != nil || !taskStatusEnum[v] {
			return httpx.Err(c, http.StatusBadRequest, "недопустимое значение status")
		}
		add("status", v)
	}
	if raw, ok := body["dueDate"]; ok {
		if string(raw) == "null" {
			add("due_date", nil)
		} else {
			var v string
			if err := json.Unmarshal(raw, &v); err != nil {
				return httpx.Err(c, http.StatusBadRequest, "некорректный dueDate")
			}
			d, err := time.Parse("2006-01-02", v)
			if err != nil {
				return httpx.Err(c, http.StatusBadRequest, "неверный формат dueDate, ожидается YYYY-MM-DD")
			}
			add("due_date", d)
		}
	}

	if len(sets) > 0 {
		args = append(args, taskID)
		q := "UPDATE tasks SET " + strings.Join(sets, ", ") +
			fmt.Sprintf(", updated_at=now() WHERE id=$%d", len(args))
		if _, err := h.App.Pool.Exec(ctx, q, args...); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось обновить задачу")
		}
	}

	t, err := h.taskByID(ctx, taskID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить задачу")
	}
	return c.JSON(http.StatusOK, t)
}

// DELETE /api/tasks/:id
func (h *H) DeleteTask(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)
	role := httpx.Role(c)
	taskID := c.Param("id")

	p, err := h.taskPerm(ctx, taskID, uid)
	if errors.Is(err, pgx.ErrNoRows) || taskIsBadID(err) {
		return httpx.Err(c, http.StatusNotFound, "задача не найдена")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка проверки доступа")
	}
	if !p.full(role) {
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав для удаления задачи")
	}
	if _, err := h.App.Pool.Exec(ctx, `DELETE FROM tasks WHERE id=$1`, taskID); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось удалить задачу")
	}
	return c.NoContent(http.StatusNoContent)
}

// POST /api/tasks/:id/subtasks
func (h *H) CreateSubtask(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)
	role := httpx.Role(c)
	taskID := c.Param("id")

	p, err := h.taskPerm(ctx, taskID, uid)
	if errors.Is(err, pgx.ErrNoRows) || taskIsBadID(err) {
		return httpx.Err(c, http.StatusNotFound, "задача не найдена")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка проверки доступа")
	}
	if !p.full(role) && !p.isAssignee(uid) {
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав для добавления подзадачи")
	}

	var req struct {
		Title string `json:"title"`
	}
	if err := c.Bind(&req); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return httpx.Err(c, http.StatusBadRequest, "title обязателен")
	}

	s := SubtaskDTO{TaskID: taskID, Title: req.Title}
	err = h.App.Pool.QueryRow(ctx,
		`INSERT INTO subtasks (task_id, title, position)
		 VALUES ($1, $2, (SELECT COALESCE(MAX(position),0)+1 FROM subtasks WHERE task_id=$1))
		 RETURNING id, position`, taskID, req.Title).Scan(&s.ID, &s.Position)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось создать подзадачу")
	}
	return c.JSON(http.StatusCreated, s)
}

// PATCH /api/subtasks/:id
func (h *H) UpdateSubtask(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)
	role := httpx.Role(c)
	subID := c.Param("id")

	st, err := h.subtaskByID(ctx, subID)
	if errors.Is(err, pgx.ErrNoRows) || taskIsBadID(err) {
		return httpx.Err(c, http.StatusNotFound, "подзадача не найдена")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить подзадачу")
	}

	p, err := h.taskPerm(ctx, st.TaskID, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "задача не найдена")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка проверки доступа")
	}
	if !p.full(role) && !p.isAssignee(uid) {
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав для изменения подзадачи")
	}

	var req struct {
		Title  *string `json:"title"`
		IsDone *bool   `json:"isDone"`
	}
	if err := c.Bind(&req); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}

	sets := make([]string, 0, 2)
	args := make([]any, 0, 3)
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" {
			return httpx.Err(c, http.StatusBadRequest, "некорректный title")
		}
		args = append(args, t)
		sets = append(sets, fmt.Sprintf("title=$%d", len(args)))
	}
	if req.IsDone != nil {
		args = append(args, *req.IsDone)
		sets = append(sets, fmt.Sprintf("is_done=$%d", len(args)))
	}
	if len(sets) == 0 {
		return c.JSON(http.StatusOK, st)
	}

	args = append(args, subID)
	q := "UPDATE subtasks SET " + strings.Join(sets, ", ") +
		fmt.Sprintf(" WHERE id=$%d", len(args))
	if _, err := h.App.Pool.Exec(ctx, q, args...); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось обновить подзадачу")
	}

	st, err = h.subtaskByID(ctx, subID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить подзадачу")
	}
	return c.JSON(http.StatusOK, st)
}

// DELETE /api/subtasks/:id
func (h *H) DeleteSubtask(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)
	role := httpx.Role(c)
	subID := c.Param("id")

	st, err := h.subtaskByID(ctx, subID)
	if errors.Is(err, pgx.ErrNoRows) || taskIsBadID(err) {
		return httpx.Err(c, http.StatusNotFound, "подзадача не найдена")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить подзадачу")
	}

	p, err := h.taskPerm(ctx, st.TaskID, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "задача не найдена")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "ошибка проверки доступа")
	}
	if !p.full(role) && !p.isAssignee(uid) {
		return httpx.Err(c, http.StatusForbidden, "недостаточно прав для удаления подзадачи")
	}

	if _, err := h.App.Pool.Exec(ctx, `DELETE FROM subtasks WHERE id=$1`, subID); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось удалить подзадачу")
	}
	return c.NoContent(http.StatusNoContent)
}
