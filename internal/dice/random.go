package dice

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

type RandomGenerator interface {
	Int(min, max int) (int, error)
}

type CryptoRandom struct{}

func (c *CryptoRandom) Int(min, max int) (int, error) {
	if min > max {
		return 0, fmt.Errorf("Ошибка входных данных: min (%d) больше чем max(%d)", min, max)
	}

	range_ := big.NewInt(int64(max - min + 1))
	n, err := rand.Int(rand.Reader, range_)

	if err != nil {
		return 0, err
	}
	return int(n.Int64()) + min, nil
}
