package usecase

import (
	"fmt"
	"go-reports/internal/report"
)

var supportedTypes = map[string]struct{}{
	"project_registry":    {},
	"income_and_expenses": {},
	"tasks_and_problems":  {},
	"tasks_tree_body":     {},
	"employees":           {},
}

func ValidatePayload(payload report.RenderPayload) error {
	if _, ok := supportedTypes[payload.ReportType]; !ok {
		return fmt.Errorf("unsupported report type: %s", payload.ReportType)
	}
	if payload.Title == "" {
		return fmt.Errorf("title is required")
	}
	if payload.Format != "xlsx" && payload.Format != "pdf" {
		return fmt.Errorf("format must be xlsx or pdf")
	}
	return nil
}
