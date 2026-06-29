package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"student-report-service/internal/nodeapi"
	"student-report-service/internal/report"
)

type ReportHandler struct {
	client *nodeapi.Client
}

func NewReportHandler(client *nodeapi.Client) *ReportHandler {
	return &ReportHandler{client: client}
}

// StudentReport handles GET /api/v1/students/{id}/report. It fetches the
// student from the Node.js backend and streams back a generated PDF.
func (h *ReportHandler) StudentReport(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "student id is required")
		return
	}

	student, err := h.client.GetStudent(r.Context(), id)
	if err != nil {
		var notFound *nodeapi.NotFoundError
		if errors.As(err, &notFound) {
			writeJSONError(w, http.StatusNotFound, "Student not found")
			return
		}
		log.Printf("fetch student %s: %v", id, err)
		writeJSONError(w, http.StatusBadGateway, "Unable to fetch student data from backend")
		return
	}

	pdfBytes, err := report.GenerateStudentPDF(student)
	if err != nil {
		log.Printf("generate pdf for student %s: %v", id, err)
		writeJSONError(w, http.StatusInternalServerError, "Unable to generate report")
		return
	}

	filename := fmt.Sprintf("student-report-%s.pdf", id)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.WriteHeader(http.StatusOK)
	w.Write(pdfBytes)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"error":%q}`, message)
}
