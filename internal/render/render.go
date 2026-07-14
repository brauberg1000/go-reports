package render

import (
	"bytes"
	"fmt"
	"go-reports/internal/layout/builders"
	"go-reports/internal/layout/figure"
	"go-reports/internal/layout/tree"
	"go-reports/internal/report"
	"strings"

	"github.com/jung-kurt/gofpdf"
	"github.com/xuri/excelize/v2"
)

type RenderedReport struct {
	Content  []byte
	MimeType string
	Ext      string
}

func Render(payload report.RenderPayload) (RenderedReport, error) {
	header := builders.HeaderBuilder{HeaderData: payload.HeaderData, Structure: payload.Structure}.Build()
	titleFields := builders.TitleBuilder{Title: payload.Title, HeaderFields: header.Fields}.Build()
	bodyRows := buildBodyRows(payload.Rows, header.Fields)

	switch strings.ToLower(payload.Format) {
	case "xlsx":
		data, err := buildXLSX(payload.Title, titleFields, header.Fields, bodyRows)
		if err != nil {
			return RenderedReport{}, err
		}
		return RenderedReport{Content: data, MimeType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", Ext: "xlsx"}, nil
	case "pdf":
		data, err := buildPDF(payload.Title, titleFields, header.Fields, bodyRows)
		if err != nil {
			return RenderedReport{}, err
		}
		return RenderedReport{Content: data, MimeType: "application/pdf", Ext: "pdf"}, nil
	default:
		return RenderedReport{}, fmt.Errorf("unsupported format: %s", payload.Format)
	}
}

func buildBodyRows(rows []tree.BodyTree, headerFields map[string]figure.Field) [][]figure.Field {
	out := make([][]figure.Field, 0, len(rows))
	for _, row := range rows {
		builder := builders.BodyBuilder{
			Tree:         &row,
			HeaderFields: headerFields,
		}
		out = append(out, builder.Build())
	}
	return out
}

func buildXLSX(title string, titleFields []figure.Field, headerFields map[string]figure.Field, bodyRows [][]figure.Field) ([]byte, error) {
	f := excelize.NewFile()
	sheet := "Report"
	f.SetSheetName("Sheet1", sheet)
	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
	})
	bodyStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
	})

	allHeader := flattenMapFields(headerFields)
	pointer := 1
	pointer, err := printBlock(f, sheet, titleFields, pointer, 0)
	if err != nil {
		return nil, err
	}
	pointer, err = printBlock(f, sheet, allHeader, pointer, 0)
	if err != nil {
		return nil, err
	}
	for _, row := range bodyRows {
		pointer, err = printBlock(f, sheet, row, pointer, 0)
		if err != nil {
			return nil, err
		}
	}

	lastCol := maxRightX(append(append([]figure.Field{}, titleFields...), allHeader...))
	for i := 1; i <= lastCol; i++ {
		col, _ := excelize.ColumnNumberToName(i)
		_ = f.SetColWidth(sheet, col, col, 22)
	}
	f.SetRowHeight(sheet, 1, 24)

	if len(titleFields) > 0 {
		start, _ := excelize.CoordinatesToCellName(titleFields[0].LeftX(), titleFields[0].BottomY())
		end, _ := excelize.CoordinatesToCellName(titleFields[0].RightX(), titleFields[0].TopY())
		_ = f.SetCellStyle(sheet, start, end, titleStyle)
	}
	if len(allHeader) > 0 {
		hs := blockStartRow(allHeader, 1+blockHeight(titleFields))
		he := hs + blockHeight(allHeader) - 1
		start, _ := excelize.CoordinatesToCellName(1, hs)
		end, _ := excelize.CoordinatesToCellName(lastCol, he)
		_ = f.SetCellStyle(sheet, start, end, headerStyle)
	}
	if len(bodyRows) > 0 {
		bodyStart := 1 + blockHeight(titleFields) + blockHeight(allHeader)
		bodyEnd := bodyStart
		for _, row := range bodyRows {
			bodyEnd += blockHeight(row)
		}
		start, _ := excelize.CoordinatesToCellName(1, bodyStart)
		end, _ := excelize.CoordinatesToCellName(lastCol, bodyEnd-1)
		_ = f.SetCellStyle(sheet, start, end, bodyStyle)
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func setCellRange(f *excelize.File, sheet string, field figure.Field) error {
	start, _ := excelize.CoordinatesToCellName(field.Left.X, field.Left.Y)
	end, _ := excelize.CoordinatesToCellName(field.Right.X, field.Right.Y)
	if err := f.SetCellValue(sheet, start, field.Content); err != nil {
		return err
	}
	if start != end {
		if err := f.MergeCell(sheet, start, end); err != nil {
			return err
		}
	}
	return nil
}

func buildPDF(title string, titleFields []figure.Field, headerFields map[string]figure.Field, bodyRows [][]figure.Field) ([]byte, error) {
	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(277, 10, title, "", 1, "C", false, 0, "")
	pdf.Ln(2)

	columns := orderedLeafHeaderFields(headerFields)
	if len(columns) == 0 {
		columns = orderedHeaderFields(headerFields)
	}
	colWidth := 277.0 / float64(len(columns))
	pdf.SetFont("Arial", "B", 10)
	for _, field := range columns {
		pdf.CellFormat(colWidth, 8, field.Content, "1", 0, "C", false, 0, "")
	}
	pdf.Ln(-1)

	pdf.SetFont("Arial", "", 9)
	for _, row := range bodyRows {
		rowValues := bodyValuesByColumn(row)
		for _, col := range columns {
			pdf.CellFormat(colWidth, 7, rowValues[col.Left.X], "1", 0, "L", false, 0, "")
		}
		pdf.Ln(-1)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func printBlock(f *excelize.File, sheet string, fields []figure.Field, pointer int, gap int) (int, error) {
	for _, field := range fields {
		shifted := field
		shifted.Left.Y = pointer + field.Left.Y - 1
		shifted.Right.Y = pointer + field.Right.Y - 1
		if err := setCellRange(f, sheet, shifted); err != nil {
			return pointer, err
		}
	}
	return pointer + blockHeight(fields) + gap, nil
}

func blockHeight(fields []figure.Field) int {
	maxY := 1
	for _, field := range fields {
		if field.TopY() > maxY {
			maxY = field.TopY()
		}
	}
	return maxY
}

func maxRightX(fields []figure.Field) int {
	maxX := 1
	for _, field := range fields {
		if field.RightX() > maxX {
			maxX = field.RightX()
		}
	}
	return maxX
}

func flattenMapFields(in map[string]figure.Field) []figure.Field {
	out := make([]figure.Field, 0, len(in))
	for _, field := range in {
		out = append(out, field)
	}
	return out
}

func orderedHeaderFields(in map[string]figure.Field) []figure.Field {
	fields := flattenMapFields(in)
	for i := 0; i < len(fields); i++ {
		for j := i + 1; j < len(fields); j++ {
			if fields[i].Left.X > fields[j].Left.X {
				fields[i], fields[j] = fields[j], fields[i]
			}
		}
	}
	return fields
}

func orderedLeafHeaderFields(in map[string]figure.Field) []figure.Field {
	fields := []figure.Field{}
	for _, field := range in {
		// Листовые колонки в текущей модели имеют ширину в одну колонку.
		if field.Left.X == field.Right.X {
			fields = append(fields, field)
		}
	}
	for i := 0; i < len(fields); i++ {
		for j := i + 1; j < len(fields); j++ {
			if fields[i].Left.X > fields[j].Left.X {
				fields[i], fields[j] = fields[j], fields[i]
			}
		}
	}
	return fields
}

func bodyValuesByColumn(fields []figure.Field) map[int]string {
	values := map[int]string{}
	for _, field := range fields {
		values[field.Left.X] = field.Content
	}
	return values
}

func blockStartRow(_ []figure.Field, pointer int) int {
	return pointer
}
