package margin

type Margin struct {
	top    int
	right  int
	bottom int
	left   int
}

func New(top, right, bottom, left int) *Margin {
	return &Margin{top: top, right: right, bottom: bottom, left: left}
}

func (m *Margin) Top() int {
	return m.top
}

func (m *Margin) Right() int {
	return m.right
}

func (m *Margin) Bottom() int {
	return m.bottom
}

func (m *Margin) Left() int {
	return m.left
}
