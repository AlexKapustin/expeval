package expeval

import (
	"regexp"
	"strconv"
	"unicode"
)

type ExpEval struct {
	variables map[string]float64
	functions map[string]EvalFunction

	// parsing helpers
	identifier *regexp.Regexp
}

func NewExpEval() *ExpEval {
	return &ExpEval{
		variables:  make(map[string]float64),
		functions:  make(map[string]EvalFunction),
		identifier: regexp.MustCompile("^([_a-zA-Z]\\w*)"),
	}
}

func (exp *ExpEval) RegisterFunction(functionName string, function EvalFunction) {
	exp.functions[functionName] = function
}

func (exp *ExpEval) SetVariable(variable string, value float64) {
	exp.variables[variable] = value
}

func (exp *ExpEval) GetVariable(variable string) (float64, error) {
	if value, ok := exp.variables[variable]; ok {
		return value, nil
	}

	return 0.0, &VariableNotFoundError{Name: variable}
}

func (exp *ExpEval) Eval(s string) (float64, error) {
	result, err := exp.plusMinus(exp.space(EvalResult{Rest: s}))
	if err != nil {
		return 0, err
	}

	if result.Rest != "" {
		return 0, &ErrPartialProcessingError{Rest: result.Rest}
	}

	return result.Accumulator, nil
}

func (exp *ExpEval) plusMinus(current EvalResult) (EvalResult, error) {
	local, err := exp.multiplyDivide(current)
	if err != nil {
		return EvalResult{}, err
	}

	acc := local.Accumulator

	for len(local.Rest) > 0 {
		if local.Rest[0] != '+' && local.Rest[0] != '-' {
			break
		}

		operation := local.Rest[0]

		local, err = exp.multiplyDivide(EvalResult{
			Rest:        local.Rest[1:],
			Accumulator: local.Accumulator,
			Offset:      local.Offset + 1,
		})
		if err != nil {
			return EvalResult{}, err
		}

		switch operation {
		case '+':
			acc += local.Accumulator
		case '-':
			acc -= local.Accumulator
		}
	}

	return EvalResult{
		Accumulator: acc,
		Rest:        local.Rest,
		Offset:      local.Offset,
	}, nil
}

func (exp *ExpEval) multiplyDivide(current EvalResult) (EvalResult, error) {
	local, err := exp.parenthesis(current)
	if err != nil {
		return EvalResult{}, err
	}

	acc := local.Accumulator

	for len(local.Rest) > 0 {
		if local.Rest[0] != '*' && local.Rest[0] != '/' {
			break
		}

		operation := local.Rest[0]

		local, err = exp.parenthesis(EvalResult{
			Rest:        local.Rest[1:],
			Accumulator: local.Accumulator,
			Offset:      local.Offset + 1,
		})
		if err != nil {
			return EvalResult{}, err
		}

		switch operation {
		case '*':
			acc *= local.Accumulator
		case '/':
			acc /= local.Accumulator
		}
	}

	return EvalResult{
		Accumulator: acc,
		Rest:        local.Rest,
		Offset:      local.Offset,
	}, nil
}

func (exp *ExpEval) parenthesis(current EvalResult) (EvalResult, error) {
	if current.Rest == "" {
		return EvalResult{}, &ErrUnexpectedEndOfLineError{Position: current.Offset}
	}

	if current.Rest[0] == '(' {
		local, err := exp.plusMinus(EvalResult{
			Rest:        current.Rest[1:],
			Accumulator: current.Accumulator,
			Offset:      current.Offset + 1,
		})
		if err != nil {
			return EvalResult{}, err
		}

		if local.Rest == "" {
			return EvalResult{}, &ErrUnexpectedEndOfLineError{Position: local.Offset}
		}

		if local.Rest[0] == ')' {
			local = exp.space(EvalResult{
				Rest:        local.Rest[1:],
				Accumulator: local.Accumulator,
				Offset:      local.Offset + 1,
			})
		} else {
			return EvalResult{}, &ErrUnexpectedTokenError{Token: local.Rest[0:1], Position: local.Offset}
		}

		return local, nil
	}

	return exp.functionVariable(current)
}

func (exp *ExpEval) functionVariable(current EvalResult) (EvalResult, error) {
	current = exp.space(current)
	result := exp.identifier.FindStringSubmatch(current.Rest)
	if len(result) == 0 {
		return exp.number(current)
	}

	funcLen := len(result[0])
	// is it a function?
	if len(current.Rest) > funcLen && current.Rest[funcLen:funcLen+1] == "(" {
		r, err := exp.parenthesis(EvalResult{
			Rest:        current.Rest[funcLen:],
			Accumulator: current.Accumulator,
			Offset:      current.Offset + funcLen,
		})
		if err != nil {
			return EvalResult{}, err
		}
		return exp.processFunction(result[0], r)
	}

	// then it's variable

	val, err := exp.GetVariable(result[0])
	if err != nil {
		return EvalResult{}, err
	}

	return EvalResult{
		Accumulator: val,
		Rest:        current.Rest[funcLen:],
		Offset:      current.Offset + funcLen,
	}, nil
}

func (exp *ExpEval) space(current EvalResult) EvalResult {
	l := len(current.Rest)
	i := 0
	for ; i < l; i++ {
		if current.Rest[i] != ' ' {
			break
		}
	}

	return EvalResult{
		Accumulator: current.Accumulator,
		Rest:        current.Rest[i:],
		Offset:      current.Offset + i,
	}
}

func (exp *ExpEval) number(current EvalResult) (EvalResult, error) {
	if current.Rest == "" {
		return EvalResult{}, &ErrUnexpectedEndOfLineError{Position: current.Offset}
	}

	localOffset := 0

	dotPresent := false
	isNegative := false

	if current.Rest[0] == '-' {
		isNegative = true
		current.Rest = current.Rest[1:]
		localOffset = 1
	}

	l := len(current.Rest)
	i := 0
	from := 0

	for ; i < l; i++ {
		if current.Rest[i] == ' ' && from == i {
			from = i + 1
		} else if current.Rest[i] == '.' {
			if dotPresent {
				return EvalResult{}, &ErrUnexpectedTokenError{Token: string(current.Rest[i]), Position: current.Offset + i}
			}
			dotPresent = true
		} else if !unicode.IsDigit(rune(current.Rest[i])) {
			break
		}
	}

	if i == 0 {
		return EvalResult{}, &ErrNoValidNumberError{Rest: current.Rest}
	}

	num, err := strconv.ParseFloat(current.Rest[from:i], 64)

	if err != nil {
		return EvalResult{}, &ErrNoValidNumberError{Rest: current.Rest[0:i], ErrorMessage: err.Error()}
	}

	if isNegative {
		num *= -1
	}

	return exp.space(EvalResult{
		Accumulator: num,
		Rest:        current.Rest[i:],
		Offset:      current.Offset + localOffset + i,
	}), nil
}

func (exp *ExpEval) processFunction(function string, result EvalResult) (EvalResult, error) {
	if cb, ok := exp.functions[function]; ok {
		value, err := cb(result.Accumulator)
		if err != nil {
			return EvalResult{}, err
		}
		return EvalResult{
			Accumulator: value,
			Rest:        result.Rest,
			Offset:      result.Offset,
		}, nil
	}

	return EvalResult{}, &ErrUnknownFunctionError{Name: function, Position: result.Offset}
}
