package tools

type DiceRoller struct{}

func (t DiceRoller) Execute() string {
	return `{"total": 25, "rolls":[12,4,9]}`
}

func (t DiceRoller) Name() string {
	return "dice-roller"
}
