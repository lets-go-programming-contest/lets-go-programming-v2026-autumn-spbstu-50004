package conveyer

type Conveyer struct {
	size     int
	channels map[string]chan string
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     max(size, 0),
		channels: make(map[string]chan string),
	}
}
