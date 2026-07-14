package builders

import (
	"go-reports/internal/layout/tree"
	"go-reports/internal/report"
	"testing"
)

func TestHeaderAndBodyBuilders(t *testing.T) {
	structure := map[string]report.StructureItem{
		"employee_full_name": {},
		"executor_count":     {},
		"done_count":         {ParentFieldName: ptr("executor_count")},
		"todo_count":         {ParentFieldName: ptr("executor_count")},
	}
	headerData := map[string]string{
		"employee_full_name": "ФИО",
		"done_count":         "Завершено",
		"todo_count":         "Не начато",
	}
	header := HeaderBuilder{HeaderData: headerData, Structure: structure}.Build()
	if len(header.Fields) == 0 {
		t.Fatalf("header must not be empty")
	}

	body := tree.BodyTree{
		Nodes: []*tree.BodyNode{
			{FieldName: "employee_full_name", Item: "Иванов"},
			{FieldName: "done_count", Item: "5"},
			{FieldName: "todo_count", Item: "2"},
		},
	}
	fields := (&BodyBuilder{
		Tree:         &body,
		HeaderFields: header.Fields,
	}).Build()
	if len(fields) == 0 {
		t.Fatalf("body fields must not be empty")
	}
}

func ptr(value string) *string {
	return &value
}
