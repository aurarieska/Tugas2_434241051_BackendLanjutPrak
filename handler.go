package main

import (
	"sort"
	"strconv"
	"strings"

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

// nimAlreadyUsed mengecek apakah NIM sudah digunakan
// oleh student lain.
func nimAlreadyUsed(nim string, currentID int) bool {
	for _, student := range students {
		if student.ID == currentID {
			continue
		}

		if strings.EqualFold(student.NIM, nim) {
			return true
		}
	}

	return false
}

// listStudents menampilkan daftar mahasiswa dengan pagination,
// search nama/NIM, filter is_active, dan sorting.
func listStudents(c *fiber.Ctx) error {
	q := parseListQuery(c)

	// filtered digunakan agar data asli students tidak diubah.
	filtered := make([]Student, 0)

	for _, student := range students {

		// Search berdasarkan nama atau NIM.
		// Search tidak membedakan huruf besar dan kecil.
		if q.Search != "" {
			search := strings.ToLower(strings.TrimSpace(q.Search))
			name := strings.ToLower(student.Name)
			nim := strings.ToLower(student.NIM)

			if !strings.Contains(name, search) &&
				!strings.Contains(nim, search) {
				continue
			}
		}

		// Filter berdasarkan status aktif.
		if q.IsActive != nil &&
			student.IsActive != *q.IsActive {
			continue
		}

		filtered = append(filtered, student)
	}

	// Sorting dilakukan setelah search dan filter,
	// tetapi sebelum pagination.
	sort.SliceStable(filtered, func(i, j int) bool {
		var less bool

		switch q.Sort {
		case "nim":
			less = filtered[i].NIM < filtered[j].NIM

		case "name":
			less = strings.ToLower(filtered[i].Name) <
				strings.ToLower(filtered[j].Name)

		case "grade":
			less = filtered[i].Grade < filtered[j].Grade

		case "is_active":
			less = !filtered[i].IsActive &&
				filtered[j].IsActive

		default:
			less = filtered[i].ID < filtered[j].ID
		}

		if q.Order == "desc" {
			return !less
		}

		return less
	})

	// Total dihitung setelah search dan filter.
	total := len(filtered)

	totalPages := 0

	if total > 0 {
		totalPages = (total + q.Limit - 1) / q.Limit
	}

	start := (q.Page - 1) * q.Limit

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

	result := filtered[start:end]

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

// createStudent membuat student baru.
func createStudent(c *fiber.Ctx) error {
	var req CreateStudentRequest

	// Membaca JSON request body.
	if err := c.BodyParser(&req); err != nil {
		return fail(
			c,
			fiber.StatusBadRequest,
			"body harus berupa JSON yang valid",
		)
	}

	// Bersihkan spasi pada string.
	req.NIM = strings.TrimSpace(req.NIM)
	req.Name = strings.TrimSpace(req.Name)

	errors := map[string]string{}

	// Validasi NIM.
	if req.NIM == "" {
		errors["nim"] = "wajib diisi"
	}

	// Validasi nama.
	if req.Name == "" {
		errors["name"] = "wajib diisi"
	}

	// Validasi grade.
	if req.Grade < 0 || req.Grade > 100 {
		errors["grade"] = "harus berada di antara 0 dan 100"
	}

	// Cek NIM agar tidak boleh duplikat.
	for _, student := range students {
		if strings.EqualFold(student.NIM, req.NIM) {
			errors["nim"] = "sudah digunakan"
			break
		}
	}

	if len(errors) > 0 {
		return failValidation(c, errors)
	}

	// Membuat student baru.
	newStudent := Student{
		ID:       nextID,
		NIM:      req.NIM,
		Name:     req.Name,
		Grade:    req.Grade,
		IsActive: req.IsActive,
	}

	students = append(students, newStudent)

	nextID++

	location := "/api/v1/students/" + strconv.Itoa(newStudent.ID)

	return created(
		c,
		"student berhasil dibuat",
		newStudent,
		location,
	)
}

// replaceStudent mengganti seluruh data student berdasarkan ID.
func replaceStudent(c *fiber.Ctx) error {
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

	var req ReplaceStudentRequest

	if err := c.BodyParser(&req); err != nil {
		return fail(
			c,
			fiber.StatusBadRequest,
			"body harus berupa JSON yang valid",
		)
	}

	req.NIM = strings.TrimSpace(req.NIM)
	req.Name = strings.TrimSpace(req.Name)

	errors := map[string]string{}

	// Semua field wajib untuk PUT.
	if req.NIM == "" {
		errors["nim"] = "wajib diisi pada PUT"
	}

	if req.Name == "" {
		errors["name"] = "wajib diisi pada PUT"
	}

	if req.Grade < 0 || req.Grade > 100 {
		errors["grade"] = "harus berada di antara 0 dan 100"
	}

	// NIM tidak boleh dimiliki student lain.
	if req.NIM != "" && nimAlreadyUsed(req.NIM, id) {
		errors["nim"] = "sudah digunakan student lain"
	}

	if len(errors) > 0 {
		return failValidation(c, errors)
	}

	// PUT mengganti seluruh isi.
	//
	// ID tidak diganti karena ID merupakan identitas
	// resource yang berasal dari URL.
	students[index] = Student{
		ID:       id,
		NIM:      req.NIM,
		Name:     req.Name,
		Grade:    req.Grade,
		IsActive: req.IsActive,
	}

	return ok(
		c,
		"student berhasil diganti seluruhnya",
		students[index],
	)
}

// patchStudent mengubah sebagian data student berdasarkan ID.
func patchStudent(c *fiber.Ctx) error {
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

	var req PatchStudentRequest

	if err := c.BodyParser(&req); err != nil {
		return fail(
			c,
			fiber.StatusBadRequest,
			"body harus berupa JSON yang valid",
		)
	}

	// Tidak boleh PATCH tanpa field.
	if req.NIM == nil &&
		req.Name == nil &&
		req.Grade == nil &&
		req.IsActive == nil {
		return fail(
			c,
			fiber.StatusBadRequest,
			"tidak ada field yang diubah",
		)
	}

	errors := map[string]string{}

	// Validasi NIM jika dikirim.
	if req.NIM != nil {
		trimmedNIM := strings.TrimSpace(*req.NIM)

		if trimmedNIM == "" {
			errors["nim"] = "tidak boleh kosong"
		} else if nimAlreadyUsed(trimmedNIM, id) {
			errors["nim"] = "sudah digunakan student lain"
		} else {
			*req.NIM = trimmedNIM
		}
	}

	// Validasi name jika dikirim.
	if req.Name != nil {
		trimmedName := strings.TrimSpace(*req.Name)

		if trimmedName == "" {
			errors["name"] = "tidak boleh kosong"
		} else {
			*req.Name = trimmedName
		}
	}

	// Validasi grade jika dikirim.
	if req.Grade != nil {
		if *req.Grade < 0 || *req.Grade > 100 {
			errors["grade"] = "harus berada di antara 0 dan 100"
		}
	}

	if len(errors) > 0 {
		return failValidation(c, errors)
	}

	// Hanya field yang dikirim yang diubah.
	if req.NIM != nil {
		students[index].NIM = *req.NIM
	}

	if req.Name != nil {
		students[index].Name = *req.Name
	}

	if req.Grade != nil {
		students[index].Grade = *req.Grade
	}

	if req.IsActive != nil {
		students[index].IsActive = *req.IsActive
	}

	return ok(
		c,
		"student berhasil diperbarui sebagian",
		students[index],
	)
}

// healthHandler digunakan untuk memastikan server berjalan.
func healthHandler(c *fiber.Ctx) error {
	return ok(c, "server berjalan", fiber.Map{
		"status": "ok",
	})
}