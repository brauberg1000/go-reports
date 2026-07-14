package builders

import (
	"go-reports/internal/layout/figure"
	lmath "go-reports/internal/layout/math"
	"go-reports/internal/layout/tree"
)

type BodyBuilder struct {
	Tree         *tree.BodyTree
	HeaderFields map[string]figure.Field
	FieldData    []figure.Field
}

func (b *BodyBuilder) Build() []figure.Field {
	total := b.getTotalSize(*b.Tree)
	b.setWidth(b.Tree, total)
	b.setCoordinates(*b.Tree, 1)
	return b.FieldData
}

func (b *BodyBuilder) getTotalSize(bt tree.BodyTree) int {
	if len(bt.Nodes) == 0 {
		return 1
	}

	counts := map[string]int{}
	for _, node := range bt.Nodes {
		if _, ok := b.HeaderFields[node.FieldName]; !ok {
			continue
		}
		size := b.getTotalSize(tree.BodyTree{Nodes: node.Children})
		counts[node.FieldName] += size
	}

	if len(counts) == 0 {
		return 1
	}
	if len(counts) > 1 {
		values := make([]int, 0, len(counts))
		for _, value := range counts {
			values = append(values, value)
		}
		return lmath.LCM(values)
	}
	for _, value := range counts {
		return value
	}
	return 1
}

func (b *BodyBuilder) setWidth(bt *tree.BodyTree, externalSize int) {
	sizes := map[string]int{}
	multipliers := map[string]int{}

	for _, node := range bt.Nodes {
		if _, ok := b.HeaderFields[node.FieldName]; !ok {
			continue
		}
		childSize := b.getTotalSize(tree.BodyTree{Nodes: node.Children})
		sizes[node.FieldName] += childSize
		if sizes[node.FieldName] > 0 {
			multipliers[node.FieldName] = externalSize / sizes[node.FieldName]
		}
	}

	for _, node := range bt.Nodes {
		if _, ok := b.HeaderFields[node.FieldName]; !ok {
			continue
		}
		childSize := b.getTotalSize(tree.BodyTree{Nodes: node.Children})
		node.Width = multipliers[node.FieldName] * childSize
		b.setWidth(&tree.BodyTree{Nodes: node.Children}, node.Width)
	}
}

func (b *BodyBuilder) setCoordinates(bt tree.BodyTree, yPointer int) {
	yPointers := map[string]int{}

	for _, node := range bt.Nodes {
		if _, ok := b.HeaderFields[node.FieldName]; !ok {
			continue
		}
		if _, ok := yPointers[node.FieldName]; !ok {
			yPointers[node.FieldName] = yPointer
		}

		b.setCoordinates(tree.BodyTree{Nodes: node.Children}, yPointers[node.FieldName])
		start := yPointers[node.FieldName]
		end := yPointers[node.FieldName] + node.Width - 1
		x := b.HeaderFields[node.FieldName].LeftX()

		b.FieldData = append(b.FieldData, figure.Field{
			Left:    figure.Point{X: x, Y: start},
			Right:   figure.Point{X: x, Y: end},
			Content: node.Item,
		})

		yPointers[node.FieldName] += node.Width
	}
}
