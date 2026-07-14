package builders

import (
	"go-reports/internal/layout/figure"
	lmath "go-reports/internal/layout/math"
	"go-reports/internal/report"
)

type structureNode struct {
	name     string
	parent   *structureNode
	children []*structureNode
}

type HeaderBuilder struct {
	HeaderData map[string]string
	Structure  map[string]report.StructureItem
}

type HeaderBuildResult struct {
	Fields  map[string]figure.Field
	Columns []string
}

func (b HeaderBuilder) Build() HeaderBuildResult {
	trees := b.dataTrees()
	height := b.height()
	rootDepths := b.rootDepths()

	fields := map[string]figure.Field{}
	xPointer := 1
	for _, root := range trees {
		xPointer = b.walkHeader(root, xPointer, 1, height, rootDepths, fields)
	}

	return HeaderBuildResult{
		Fields:  fields,
		Columns: b.selectedColumns(),
	}
}

func (b HeaderBuilder) walkHeader(node *structureNode, xPointer, yPointer, totalHeight int, rootDepths map[string]int, fields map[string]figure.Field) int {
	leavesCount := leafCount(node)
	endX := xPointer + leavesCount - 1
	root := node
	for root.parent != nil {
		root = root.parent
	}
	rootDepth := rootDepths[root.name]

	var endY int
	if len(node.children) == 0 {
		depth := depth(node)
		endY = yPointer + ((totalHeight / rootDepth) * (rootDepth - depth)) - 1
	} else {
		endY = yPointer + (totalHeight / rootDepth) - 1
	}

	content := node.name
	if value, ok := b.HeaderData[node.name]; ok {
		content = value
	}
	fields[node.name] = figure.Field{
		Left:    figure.Point{X: xPointer, Y: yPointer},
		Right:   figure.Point{X: endX, Y: endY},
		Content: content,
	}

	childX := xPointer
	for _, child := range node.children {
		b.walkHeader(child, childX, endY+1, totalHeight, rootDepths, fields)
		childX += leafCount(child)
	}

	return xPointer + leavesCount
}

func (b HeaderBuilder) selectedColumns() []string {
	columns := make([]string, 0, len(b.HeaderData))
	for key := range b.HeaderData {
		columns = append(columns, key)
	}
	return columns
}

func (b HeaderBuilder) selectedColumnsWithParents() map[string]bool {
	allowedLeaves := b.filterExistingLeafColumns()
	selected := map[string]bool{}
	for _, root := range b.structureTrees() {
		markSelectedWithParents(root, allowedLeaves, selected)
	}
	return selected
}

func markSelectedWithParents(node *structureNode, allowedLeaves map[string]bool, selected map[string]bool) bool {
	if len(node.children) == 0 {
		if allowedLeaves[node.name] {
			selected[node.name] = true
			return true
		}
		return false
	}

	hasChild := false
	for _, child := range node.children {
		if markSelectedWithParents(child, allowedLeaves, selected) {
			hasChild = true
		}
	}
	if hasChild {
		selected[node.name] = true
	}
	return hasChild
}

func (b HeaderBuilder) filterExistingLeafColumns() map[string]bool {
	selected := map[string]bool{}
	for key := range b.HeaderData {
		selected[key] = true
	}
	result := map[string]bool{}
	for _, root := range b.structureTrees() {
		collectLeafIfSelected(root, selected, result)
	}
	return result
}

func collectLeafIfSelected(node *structureNode, selected, result map[string]bool) {
	if len(node.children) == 0 {
		if selected[node.name] {
			result[node.name] = true
		}
		return
	}
	for _, child := range node.children {
		collectLeafIfSelected(child, selected, result)
	}
}

func (b HeaderBuilder) dataTrees() []*structureNode {
	selected := b.selectedColumnsWithParents()
	filtered := make(map[string]report.StructureItem)
	for key, item := range b.Structure {
		if selected[key] {
			filtered[key] = item
		}
	}
	return buildTrees(filtered)
}

func (b HeaderBuilder) rootDepths() map[string]int {
	result := map[string]int{}
	for _, root := range b.dataTrees() {
		result[root.name] = maxDepth(root)
	}
	return result
}

func (b HeaderBuilder) height() int {
	depths := []int{}
	for _, root := range b.dataTrees() {
		collectLeafDepths(root, &depths)
	}
	return lmath.LCM(depths)
}

func collectLeafDepths(node *structureNode, out *[]int) {
	if len(node.children) == 0 {
		*out = append(*out, depth(node)+1)
		return
	}
	for _, child := range node.children {
		collectLeafDepths(child, out)
	}
}

func buildTrees(structure map[string]report.StructureItem) []*structureNode {
	nodeMap := map[string]*structureNode{}
	for name := range structure {
		nodeMap[name] = &structureNode{name: name}
	}

	roots := []*structureNode{}
	for name, item := range structure {
		node := nodeMap[name]
		if item.ParentFieldName == nil {
			roots = append(roots, node)
			continue
		}
		parent, ok := nodeMap[*item.ParentFieldName]
		if !ok {
			roots = append(roots, node)
			continue
		}
		node.parent = parent
		parent.children = append(parent.children, node)
	}
	return roots
}

func depth(node *structureNode) int {
	d := 0
	current := node
	for current.parent != nil {
		d++
		current = current.parent
	}
	return d
}

func maxDepth(node *structureNode) int {
	if len(node.children) == 0 {
		return depth(node) + 1
	}
	max := 0
	for _, child := range node.children {
		candidate := maxDepth(child)
		if candidate > max {
			max = candidate
		}
	}
	return max
}

func leafCount(node *structureNode) int {
	if len(node.children) == 0 {
		return 1
	}
	sum := 0
	for _, child := range node.children {
		sum += leafCount(child)
	}
	return sum
}

func (b HeaderBuilder) structureTrees() []*structureNode {
	return buildTrees(b.Structure)
}
