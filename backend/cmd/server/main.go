package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"teenteched/backend/internal/app"
	"teenteched/backend/internal/config"
	"teenteched/backend/internal/db"
	"teenteched/backend/internal/handlers"
	"teenteched/backend/internal/httpx"
	"teenteched/backend/internal/seed"
	"teenteched/backend/internal/storage"
	"teenteched/backend/internal/ws"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("БД: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		log.Fatalf("миграции: %v", err)
	}

	store, err := storage.NewLocal(cfg.UploadDir)
	if err != nil {
		log.Fatalf("хранилище: %v", err)
	}

	if cfg.Seed {
		if err := seed.Run(ctx, pool, cfg.CredSecret, store); err != nil {
			log.Fatalf("сид: %v", err)
		}
	}

	a := &app.App{
		Pool:  pool,
		Cfg:   cfg,
		Hub:   ws.NewHub(cfg.RedisAddr),
		Store: store,
	}
	h := handlers.New(a)

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Recover())
	e.Use(middleware.Logger())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAuthorization},
		AllowMethods: []string{echo.GET, echo.POST, echo.PATCH, echo.PUT, echo.DELETE, echo.OPTIONS},
	}))

	e.GET("/healthz", func(c echo.Context) error { return c.String(200, "ok") })

	api := e.Group("/api")
	api.POST("/auth/login", h.Login)

	authMW := httpx.AuthMiddleware(cfg.JWTSecret)
	sec := api.Group("", authMW)

	// --- профиль и общее ---
	sec.GET("/auth/me", h.Me)
	sec.PATCH("/profile", h.UpdateProfile)
	sec.GET("/dashboard", h.Dashboard)
	sec.GET("/countries", h.ListCountries)
	sec.GET("/universities", h.ListUniversities)
	sec.GET("/contacts", h.ListContacts)

	// --- roadmap, этапы, задачи ---
	sec.GET("/roadmaps", h.ListRoadmaps)
	sec.GET("/roadmaps/:id", h.GetRoadmap)
	sec.PATCH("/stages/:id", h.UpdateStage)
	sec.GET("/tasks", h.ListTasks)
	sec.POST("/tasks", h.CreateTask)
	sec.PATCH("/tasks/:id", h.UpdateTask)
	sec.DELETE("/tasks/:id", h.DeleteTask)
	sec.POST("/tasks/:id/subtasks", h.CreateSubtask)
	sec.PATCH("/subtasks/:id", h.UpdateSubtask)
	sec.DELETE("/subtasks/:id", h.DeleteSubtask)

	// --- встречи ---
	sec.GET("/meetings", h.ListMeetings)
	sec.POST("/meetings", h.CreateMeeting)
	sec.PATCH("/meetings/:id", h.UpdateMeeting)
	sec.DELETE("/meetings/:id", h.DeleteMeeting)

	// --- вложения и учётные данные вузов ---
	sec.GET("/attachments", h.ListAttachments)
	sec.POST("/attachments", h.CreateAttachment)
	sec.GET("/attachments/:id/download", h.DownloadAttachment)
	sec.DELETE("/attachments/:id", h.DeleteAttachment)
	sec.GET("/credentials", h.ListCredentials)
	sec.POST("/credentials", h.CreateCredential)
	sec.PATCH("/credentials/:id", h.UpdateCredential)
	sec.DELETE("/credentials/:id", h.DeleteCredential)
	sec.GET("/credentials/:id/reveal", h.RevealCredential)

	// --- чаты ---
	sec.GET("/conversations", h.ListConversations)
	sec.POST("/conversations", h.CreateConversation)
	sec.GET("/conversations/:id/messages", h.ListMessages)
	sec.POST("/conversations/:id/messages", h.SendMessage)
	sec.POST("/conversations/:id/read", h.MarkRead)

	// --- уведомления ---
	sec.GET("/notifications", h.ListNotifications)
	sec.POST("/notifications/read-all", h.MarkAllNotificationsRead)

	// --- ментор ---
	sec.GET("/mentor/students", h.MentorStudents, httpx.RequireRoles(httpx.RoleMentor))

	// --- админ ---
	staff := sec.Group("", httpx.RequireRoles(httpx.RoleAdmin))
	staff.GET("/users", h.ListUsers)
	staff.POST("/users", h.CreateUser)
	staff.PATCH("/users/:id", h.UpdateUser)
	staff.POST("/users/:id/assign-mentor", h.AssignMentor)
	staff.GET("/templates", h.ListTemplates)
	staff.POST("/templates", h.CreateTemplate)
	staff.GET("/templates/:id", h.GetTemplate)
	staff.PATCH("/templates/:id", h.UpdateTemplate)
	staff.DELETE("/templates/:id", h.DeleteTemplate)
	staff.PUT("/templates/:id/structure", h.PutTemplateStructure)
	staff.POST("/templates/:id/assign", h.AssignTemplate)

	// --- realtime ---
	e.GET("/ws", h.ServeWS, authMW)

	// --- статика фронтенда (single-app деплой) ---
	// Отдаём собранный SPA с того же origin: конкретные /api/* и /ws матчятся
	// раньше catch-all, поэтому маршруты API не перехватываются.
	if cfg.StaticDir != "" {
		e.GET("/*", spaHandler(cfg.StaticDir))
		log.Printf("статика фронтенда: %s", cfg.StaticDir)
	}

	log.Printf("TeenTechEd backend на :%s", cfg.Port)
	if err := e.Start(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}

// spaHandler отдаёт собранный фронтенд: существующий файл — как есть,
// иначе index.html (маршрутизация на стороне Vue Router). Неизвестные
// /api и /ws пути возвращают JSON-404, а не HTML SPA.
func spaHandler(root string) echo.HandlerFunc {
	index := filepath.Join(root, "index.html")
	return func(c echo.Context) error {
		p := c.Request().URL.Path
		if strings.HasPrefix(p, "/api") || strings.HasPrefix(p, "/ws") {
			return echo.NewHTTPError(http.StatusNotFound, "не найдено")
		}
		full := filepath.Join(root, filepath.Clean("/"+p))
		if !strings.HasPrefix(full, filepath.Clean(root)) {
			return echo.NewHTTPError(http.StatusBadRequest, "недопустимый путь")
		}
		if fi, err := os.Stat(full); err == nil && !fi.IsDir() {
			return c.File(full)
		}
		return c.File(index)
	}
}
