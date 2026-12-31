package kafkax

// NewTestListener constructs a listener over an in-memory test reader.
func NewTestListener(reader reader) *Listener {
	return &Listener{reader: reader}
}
