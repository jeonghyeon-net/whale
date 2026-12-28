package grep

type beginning struct {
	size int
	text []byte
}

func (b *beginning) Write(data []byte) (int, error) {
	b.text = append(b.text, data[:min(len(data), b.size-len(b.text))]...)
	return len(data), nil
}
