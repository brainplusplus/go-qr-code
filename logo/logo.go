package logo

type Logo struct {
	path               string
	resizeToWidth      *int
	resizeToHeight     *int
	punchoutBackground bool
}

type Option func(*Logo)

func New(path string, opts ...Option) *Logo {
	l := &Logo{path: path}
	for _, opt := range opts {
		if opt != nil {
			opt(l)
		}
	}
	return l
}

func WithResizeToWidth(width int) Option {
	return func(logo *Logo) {
		logo.resizeToWidth = &width
	}
}

func WithResizeToHeight(height int) Option {
	return func(logo *Logo) {
		logo.resizeToHeight = &height
	}
}

func WithPunchoutBackground(punchout bool) Option {
	return func(logo *Logo) {
		logo.punchoutBackground = punchout
	}
}

func (l *Logo) Path() string {
	return l.path
}

func (l *Logo) ResizeToWidth() *int {
	return l.resizeToWidth
}

func (l *Logo) ResizeToHeight() *int {
	return l.resizeToHeight
}

func (l *Logo) PunchoutBackground() bool {
	return l.punchoutBackground
}
