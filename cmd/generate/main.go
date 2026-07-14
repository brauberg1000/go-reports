package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"go-reports/internal/examples"
	"go-reports/internal/render"
)

func main() {
	reportType := flag.String("type", "project_registry", "report type: project_registry|income_and_expenses|tasks_and_problems|tasks_tree_body|employees")
	format := flag.String("format", "xlsx", "output format: xlsx|pdf")
	out := flag.String("out", "", "output file path (optional)")
	flag.Parse()

	payload, err := examples.BuildPayload(*reportType, *format)
	if err != nil {
		log.Fatalf("build payload: %v", err)
	}

	result, err := render.Render(payload)
	if err != nil {
		log.Fatalf("render report: %v", err)
	}

	outputPath := *out
	if outputPath == "" {
		outputPath = fmt.Sprintf("%s.%s", payload.ReportType, result.Ext)
	}
	outputPath = filepath.Clean(outputPath)

	if err := os.WriteFile(outputPath, result.Content, 0o644); err != nil {
		log.Fatalf("write file: %v", err)
	}

	log.Printf("report generated: %s", outputPath)
}
