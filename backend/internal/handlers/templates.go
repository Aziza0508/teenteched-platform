// Шаблоны roadmap: CRUD, редактирование структуры и назначение студенту.
package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"teenteched/backend/internal/httpx"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

// --- DTO (контракт types.ts) ---

type TemplateTask struct {
	ID            string `json:"id"`
	StageID       string `json:"stageId"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Priority      string `json:"priority"`
	Audience      string `json:"audience"`
	DueOffsetDays *int   `json:"dueOffsetDays"`
	Position      int    `json:"position"`
}

type TemplateStage struct {
	ID          string         `json:"id"`
	TemplateID  string         `json:"templateId"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Position    int            `json:"position"`
	Tasks       []TemplateTask `json:"tasks"`
}

type RoadmapTemplate struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Country     Country   `json:"country"`
	Degree      string    `json:"degree"`
	Year        int       `json:"year"`
	Description string    `json:"description"`
	StagesCount int       `json:"stagesCount"`
	TasksCount  int       `json:"tasksCount"`
	CreatedAt   time.Time `json:"createdAt"`
}

type TemplateDetail struct {
	Template RoadmapTemplate `json:"template"`
	Stages   []TemplateStage `json:"stages"`
}

// tplSelect — шаблон + страна + счётчики этапов/задач подзапросами.
const tplSelect = `SELECT t.id, t.name,
	c.id::text, c.code, c.name, c.flag_emoji, c.flag_url,
	t.degree, t.year, t.description,
	(SELECT COUNT(*) FROM template_stages s WHERE s.template_id = t.id),
	(SELECT COUNT(*) FROM template_tasks x JOIN template_stages s2 ON s2.id = x.stage_id
		WHERE s2.template_id = t.id),
	t.created_at
	FROM roadmap_templates t JOIN countries c ON c.id = t.country_id`

func scanRoadmapTemplate(row pgx.Row) (RoadmapTemplate, error) {
	var t RoadmapTemplate
	err := row.Scan(&t.ID, &t.Name,
		&t.Country.ID, &t.Country.Code, &t.Country.Name, &t.Country.FlagEmoji, &t.Country.FlagURL,
		&t.Degree, &t.Year, &t.Description, &t.StagesCount, &t.TasksCount, &t.CreatedAt)
	return t, err
}

func tplValidDegree(d string) bool { return d == "bachelors" || d == "masters" }
func tplValidPriority(p string) bool {
	return p == "required" || p == "recommended" || p == "optional"
}
func tplValidAudience(a string) bool { return a == "applicant" || a == "coordinator" }

func (h *H) tplCountryExists(ctx context.Context, id string) (bool, error) {
	var ok bool
	err := h.App.Pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM countries WHERE id = $1::int)`, id).Scan(&ok)
	return ok, err
}

// tplDetail собирает TemplateDetail: шаблон + этапы (по position) + задачи (по position).
func (h *H) tplDetail(ctx context.Context, id string) (TemplateDetail, error) {
	var d TemplateDetail
	t, err := scanRoadmapTemplate(h.App.Pool.QueryRow(ctx, tplSelect+` WHERE t.id = $1`, id))
	if err != nil {
		return d, err
	}
	d.Template = t
	d.Stages = make([]TemplateStage, 0)

	rows, err := h.App.Pool.Query(ctx,
		`SELECT id, template_id, name, description, position
		 FROM template_stages WHERE template_id = $1 ORDER BY position`, id)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	idx := map[string]int{} // stageID -> индекс в d.Stages
	for rows.Next() {
		var s TemplateStage
		if err := rows.Scan(&s.ID, &s.TemplateID, &s.Name, &s.Description, &s.Position); err != nil {
			return d, err
		}
		s.Tasks = make([]TemplateTask, 0)
		idx[s.ID] = len(d.Stages)
		d.Stages = append(d.Stages, s)
	}
	if err := rows.Err(); err != nil {
		return d, err
	}
	rows.Close()

	trows, err := h.App.Pool.Query(ctx,
		`SELECT tt.id, tt.stage_id, tt.title, tt.description, tt.priority, tt.audience,
		        tt.due_offset_days, tt.position
		 FROM template_tasks tt JOIN template_stages s ON s.id = tt.stage_id
		 WHERE s.template_id = $1 ORDER BY tt.position`, id)
	if err != nil {
		return d, err
	}
	defer trows.Close()
	for trows.Next() {
		var tk TemplateTask
		if err := trows.Scan(&tk.ID, &tk.StageID, &tk.Title, &tk.Description,
			&tk.Priority, &tk.Audience, &tk.DueOffsetDays, &tk.Position); err != nil {
			return d, err
		}
		if i, ok := idx[tk.StageID]; ok {
			d.Stages[i].Tasks = append(d.Stages[i].Tasks, tk)
		}
	}
	return d, trows.Err()
}

// GET /api/templates
func (h *H) ListTemplates(c echo.Context) error {
	ctx := c.Request().Context()
	rows, err := h.App.Pool.Query(ctx, tplSelect+` ORDER BY t.created_at`)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить шаблоны")
	}
	defer rows.Close()
	out := make([]RoadmapTemplate, 0)
	for rows.Next() {
		t, err := scanRoadmapTemplate(rows)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать шаблон")
		}
		out = append(out, t)
	}
	if rows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить шаблоны")
	}
	return c.JSON(http.StatusOK, out)
}

// POST /api/templates
func (h *H) CreateTemplate(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)

	var req struct {
		Name        string `json:"name"`
		CountryID   string `json:"countryId"`
		Degree      string `json:"degree"`
		Year        int    `json:"year"`
		Description string `json:"description"`
	}
	if err := c.Bind(&req); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	if req.Name == "" {
		return httpx.Err(c, http.StatusBadRequest, "укажите название шаблона")
	}
	if _, err := strconv.Atoi(req.CountryID); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректная страна")
	}
	if !tplValidDegree(req.Degree) {
		return httpx.Err(c, http.StatusBadRequest, "степень должна быть bachelors или masters")
	}
	if req.Year <= 0 {
		return httpx.Err(c, http.StatusBadRequest, "укажите год поступления")
	}
	ok, err := h.tplCountryExists(ctx, req.CountryID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить страну")
	}
	if !ok {
		return httpx.Err(c, http.StatusBadRequest, "страна не найдена")
	}

	var id string
	err = h.App.Pool.QueryRow(ctx,
		`INSERT INTO roadmap_templates (name, country_id, degree, year, description, created_by)
		 VALUES ($1, $2::int, $3, $4, $5, $6) RETURNING id`,
		req.Name, req.CountryID, req.Degree, req.Year, req.Description, uid).Scan(&id)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось создать шаблон")
	}

	t, err := scanRoadmapTemplate(h.App.Pool.QueryRow(ctx, tplSelect+` WHERE t.id = $1`, id))
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать созданный шаблон")
	}
	return c.JSON(http.StatusCreated, t)
}

// GET /api/templates/:id
func (h *H) GetTemplate(c echo.Context) error {
	ctx := c.Request().Context()
	if !validUUID(c.Param("id")) {
		return httpx.Err(c, http.StatusNotFound, "шаблон не найден")
	}
	d, err := h.tplDetail(ctx, c.Param("id"))
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "шаблон не найден")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить шаблон")
	}
	return c.JSON(http.StatusOK, d)
}

// PATCH /api/templates/:id — частичное обновление.
func (h *H) UpdateTemplate(c echo.Context) error {
	ctx := c.Request().Context()
	id := c.Param("id")
	if !validUUID(id) {
		return httpx.Err(c, http.StatusNotFound, "шаблон не найден")
	}

	var req struct {
		Name        *string `json:"name"`
		CountryID   *string `json:"countryId"`
		Degree      *string `json:"degree"`
		Year        *int    `json:"year"`
		Description *string `json:"description"`
	}
	if err := c.Bind(&req); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	if req.Name != nil && *req.Name == "" {
		return httpx.Err(c, http.StatusBadRequest, "название не может быть пустым")
	}
	if req.Degree != nil && !tplValidDegree(*req.Degree) {
		return httpx.Err(c, http.StatusBadRequest, "степень должна быть bachelors или masters")
	}
	if req.Year != nil && *req.Year <= 0 {
		return httpx.Err(c, http.StatusBadRequest, "некорректный год")
	}
	if req.CountryID != nil {
		if _, err := strconv.Atoi(*req.CountryID); err != nil {
			return httpx.Err(c, http.StatusBadRequest, "некорректная страна")
		}
		ok, err := h.tplCountryExists(ctx, *req.CountryID)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить страну")
		}
		if !ok {
			return httpx.Err(c, http.StatusBadRequest, "страна не найдена")
		}
	}

	tag, err := h.App.Pool.Exec(ctx,
		`UPDATE roadmap_templates SET
			name        = COALESCE($2, name),
			country_id  = COALESCE($3::int, country_id),
			degree      = COALESCE($4, degree),
			year        = COALESCE($5, year),
			description = COALESCE($6, description)
		 WHERE id = $1`,
		id, req.Name, req.CountryID, req.Degree, req.Year, req.Description)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось обновить шаблон")
	}
	if tag.RowsAffected() == 0 {
		return httpx.Err(c, http.StatusNotFound, "шаблон не найден")
	}

	t, err := scanRoadmapTemplate(h.App.Pool.QueryRow(ctx, tplSelect+` WHERE t.id = $1`, id))
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать шаблон")
	}
	return c.JSON(http.StatusOK, t)
}

// DELETE /api/templates/:id — каскадом удаляет этапы/задачи/подзадачи шаблона.
func (h *H) DeleteTemplate(c echo.Context) error {
	ctx := c.Request().Context()
	if !validUUID(c.Param("id")) {
		return httpx.Err(c, http.StatusNotFound, "шаблон не найден")
	}
	tag, err := h.App.Pool.Exec(ctx,
		`DELETE FROM roadmap_templates WHERE id = $1`, c.Param("id"))
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось удалить шаблон")
	}
	if tag.RowsAffected() == 0 {
		return httpx.Err(c, http.StatusNotFound, "шаблон не найден")
	}
	return c.NoContent(http.StatusNoContent)
}

// PUT /api/templates/:id/structure — полная замена структуры шаблона.
func (h *H) PutTemplateStructure(c echo.Context) error {
	ctx := c.Request().Context()
	id := c.Param("id")
	if !validUUID(id) {
		return httpx.Err(c, http.StatusNotFound, "шаблон не найден")
	}

	var req struct {
		Stages []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Tasks       []struct {
				Title         string `json:"title"`
				Description   string `json:"description"`
				Priority      string `json:"priority"`
				Audience      string `json:"audience"`
				DueOffsetDays *int   `json:"dueOffsetDays"`
			} `json:"tasks"`
		} `json:"stages"`
	}
	if err := c.Bind(&req); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	for _, s := range req.Stages {
		if s.Name == "" {
			return httpx.Err(c, http.StatusBadRequest, "у каждого этапа должно быть название")
		}
		for _, t := range s.Tasks {
			if t.Title == "" {
				return httpx.Err(c, http.StatusBadRequest, "у каждой задачи должно быть название")
			}
			if t.Priority != "" && !tplValidPriority(t.Priority) {
				return httpx.Err(c, http.StatusBadRequest, "некорректный приоритет задачи")
			}
			if t.Audience != "" && !tplValidAudience(t.Audience) {
				return httpx.Err(c, http.StatusBadRequest, "некорректная аудитория задачи")
			}
		}
	}

	var exists bool
	if err := h.App.Pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM roadmap_templates WHERE id = $1)`, id).Scan(&exists); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить шаблон")
	}
	if !exists {
		return httpx.Err(c, http.StatusNotFound, "шаблон не найден")
	}

	tx, err := h.App.Pool.Begin(ctx)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось начать транзакцию")
	}
	defer tx.Rollback(ctx)

	// Старая структура удаляется каскадом вместе с задачами и подзадачами.
	if _, err := tx.Exec(ctx, `DELETE FROM template_stages WHERE template_id = $1`, id); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось очистить структуру шаблона")
	}
	for i, s := range req.Stages {
		var stageID string
		err := tx.QueryRow(ctx,
			`INSERT INTO template_stages (template_id, name, description, position)
			 VALUES ($1, $2, $3, $4) RETURNING id`,
			id, s.Name, s.Description, i).Scan(&stageID)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось сохранить этап")
		}
		for j, t := range s.Tasks {
			priority := t.Priority
			if priority == "" {
				priority = "required"
			}
			audience := t.Audience
			if audience == "" {
				audience = "applicant"
			}
			if _, err := tx.Exec(ctx,
				`INSERT INTO template_tasks (stage_id, title, description, priority, audience, due_offset_days, position)
				 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				stageID, t.Title, t.Description, priority, audience, t.DueOffsetDays, j); err != nil {
				return httpx.Err(c, http.StatusInternalServerError, "не удалось сохранить задачу")
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось сохранить структуру")
	}

	d, err := h.tplDetail(ctx, id)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать шаблон")
	}
	return c.JSON(http.StatusOK, d)
}

// POST /api/templates/:id/assign — создать roadmap студенту по шаблону.
func (h *H) AssignTemplate(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)
	tplID := c.Param("id")
	if !validUUID(tplID) {
		return httpx.Err(c, http.StatusNotFound, "шаблон не найден")
	}

	var req struct {
		ApplicantID string `json:"applicantId"`
		MentorID    string `json:"mentorId"`
	}
	if err := c.Bind(&req); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	if req.ApplicantID == "" {
		return httpx.Err(c, http.StatusBadRequest, "укажите applicantId")
	}
	if !validUUID(req.ApplicantID) {
		return httpx.Err(c, http.StatusBadRequest, "некорректный идентификатор студента")
	}
	if req.MentorID != "" && !validUUID(req.MentorID) {
		return httpx.Err(c, http.StatusBadRequest, "некорректный идентификатор ментора")
	}

	// Шаблон
	var tplName, degree string
	var countryID, year int
	err := h.App.Pool.QueryRow(ctx,
		`SELECT name, country_id, degree, year FROM roadmap_templates WHERE id = $1`, tplID).
		Scan(&tplName, &countryID, &degree, &year)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "шаблон не найден")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось получить шаблон")
	}

	// Студент: существует и имеет роль applicant
	var appRole string
	err = h.App.Pool.QueryRow(ctx, `SELECT role FROM users WHERE id = $1`, req.ApplicantID).Scan(&appRole)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Err(c, http.StatusNotFound, "студент не найден")
	}
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить студента")
	}
	if appRole != httpx.RoleApplicant {
		return httpx.Err(c, http.StatusBadRequest, "пользователь не является студентом")
	}

	// Ментор: из тела или текущее назначение студента
	var mentorID *string
	if req.MentorID != "" {
		var mRole string
		err = h.App.Pool.QueryRow(ctx, `SELECT role FROM users WHERE id = $1`, req.MentorID).Scan(&mRole)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.Err(c, http.StatusNotFound, "ментор не найден")
		}
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить ментора")
		}
		if mRole != httpx.RoleMentor {
			return httpx.Err(c, http.StatusBadRequest, "пользователь не является ментором")
		}
		mentorID = &req.MentorID
	} else {
		// Берётся только действующий ментор: активный и не сменивший роль.
		var mid string
		err = h.App.Pool.QueryRow(ctx,
			`SELECT ma.mentor_id FROM mentor_assignments ma
			 JOIN users u ON u.id = ma.mentor_id
			 WHERE ma.applicant_id = $1 AND u.role = 'mentor' AND u.is_active
			 ORDER BY ma.created_at DESC LIMIT 1`, req.ApplicantID).Scan(&mid)
		if err == nil {
			mentorID = &mid
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось определить ментора")
		}
	}

	// Структура шаблона читается заранее: внутри транзакции нельзя
	// выполнять новые запросы, пока открыт курсор.
	type tStage struct {
		id, name, desc string
		pos            int
	}
	srows, err := h.App.Pool.Query(ctx,
		`SELECT id, name, description, position FROM template_stages
		 WHERE template_id = $1 ORDER BY position`, tplID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать этапы шаблона")
	}
	tStages := make([]tStage, 0)
	for srows.Next() {
		var s tStage
		if err := srows.Scan(&s.id, &s.name, &s.desc, &s.pos); err != nil {
			srows.Close()
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать этапы шаблона")
		}
		tStages = append(tStages, s)
	}
	srows.Close()
	if srows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать этапы шаблона")
	}

	type tTask struct {
		id, stageID, title, desc, priority, audience string
		dueOffset                                    *int
		pos                                          int
	}
	trows, err := h.App.Pool.Query(ctx,
		`SELECT tt.id, tt.stage_id, tt.title, tt.description, tt.priority, tt.audience,
		        tt.due_offset_days, tt.position
		 FROM template_tasks tt JOIN template_stages s ON s.id = tt.stage_id
		 WHERE s.template_id = $1 ORDER BY s.position, tt.position`, tplID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать задачи шаблона")
	}
	tTasks := make([]tTask, 0)
	for trows.Next() {
		var t tTask
		if err := trows.Scan(&t.id, &t.stageID, &t.title, &t.desc, &t.priority, &t.audience,
			&t.dueOffset, &t.pos); err != nil {
			trows.Close()
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать задачи шаблона")
		}
		tTasks = append(tTasks, t)
	}
	trows.Close()
	if trows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать задачи шаблона")
	}

	type tSub struct {
		taskID, title string
		pos           int
	}
	subrows, err := h.App.Pool.Query(ctx,
		`SELECT ts.task_id, ts.title, ts.position
		 FROM template_subtasks ts
		 JOIN template_tasks tt ON tt.id = ts.task_id
		 JOIN template_stages s ON s.id = tt.stage_id
		 WHERE s.template_id = $1 ORDER BY ts.position`, tplID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать подзадачи шаблона")
	}
	tSubs := make([]tSub, 0)
	for subrows.Next() {
		var s tSub
		if err := subrows.Scan(&s.taskID, &s.title, &s.pos); err != nil {
			subrows.Close()
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать подзадачи шаблона")
		}
		tSubs = append(tSubs, s)
	}
	subrows.Close()
	if subrows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать подзадачи шаблона")
	}

	tx, err := h.App.Pool.Begin(ctx)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось начать транзакцию")
	}
	defer tx.Rollback(ctx)

	var roadmapID string
	err = tx.QueryRow(ctx,
		`INSERT INTO roadmaps (applicant_id, mentor_id, template_id, name, country_id, degree, year)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		req.ApplicantID, mentorID, tplID, tplName, countryID, degree, year).Scan(&roadmapID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось создать roadmap")
	}

	// Этапы: первый — in_progress, остальные planned
	stageMap := make(map[string]string, len(tStages)) // id этапа шаблона -> id нового этапа
	for i, s := range tStages {
		status := "planned"
		if i == 0 {
			status = "in_progress"
		}
		var newID string
		err := tx.QueryRow(ctx,
			`INSERT INTO stages (roadmap_id, name, description, position, status)
			 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			roadmapID, s.name, s.desc, s.pos, status).Scan(&newID)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось скопировать этапы")
		}
		stageMap[s.id] = newID
	}

	// Задачи: assignee по аудитории, due_date = сегодня + смещение
	coordAssignee := uid // задачи координатора — ментору, иначе создателю
	if mentorID != nil {
		coordAssignee = *mentorID
	}
	taskMap := make(map[string]string, len(tTasks)) // id задачи шаблона -> id новой задачи
	for _, t := range tTasks {
		assignee := req.ApplicantID
		if t.audience == "coordinator" {
			assignee = coordAssignee
		}
		var newID string
		err := tx.QueryRow(ctx,
			`INSERT INTO tasks (stage_id, roadmap_id, title, description, assignee_id, created_by,
			                    priority, audience, status, due_date, position)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'planned', CURRENT_DATE + $9::int, $10)
			 RETURNING id`,
			stageMap[t.stageID], roadmapID, t.title, t.desc, assignee, uid,
			t.priority, t.audience, t.dueOffset, t.pos).Scan(&newID)
		if err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось скопировать задачи")
		}
		taskMap[t.id] = newID
	}

	for _, s := range tSubs {
		if _, err := tx.Exec(ctx,
			`INSERT INTO subtasks (task_id, title, position) VALUES ($1, $2, $3)`,
			taskMap[s.taskID], s.title, s.pos); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось скопировать подзадачи")
		}
	}

	// Явно переданный ментор закрепляется за студентом, если ещё не закреплён
	if req.MentorID != "" {
		if _, err := tx.Exec(ctx,
			`INSERT INTO mentor_assignments (mentor_id, applicant_id, assigned_by)
			 VALUES ($1, $2, $3) ON CONFLICT (mentor_id, applicant_id) DO NOTHING`,
			req.MentorID, req.ApplicantID, uid); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось закрепить ментора")
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось сохранить roadmap")
	}

	h.Notify(ctx, []string{req.ApplicantID}, "info",
		"Вам назначен roadmap «"+tplName+"»", "", "/roadmap")

	// Итоговый Roadmap DTO (форма как в be:roadmaps)
	var rm Roadmap
	err = h.App.Pool.QueryRow(ctx,
		`SELECT r.id, r.applicant_id, trim(a.first_name || ' ' || a.last_name),
		        r.mentor_id, COALESCE(trim(m.first_name || ' ' || m.last_name), ''),
		        r.name, r.degree, r.year, r.status,
		        c.id::text, c.code, c.name, c.flag_emoji, c.flag_url,
		        (SELECT COUNT(*) FROM tasks t WHERE t.roadmap_id = r.id),
		        (SELECT COUNT(*) FROM tasks t WHERE t.roadmap_id = r.id AND t.status = 'done'),
		        r.created_at
		 FROM roadmaps r
		 JOIN users a ON a.id = r.applicant_id
		 LEFT JOIN users m ON m.id = r.mentor_id
		 JOIN countries c ON c.id = r.country_id
		 WHERE r.id = $1`, roadmapID).Scan(
		&rm.ID, &rm.ApplicantID, &rm.ApplicantName, &rm.MentorID, &rm.MentorName,
		&rm.Name, &rm.Degree, &rm.Year, &rm.Status,
		&rm.Country.ID, &rm.Country.Code, &rm.Country.Name, &rm.Country.FlagEmoji, &rm.Country.FlagURL,
		&rm.Progress.Total, &rm.Progress.Done, &rm.CreatedAt)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "roadmap создан, но не удалось его прочитать")
	}
	if rm.Progress.Total > 0 {
		rm.Progress.Percent = rm.Progress.Done * 100 / rm.Progress.Total
	}
	return c.JSON(http.StatusCreated, rm)
}
