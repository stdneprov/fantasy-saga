package dice

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type RollResult struct {
	Expression string
	Rolls      []int
	RollSum    int
	Total      int
	Modifier   int
	Crit       bool
}

type DiceService struct {
	rng RandomGenerator
}

func NewDiceService() *DiceService {
	return &DiceService{
		rng: &CryptoRandom{},
	}
}

func (d *DiceService) Roll(expression string) (*RollResult, error) {
	expression = strings.TrimSpace(expression)

	re := regexp.MustCompile(`^(\d+)d(\d+)([+-]\d+)?$`)
	matches := re.FindStringSubmatch(expression)
	if matches == nil {
		return nil, fmt.Errorf("Неверное выражение для кубиков: \"%s\". Ожидается формат NdM+K или NdM-K.", expression)
	}

	diceQuantity, _ := strconv.Atoi(matches[1])
	sideQuantity, _ := strconv.Atoi(matches[2])
	modifier := 0

	if matches[3] != "" {
		modifier, _ = strconv.Atoi(matches[3])
	}

	if diceQuantity < 1 || sideQuantity > 100 {
		return nil, fmt.Errorf("Неверное колличество кубиков: \"%d\". Ожидается значение в диапазоне [1, 100].", diceQuantity)
	}

	if sideQuantity < 2 || sideQuantity > 1000 {
		return nil, fmt.Errorf("Неверное колличество сторон кубика: \"%d\". Ожидается значение в диапазоне [2, 1000].", sideQuantity)
	}

	rolls := make([]int, diceQuantity)
	rollSum := 0

	for i := 0; i < diceQuantity; i++ {
		roll, err := d.rng.Int(1, sideQuantity)
		if err != nil {
			return nil, fmt.Errorf("Ошибка генерации случайного числа: %w", err)
		}

		rolls[i] = roll
		rollSum += roll
	}

	total := rollSum + modifier

	crit := (rollSum == sideQuantity*diceQuantity) || (rollSum == diceQuantity)

	return &RollResult{
		Expression: expression,
		Rolls:      rolls,
		RollSum:    rollSum,
		Total:      total,
		Modifier:   modifier,
		Crit:       crit,
	}, nil
}
