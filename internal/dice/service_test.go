package dice

import "testing"

func TestRollValidExpression(t *testing.T) {
	tests := []struct {
		expression   string
		sideQuantity int
		diceQuantity int
		modifier     int
	}{
		{"1d20", 20, 1, 0},
		{"2d6", 6, 2, 0},
		{"1d6+3", 6, 1, 3},
		{"3d8-2", 8, 3, -2},
	}

	service := NewDiceService()

	for _, tt := range tests {
		t.Run(tt.expression, func(t *testing.T) {
			result, err := service.Roll(tt.expression)
			if err != nil {
				t.Fatalf("ожидал успех, получил ошибку: \"%v\"", err)
			}

			if len(result.Rolls) != tt.diceQuantity {
				t.Fatalf("ожидалось %d бросков, выполнено %d", tt.diceQuantity, len(result.Rolls))
			}

			checkRollSum := 0
			for index, roll := range result.Rolls {
				if roll < 1 && roll > tt.sideQuantity {
					t.Errorf("на броске под номером %d недопустимое значение %d, ожидалось значение в диапазоне [1, %d]", index+1, roll, tt.sideQuantity)
				}
				checkRollSum += roll
			}

			if checkRollSum != result.RollSum {
				t.Errorf("на сумма бросков %d не соответствует заявленной %d", checkRollSum, result.RollSum)
			}

			if tt.modifier != result.Modifier {
				t.Errorf("модификатор %d был изменён на %d", tt.modifier, result.Modifier)
			}

			if result.RollSum+result.Modifier != result.Total {
				t.Errorf("итоговый результат %d не соответствует сумме бросков %d и модификатору %d", result.Total, result.RollSum, result.Modifier)
			}

		})
	}
}

func TestRollInvalidExpressions(t *testing.T) {
	tests := []struct {
		name       string
		expression string
	}{
		{"пустая строка", ""},
		{"неверный формат", "abc"},
		{"нет d", "20"},
	}

	service := NewDiceService()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.Roll(tt.expression)
			if err == nil {
				t.Fatalf("ожидал ошибку для выражения '%s', но получил успех", tt.expression)
			}
		})
	}
}

func TestCritical(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		generator  RandomGenerator
		expected   bool
	}{
		{"критический успех одиночного броска", "1d20", &CriticalSuccessRandom{}, true},
		{"критическая неудача одиночного броска", "1d20", &CriticalFailRandom{}, true},
		{"критический успех множественного броска", "3d20", &CriticalSuccessRandom{}, true},
		{"критическая неудача множественного броска", "3d20", &CriticalFailRandom{}, true},
		{"не критическая ситуация с одиночным броском", "1d20", &NotCriticalRandom{}, false},
		{"не критическая ситуация с множественным броском", "4d20", &NotCriticalRandom{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &DiceService{tt.generator}
			result, err := service.Roll(tt.expression)
			if err != nil {
				t.Fatalf("возникла неожиданная ошибка %v", err)
			}

			if result.Crit != tt.expected {
				t.Fatalf("ожидался крит %t, а получен %t", result.Crit, tt.expected)
			}
		})
	}
}
