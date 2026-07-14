package figure

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Field struct {
	Left    Point  `json:"left"`
	Right   Point  `json:"right"`
	Content string `json:"content"`
}

func (f Field) LeftX() int {
	return f.Left.X
}

func (f Field) RightX() int {
	return f.Right.X
}

func (f Field) BottomY() int {
	return f.Left.Y
}

func (f Field) TopY() int {
	return f.Right.Y
}
