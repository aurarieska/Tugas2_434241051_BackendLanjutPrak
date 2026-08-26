package main

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// ok mengirim response berhasil.
func ok(c *fiber.Ctx, message string, data any) error {
	return c.Status(fiber.StatusOK).JSON(WebResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// okList mengirim response berhasil untuk endpoint daftar.
func okList(c *fiber.Ctx, message string, data any, meta *Meta) error {
	return c.Status(fiber.StatusOK).JSON(WebResponse{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

// created mengirim response 201 Created
// sekaligus memberikan lokasi resource baru.
func created(
	c *fiber.Ctx,
	message string,
	data any,
	location string,
) error {
	c.Set("Location", location)

	return c.Status(fiber.StatusCreated).JSON(WebResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// fail mengirim response gagal.
func fail(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(WebResponse{
		Success: false,
		Message: message,
	})
}

// failValidation mengirim response ketika validasi gagal.
func failValidation(
	c *fiber.Ctx,
	errors map[string]string,
) error {
	return c.Status(fiber.StatusUnprocessableEntity).JSON(WebResponse{
		Success: false,
		Message: "validasi gagal",
		Errors:  errors,
	})
}

// paramID membaca ID dari URL.
func paramID(c *fiber.Ctx) (int, bool) {
	id, err := strconv.Atoi(c.Params("id"))

	if err != nil || id < 1 {
		return 0, false
	}

	return id, true
}

// allowedSort berisi field yang diperbolehkan untuk sorting.
var allowedSort = map[string]bool{
	"id":        true,
	"nim":       true,
	"name":      true,
	"grade":     true,
	"is_active": true,
}

// parseListQuery membaca parameter GET list student.
func parseListQuery(c *fiber.Ctx) ListQuery {
	q := ListQuery{
		Page:   c.QueryInt("page", 1),
		Limit:  c.QueryInt("limit", 10),
		Search: c.Query("search"),
		Sort:   c.Query("sort", "id"),
		Order:  strings.ToLower(c.Query("order", "asc")),
	}

	// page tidak boleh kurang dari 1.
	if q.Page < 1 {
		q.Page = 1
	}

	// limit harus minimal 1.
	if q.Limit < 1 {
		q.Limit = 10
	}

	// Batas maksimum adalah 100.
	if q.Limit > 100 {
		q.Limit = 100
	}

	// Filter is_active hanya digunakan jika query dikirim
	// dengan nilai true atau false.
	if value := strings.ToLower(strings.TrimSpace(c.Query("is_active"))); value != "" {
		if value == "true" {
			active := true
			q.IsActive = &active
		} else if value == "false" {
			active := false
			q.IsActive = &active
		}
	}

	// Jika field sorting tidak ada di whitelist,
	// gunakan id sebagai default.
	if !allowedSort[q.Sort] {
		q.Sort = "id"
	}

	// Hanya asc dan desc yang diperbolehkan.
	if q.Order != "desc" {
		q.Order = "asc"
	}

	return q
}