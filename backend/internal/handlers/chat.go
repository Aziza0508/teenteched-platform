package handlers

// Чаты: диалоги, сообщения, отметка о прочтении и WebSocket-подключение.

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"teenteched/backend/internal/httpx"

	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v4"
)

// ConversationMemberDTO — контракт ConversationMember из types.ts.
type ConversationMemberDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	AvatarColor string `json:"avatarColor"`
	Role        string `json:"role"`
}

// MessageDTO — контракт Message из types.ts.
type MessageDTO struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderID       string    `json:"senderId"`
	SenderName     string    `json:"senderName"`
	Body           string    `json:"body"`
	CreatedAt      time.Time `json:"createdAt"`
}

// ConversationDTO — контракт Conversation из types.ts.
type ConversationDTO struct {
	ID          string                  `json:"id"`
	Type        string                  `json:"type"`
	Title       string                  `json:"title"`
	Members     []ConversationMemberDTO `json:"members"`
	LastMessage *MessageDTO             `json:"lastMessage"`
	UnreadCount int                     `json:"unreadCount"`
}

// senderNameExpr — отображаемое имя пользователя (last_name может быть пустым).
const senderNameExpr = `trim(u.first_name || ' ' || u.last_name)`

func (h *H) isConversationMember(ctx context.Context, convID, userID string) (bool, error) {
	if !validUUID(convID) {
		return false, nil // кривой id — заведомо не участник, а не 500 от постгреса (22P02)
	}
	var ok bool
	err := h.App.Pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM conversation_members WHERE conversation_id=$1 AND user_id=$2)`,
		convID, userID).Scan(&ok)
	return ok, err
}

// getConversationDTO собирает полный DTO одного диалога глазами viewerID.
func (h *H) getConversationDTO(ctx context.Context, viewerID, convID string) (ConversationDTO, error) {
	dto := ConversationDTO{Members: make([]ConversationMemberDTO, 0)}
	err := h.App.Pool.QueryRow(ctx,
		`SELECT id, type, title FROM conversations WHERE id=$1`, convID).
		Scan(&dto.ID, &dto.Type, &dto.Title)
	if err != nil {
		return dto, err
	}

	rows, err := h.App.Pool.Query(ctx,
		`SELECT u.id, `+senderNameExpr+`, u.avatar_color, u.role
		 FROM conversation_members cm
		 JOIN users u ON u.id = cm.user_id
		 WHERE cm.conversation_id=$1
		 ORDER BY u.first_name, u.last_name`, convID)
	if err != nil {
		return dto, err
	}
	defer rows.Close()
	for rows.Next() {
		var m ConversationMemberDTO
		if err := rows.Scan(&m.ID, &m.Name, &m.AvatarColor, &m.Role); err != nil {
			return dto, err
		}
		dto.Members = append(dto.Members, m)
	}
	if err := rows.Err(); err != nil {
		return dto, err
	}

	var last MessageDTO
	err = h.App.Pool.QueryRow(ctx,
		`SELECT m.id, m.conversation_id, m.sender_id, `+senderNameExpr+`, m.body, m.created_at
		 FROM messages m JOIN users u ON u.id = m.sender_id
		 WHERE m.conversation_id=$1
		 ORDER BY m.created_at DESC LIMIT 1`, convID).
		Scan(&last.ID, &last.ConversationID, &last.SenderID, &last.SenderName, &last.Body, &last.CreatedAt)
	switch {
	case err == nil:
		dto.LastMessage = &last
	case errors.Is(err, pgx.ErrNoRows):
		// сообщений ещё нет — lastMessage остаётся null
	default:
		return dto, err
	}

	err = h.App.Pool.QueryRow(ctx,
		`SELECT count(*)
		 FROM messages m
		 JOIN conversation_members cm ON cm.conversation_id = m.conversation_id AND cm.user_id=$2
		 WHERE m.conversation_id=$1 AND m.created_at > cm.last_read_at AND m.sender_id <> $2`,
		convID, viewerID).Scan(&dto.UnreadCount)
	return dto, err
}

// ListConversations — GET /api/conversations: диалоги текущего пользователя.
func (h *H) ListConversations(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)

	// Диалоги сразу в нужном порядке: по времени последнего сообщения,
	// без сообщений — по времени создания диалога.
	rows, err := h.App.Pool.Query(ctx,
		`SELECT c.id, c.type, c.title
		 FROM conversations c
		 JOIN conversation_members cm ON cm.conversation_id = c.id AND cm.user_id=$1
		 ORDER BY COALESCE(
		     (SELECT max(m.created_at) FROM messages m WHERE m.conversation_id = c.id),
		     c.created_at) DESC`, uid)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить диалоги")
	}
	defer rows.Close()

	out := make([]ConversationDTO, 0)
	ids := make([]string, 0)
	index := map[string]int{} // id диалога -> позиция в out
	for rows.Next() {
		var d ConversationDTO
		if err := rows.Scan(&d.ID, &d.Type, &d.Title); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать диалог")
		}
		d.Members = make([]ConversationMemberDTO, 0)
		index[d.ID] = len(out)
		out = append(out, d)
		ids = append(ids, d.ID)
	}
	if rows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить диалоги")
	}
	if len(out) == 0 {
		return c.JSON(http.StatusOK, out)
	}

	// Участники всех диалогов одним запросом.
	mrows, err := h.App.Pool.Query(ctx,
		`SELECT cm.conversation_id, u.id, `+senderNameExpr+`, u.avatar_color, u.role
		 FROM conversation_members cm
		 JOIN users u ON u.id = cm.user_id
		 WHERE cm.conversation_id = ANY($1::uuid[])
		 ORDER BY u.first_name, u.last_name`, ids)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить участников")
	}
	defer mrows.Close()
	for mrows.Next() {
		var convID string
		var m ConversationMemberDTO
		if err := mrows.Scan(&convID, &m.ID, &m.Name, &m.AvatarColor, &m.Role); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать участника")
		}
		if i, ok := index[convID]; ok {
			out[i].Members = append(out[i].Members, m)
		}
	}
	if mrows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить участников")
	}

	// Последние сообщения через DISTINCT ON.
	lrows, err := h.App.Pool.Query(ctx,
		`SELECT DISTINCT ON (m.conversation_id)
		        m.id, m.conversation_id, m.sender_id, `+senderNameExpr+`, m.body, m.created_at
		 FROM messages m JOIN users u ON u.id = m.sender_id
		 WHERE m.conversation_id = ANY($1::uuid[])
		 ORDER BY m.conversation_id, m.created_at DESC`, ids)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить сообщения")
	}
	defer lrows.Close()
	for lrows.Next() {
		var msg MessageDTO
		if err := lrows.Scan(&msg.ID, &msg.ConversationID, &msg.SenderID, &msg.SenderName, &msg.Body, &msg.CreatedAt); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать сообщение")
		}
		if i, ok := index[msg.ConversationID]; ok {
			m := msg
			out[i].LastMessage = &m
		}
	}
	if lrows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить сообщения")
	}

	// Непрочитанные: чужие сообщения новее моего last_read_at.
	urows, err := h.App.Pool.Query(ctx,
		`SELECT m.conversation_id, count(*)
		 FROM messages m
		 JOIN conversation_members cm ON cm.conversation_id = m.conversation_id AND cm.user_id=$1
		 WHERE m.created_at > cm.last_read_at AND m.sender_id <> $1
		 GROUP BY m.conversation_id`, uid)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось посчитать непрочитанные")
	}
	defer urows.Close()
	for urows.Next() {
		var convID string
		var n int
		if err := urows.Scan(&convID, &n); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось посчитать непрочитанные")
		}
		if i, ok := index[convID]; ok {
			out[i].UnreadCount = n
		}
	}
	if urows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось посчитать непрочитанные")
	}

	return c.JSON(http.StatusOK, out)
}

// CreateConversation — POST /api/conversations: {type, memberIds, title?}.
func (h *H) CreateConversation(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)

	var req struct {
		Type      string   `json:"type"`
		MemberIDs []string `json:"memberIds"`
		Title     string   `json:"title"`
	}
	if err := c.Bind(&req); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	if req.Type != "direct" && req.Type != "group" {
		return httpx.Err(c, http.StatusBadRequest, "тип диалога должен быть direct или group")
	}

	// memberIds приходят без текущего пользователя; на всякий случай дедуплицируем.
	seen := map[string]bool{uid: true}
	others := make([]string, 0, len(req.MemberIDs))
	for _, id := range req.MemberIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		others = append(others, id)
	}
	all := append([]string{uid}, others...)

	title := strings.TrimSpace(req.Title)
	if req.Type == "direct" {
		if len(all) != 2 {
			return httpx.Err(c, http.StatusBadRequest, "личный диалог должен содержать ровно двух участников")
		}
		title = ""
	} else {
		if title == "" {
			return httpx.Err(c, http.StatusBadRequest, "укажите название группового чата")
		}
		if len(all) < 2 {
			return httpx.Err(c, http.StatusBadRequest, "в групповом чате должно быть не меньше двух участников")
		}
	}

	// Все участники должны существовать.
	var cnt int
	if err := h.App.Pool.QueryRow(ctx,
		`SELECT count(*) FROM users WHERE id = ANY($1::uuid[])`, others).Scan(&cnt); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректный идентификатор участника")
	}
	if cnt != len(others) {
		return httpx.Err(c, http.StatusBadRequest, "некоторые участники не найдены")
	}

	// Не-staff может звать в чат только свои контакты (модель ListContacts):
	// applicant — своих менторов и staff; mentor — своих студентов, менторов и staff.
	// Участники при этом должны быть активны.
	role := httpx.Role(c)
	if !httpx.IsStaff(role) {
		sql := `SELECT count(*) FROM users WHERE is_active AND id = ANY($2::uuid[])`
		if role == httpx.RoleApplicant {
			sql += ` AND (role IN ('admin','super_admin')
				OR id IN (SELECT mentor_id FROM mentor_assignments WHERE applicant_id=$1))`
		} else { // mentor
			sql += ` AND (role IN ('admin','super_admin','mentor')
				OR id IN (SELECT applicant_id FROM mentor_assignments WHERE mentor_id=$1))`
		}
		var allowed int
		if err := h.App.Pool.QueryRow(ctx, sql, uid, others).Scan(&allowed); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить участников")
		}
		if allowed != len(others) {
			return httpx.Err(c, http.StatusForbidden, "нельзя начать чат с этим пользователем")
		}
	}

	// direct: ключ из отсортированной пары участников (формат как в миграции 002);
	// если диалог с тем же составом уже есть — возвращаем его.
	var directKey *string
	if req.Type == "direct" {
		a, b := strings.ToLower(uid), strings.ToLower(others[0])
		if b < a {
			a, b = b, a
		}
		k := a + ":" + b
		directKey = &k

		var existingID string
		err := h.App.Pool.QueryRow(ctx,
			`SELECT id FROM conversations WHERE direct_key=$1`, k).Scan(&existingID)
		if err == nil {
			dto, derr := h.getConversationDTO(ctx, uid, existingID)
			if derr != nil {
				return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить диалог")
			}
			return c.JSON(http.StatusOK, dto)
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить существующие диалоги")
		}
	}

	tx, err := h.App.Pool.Begin(ctx)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось создать диалог")
	}
	defer tx.Rollback(ctx)

	var convID string
	if err := tx.QueryRow(ctx,
		`INSERT INTO conversations (type, title, created_by, direct_key) VALUES ($1,$2,$3,$4) RETURNING id`,
		req.Type, title, uid, directKey).Scan(&convID); err != nil {
		// Гонка: параллельный запрос уже создал такой же direct-диалог — возвращаем его.
		var pgErr *pgconn.PgError
		if directKey != nil && errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			var existingID string
			if err := h.App.Pool.QueryRow(ctx,
				`SELECT id FROM conversations WHERE direct_key=$1`, *directKey).Scan(&existingID); err == nil {
				if dto, derr := h.getConversationDTO(ctx, uid, existingID); derr == nil {
					return c.JSON(http.StatusOK, dto)
				}
			}
			return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить диалог")
		}
		return httpx.Err(c, http.StatusInternalServerError, "не удалось создать диалог")
	}
	// last_read_at = now() по умолчанию для всех участников.
	if _, err := tx.Exec(ctx,
		`INSERT INTO conversation_members (conversation_id, user_id)
		 SELECT $1, unnest($2::uuid[])`, convID, all); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось добавить участников")
	}
	if err := tx.Commit(ctx); err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось создать диалог")
	}

	if req.Type == "group" && len(others) > 0 {
		h.Notify(ctx, others, "message", "Новый чат", title, "/chat")
	}

	dto, err := h.getConversationDTO(ctx, uid, convID)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить диалог")
	}
	return c.JSON(http.StatusCreated, dto)
}

// ListMessages — GET /api/conversations/:id/messages?before=RFC3339.
func (h *H) ListMessages(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)
	convID := c.Param("id")

	ok, err := h.isConversationMember(ctx, convID, uid)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить доступ к диалогу")
	}
	if !ok {
		return httpx.Err(c, http.StatusForbidden, "нет доступа к диалогу")
	}

	var before *time.Time
	if raw := c.QueryParam("before"); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return httpx.Err(c, http.StatusBadRequest, "некорректный параметр before")
		}
		before = &t
	}

	// Последние 100 сообщений (старше before, если задан) в хронологическом порядке.
	rows, err := h.App.Pool.Query(ctx,
		`SELECT * FROM (
		     SELECT m.id, m.conversation_id, m.sender_id, `+senderNameExpr+` AS sender_name,
		            m.body, m.created_at
		     FROM messages m JOIN users u ON u.id = m.sender_id
		     WHERE m.conversation_id=$1 AND ($2::timestamptz IS NULL OR m.created_at < $2)
		     ORDER BY m.created_at DESC LIMIT 100
		 ) t ORDER BY created_at ASC`, convID, before)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить сообщения")
	}
	defer rows.Close()

	out := make([]MessageDTO, 0)
	for rows.Next() {
		var m MessageDTO
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.SenderName, &m.Body, &m.CreatedAt); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать сообщение")
		}
		out = append(out, m)
	}
	if rows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить сообщения")
	}
	return c.JSON(http.StatusOK, out)
}

// SendMessage — POST /api/conversations/:id/messages: {body}.
func (h *H) SendMessage(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)
	convID := c.Param("id")

	ok, err := h.isConversationMember(ctx, convID, uid)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось проверить доступ к диалогу")
	}
	if !ok {
		return httpx.Err(c, http.StatusForbidden, "нет доступа к диалогу")
	}

	var req struct {
		Body string `json:"body"`
	}
	if err := c.Bind(&req); err != nil {
		return httpx.Err(c, http.StatusBadRequest, "некорректное тело запроса")
	}
	body := strings.TrimSpace(req.Body)
	if body == "" {
		return httpx.Err(c, http.StatusBadRequest, "сообщение не может быть пустым")
	}

	dto := MessageDTO{ConversationID: convID, SenderID: uid, Body: body}
	err = h.App.Pool.QueryRow(ctx,
		`WITH ins AS (
		     INSERT INTO messages (conversation_id, sender_id, body)
		     VALUES ($1,$2,$3) RETURNING id, created_at
		 )
		 SELECT ins.id, ins.created_at, `+senderNameExpr+`
		 FROM ins JOIN users u ON u.id=$2`,
		convID, uid, body).Scan(&dto.ID, &dto.CreatedAt, &dto.SenderName)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось отправить сообщение")
	}

	// Всем участникам (включая отправителя) — событие в WebSocket.
	mrows, err := h.App.Pool.Query(ctx,
		`SELECT user_id FROM conversation_members WHERE conversation_id=$1`, convID)
	if err == nil {
		memberIDs := make([]string, 0)
		for mrows.Next() {
			var id string
			if err := mrows.Scan(&id); err == nil {
				memberIDs = append(memberIDs, id)
			}
		}
		mrows.Close()
		h.App.Hub.SendToUsers(memberIDs, "message.new", dto)
		// Здесь будет дублирование в Telegram-бота: получателям (кроме отправителя)
		// с заполненным telegram_chat_id сообщение уйдёт и туда.
	}

	return c.JSON(http.StatusCreated, dto)
}

// MarkRead — POST /api/conversations/:id/read: обновляет last_read_at.
func (h *H) MarkRead(c echo.Context) error {
	ctx := c.Request().Context()
	uid := httpx.UserID(c)
	convID := c.Param("id")
	if !validUUID(convID) {
		return httpx.Err(c, http.StatusForbidden, "нет доступа к диалогу")
	}

	tag, err := h.App.Pool.Exec(ctx,
		`UPDATE conversation_members SET last_read_at=now()
		 WHERE conversation_id=$1 AND user_id=$2`, convID, uid)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось отметить диалог прочитанным")
	}
	if tag.RowsAffected() == 0 {
		return httpx.Err(c, http.StatusForbidden, "нет доступа к диалогу")
	}
	return c.NoContent(http.StatusNoContent)
}

// upgrader — общий для всех WS-подключений; origin проверять не нужно,
// аутентификация уже выполнена мидлварой по ?token=.
var upgrader = websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}

// ServeWS — GET /ws: апгрейд соединения и регистрация в хабе.
func (h *H) ServeWS(c echo.Context) error {
	uid := httpx.UserID(c)
	conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err // Upgrade сам пишет ответ клиенту при ошибке
	}
	h.App.Hub.Register(uid, conn) // блокирует до закрытия соединения
	return nil
}
