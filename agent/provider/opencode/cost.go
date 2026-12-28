package opencode

type cost struct {
	Text struct {
		Input  price `json:"input"`
		Output price `json:"output"`
	} `json:"text"`
}

type price struct {
	Price float64 `json:"price"`
}

func (c cost) isFree() bool {
	return c.Text.Input.Price == 0 && c.Text.Output.Price == 0
}
