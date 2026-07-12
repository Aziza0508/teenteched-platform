package handlers

// Справочники: страны и университеты. Доступны любому авторизованному пользователю.

import (
	"fmt"
	"net/http"
	"strconv"

	"teenteched/backend/internal/httpx"

	"github.com/labstack/echo/v4"
)

// CountryDTO — контракт Country из types.ts (id — строка, хотя в БД SERIAL).
type CountryDTO struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	FlagEmoji string `json:"flagEmoji"`
	FlagURL   string `json:"flagUrl"`
}

// UniversityDTO — контракт University из types.ts.
type UniversityDTO struct {
	ID           string `json:"id"`
	CountryID    string `json:"countryId"`
	Name         string `json:"name"`
	City         string `json:"city"`
	Description  string `json:"description"`
	Website      string `json:"website"`
	WorldRanking *int   `json:"worldRanking"`
	TuitionRange string `json:"tuitionRange"`
	HasGrants    bool   `json:"hasGrants"`
}

// ListCountries — GET /api/countries.
func (h *H) ListCountries(c echo.Context) error {
	ctx := c.Request().Context()

	rows, err := h.App.Pool.Query(ctx,
		`SELECT id::text, code, name, flag_emoji, flag_url FROM countries ORDER BY name`)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить список стран")
	}
	defer rows.Close()

	out := make([]CountryDTO, 0)
	for rows.Next() {
		var d CountryDTO
		if err := rows.Scan(&d.ID, &d.Code, &d.Name, &d.FlagEmoji, &d.FlagURL); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать данные страны")
		}
		out = append(out, d)
	}
	if rows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить список стран")
	}
	return c.JSON(http.StatusOK, out)
}

// ListUniversities — GET /api/universities?countryId=&q=&grants=true.
func (h *H) ListUniversities(c echo.Context) error {
	ctx := c.Request().Context()

	query := `SELECT id, country_id::text, name, city, description, website,
		world_ranking, tuition_range, has_grants
		FROM universities WHERE 1=1`
	args := make([]any, 0, 2)

	if v := c.QueryParam("countryId"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil {
			return httpx.Err(c, http.StatusBadRequest, "некорректный идентификатор страны")
		}
		args = append(args, id)
		query += fmt.Sprintf(" AND country_id = $%d", len(args))
	}
	if v := c.QueryParam("q"); v != "" {
		args = append(args, "%"+v+"%")
		query += fmt.Sprintf(" AND (name ILIKE $%d OR city ILIKE $%d)", len(args), len(args))
	}
	if c.QueryParam("grants") == "true" {
		query += " AND has_grants"
	}
	query += " ORDER BY world_ranking NULLS LAST, name"

	rows, err := h.App.Pool.Query(ctx, query, args...)
	if err != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить список университетов")
	}
	defer rows.Close()

	out := make([]UniversityDTO, 0)
	for rows.Next() {
		var d UniversityDTO
		if err := rows.Scan(&d.ID, &d.CountryID, &d.Name, &d.City, &d.Description,
			&d.Website, &d.WorldRanking, &d.TuitionRange, &d.HasGrants); err != nil {
			return httpx.Err(c, http.StatusInternalServerError, "не удалось прочитать данные университета")
		}
		out = append(out, d)
	}
	if rows.Err() != nil {
		return httpx.Err(c, http.StatusInternalServerError, "не удалось загрузить список университетов")
	}
	return c.JSON(http.StatusOK, out)
}
