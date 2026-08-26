package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New(fiber.Config{
		AppName: "API Students",

		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return fail(
				c,
				fiber.StatusInternalServerError,
				"terjadi kesalahan pada server",
			)
		},
	})

	api := app.Group("/api/v1")

	api.Get("/health", healthHandler)

	// Endpoint student.
	student := api.Group("/students")
	
	student.Get("/", listStudents)
	student.Get("/:id", getStudent)
	student.Post("/", createStudent)
	student.Put("/:id", replaceStudent)
	student.Patch("/:id", patchStudent)
	student.Delete("/:id", deleteStudent)

	// Endpoint yang tidak ditemukan.
	app.Use(func(c *fiber.Ctx) error {
		return fail(
			c,
			fiber.StatusNotFound,
			"endpoint tidak ditemukan",
		)
	})

	log.Println("Server berjalan di http://localhost:3000")

	log.Fatal(app.Listen(":3000"))
}