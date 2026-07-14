package tools

type Monsters struct{}

func (t Monsters) Execute() string {
	return `{"name": "Sparkrender, "race": "dragon"}`
}

func (t Monsters) Name() string {
	return "monsters"
}
