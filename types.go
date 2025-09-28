package expeval

type EvalResult struct {
	Accumulator float64
	Rest        string
	Offset      int
}

type EvalFunction func(argument float64) (float64, error)
