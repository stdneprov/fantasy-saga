package dice

type CriticalFailRandom struct{}
type CriticalSuccessRandom struct{}
type NotCriticalRandom struct{}

func (c *CriticalFailRandom) Int(min, max int) (int, error) {
	return min, nil
}

func (c *CriticalSuccessRandom) Int(min, max int) (int, error) {
	return max, nil
}

func (n *NotCriticalRandom) Int(min, max int) (int, error) {
	return 5, nil
}
