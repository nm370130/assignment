// Package report turns student data fetched from the Node.js backend
// into a downloadable PDF report.
package report

import (
	"bytes"
	"fmt"
	"time"

	"github.com/go-pdf/fpdf"

	"student-report-service/internal/nodeapi"
)

// GenerateStudentPDF builds a one-page PDF report for the given student.
func GenerateStudentPDF(s *nodeapi.Student) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetTitle(fmt.Sprintf("Student Report - %s", s.Name), false)
	pdf.AddPage()

	pdf.SetFont("Helvetica", "B", 18)
	pdf.CellFormat(0, 10, "Student Report", "", 1, "C", false, 0, "")

	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(110, 110, 110)
	pdf.CellFormat(0, 6, "Generated on "+time.Now().Format("02 Jan 2006 15:04"), "", 1, "C", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(6)

	section := func(title string) {
		pdf.SetFont("Helvetica", "B", 12)
		pdf.SetFillColor(235, 235, 235)
		pdf.CellFormat(0, 8, "  "+title, "", 1, "L", true, 0, "")
		pdf.Ln(2)
	}

	row := func(label, value string) {
		if value == "" {
			value = "-"
		}
		pdf.SetFont("Helvetica", "B", 11)
		pdf.CellFormat(55, 7, label, "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 11)
		pdf.MultiCell(0, 7, value, "", "L", false)
	}

	section("Basic Information")
	row("Student ID", fmt.Sprintf("%d", s.ID))
	row("Name", s.Name)
	row("Email", s.Email)
	row("Gender", s.Gender)
	row("Date of Birth", formatDate(s.DOB))
	row("Phone", s.Phone)
	row("System Access", yesNo(s.SystemAccess))
	pdf.Ln(4)

	section("Academic Information")
	row("Class", s.Class)
	row("Section", s.Section)
	row("Roll No.", fmt.Sprintf("%d", s.Roll))
	row("Admission Date", formatDate(s.AdmissionDate))
	row("Class Teacher", s.ReporterName)
	pdf.Ln(4)

	section("Parent / Guardian Information")
	row("Father's Name", s.FatherName)
	row("Father's Phone", s.FatherPhone)
	row("Mother's Name", s.MotherName)
	row("Mother's Phone", s.MotherPhone)
	row("Guardian's Name", s.GuardianName)
	row("Guardian's Phone", s.GuardianPhone)
	row("Relation of Guardian", s.RelationOfGuardian)
	pdf.Ln(4)

	section("Address")
	row("Current Address", s.CurrentAddress)
	row("Permanent Address", s.PermanentAddress)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("generate pdf: %w", err)
	}
	return buf.Bytes(), nil
}

func yesNo(b bool) string {
	if b {
		return "Yes"
	}
	return "No"
}

// formatDate renders backend timestamps (RFC3339 or plain date) as
// "02 Jan 2006", falling back to the raw value if it can't be parsed.
func formatDate(raw string) string {
	if raw == "" {
		return ""
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.Format("02 Jan 2006")
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		return t.Format("02 Jan 2006")
	}
	return raw
}
