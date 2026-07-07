package tools

type DiceRoller struct{}

func (t DiceRoller) Execute() string {
	return `{"total": 25, "rolls":[12,4,9]}`
}
