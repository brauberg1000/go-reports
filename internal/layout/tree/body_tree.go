package tree

type BodyNode struct {
	FieldName string      `json:"field_name"`
	Item      string      `json:"item"`
	Width     int         `json:"-"`
	Children  []*BodyNode `json:"children"`
}

type BodyTree struct {
	Nodes []*BodyNode `json:"nodes"`
	Size  int         `json:"-"`
}
