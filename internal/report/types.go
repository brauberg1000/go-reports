package report

import "go-reports/internal/layout/tree"

type StructureItem struct {
	ParentFieldName *string `json:"parent_field_name"`
}

type RenderPayload struct {
	ReportType string                   `json:"report_type"`
	Format     string                   `json:"format"`
	Title      string                   `json:"title"`
	HeaderData map[string]string        `json:"header_data"`
	Structure  map[string]StructureItem `json:"structure"`
	Rows       []tree.BodyTree          `json:"rows"`
}
