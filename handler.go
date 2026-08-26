package main

import (
	"github.com/gofiber/fiber/v2"
)

var students = []Student{
	{
		ID:       1,
		NIM:      "231001",
		Name:     "Andi",
		Grade:    85,
		IsActive: true,
	},
	{
		ID:       2,
		NIM:      "231002",
		Name:     "Budi",
		Grade:    78,
		IsActive: true,
	},
	{
		ID:       3,
		NIM:      "231003",
		Name:     "Citra",
		Grade:    92,
		IsActive: true,
	},
	{
		ID:       4,
		NIM:      "231004",
		Name:     "Dina",
		Grade:    70,
		IsActive: false,
	},
	{
		ID:       5,
		NIM:      "231005",
		Name:     "Eko",
		Grade:    88,
		IsActive: true,
	},
}

var nextID = 6

// findStudentIndex mencari posisi student berdasarkan ID.
func findStudentIndex(id int) int {
	for i := range students {
		if students[i].ID == id {
			return i
		}
	}

	return -1
}

// listStudents menampilkan daftar mahasiswa dengan pagination.
func listStudents(c *fiber.Ctx) error {
	q := parseListQuery(c)

	total := len(students)

	totalPages := 0
	if total > 0 {
		totalPages = (total + q.Limit - 1) / q.Limit
	}

	start := (q.Page - 1) * q.Limit

	// Jika halaman melebihi jumlah data,
	// kembalikan data kosong.
	if start >= total {
		return okList(
			c,
			"daftar student berhasil diambil",
			[]Student{},
			&Meta{
				Page:       q.Page,
				Limit:      q.Limit,
				Total:      total,
				TotalPages: totalPages,
			},
		)
	}

	end := start + q.Limit

	if end > total {
		end = total
	}

	result := students[start:end]

	return okList(
		c,
		"daftar student berhasil diambil",
		result,
		&Meta{
			Page:       q.Page,
			Limit:      q.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	)
}

// getStudent menampilkan satu mahasiswa berdasarkan ID.
func getStudent(c *fiber.Ctx) error {
	id, valid := paramID(c)

	if !valid {
		return fail(
			c,
			fiber.StatusBadRequest,
			"id harus berupa angka positif",
		)
	}

	index := findStudentIndex(id)

	if index == -1 {
		return fail(
			c,
			fiber.StatusNotFound,
			"student tidak ditemukan",
		)
	}

	return ok(
		c,
		"student ditemukan",
		students[index],
	)
}

// healthHandler digunakan untuk memastikan server berjalan.
func healthHandler(c *fiber.Ctx) error {
	return ok(c, "server berjalan", fiber.Map{
		"status": "ok",
	})
}