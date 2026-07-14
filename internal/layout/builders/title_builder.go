package builders

import "go-reports/internal/layout/figure"

type TitleBuilder struct {
	Title        string
	HeaderFields map[string]figure.Field
}

func (b TitleBuilder) Build() []figure.Field {
	if len(b.HeaderFields) == 0 {
		return []figure.Field{}
	}

	minX := 1<<31 - 1
	maxX := 0
	for _, field := range b.HeaderFields {
		if field.LeftX() < minX {
			minX = field.LeftX()
		}
		if field.RightX() > maxX {
			maxX = field.RightX()
		}
	}

	return []figure.Field{
		{
			Left:    figure.Point{X: minX, Y: 1},
			Right:   figure.Point{X: maxX, Y: 1},
			Content: b.Title,
		},
	}
}
