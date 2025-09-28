package expeval_test

import (
	"errors"
	"math"
	"testing"

	"github.com/alexkapustin/expeval"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type ExpEvalTestSuite struct {
	suite.Suite

	ee *expeval.ExpEval
}

var zeroError = errors.New("zero is not supported")

func testSqrt(val float64) (float64, error) {
	return math.Sqrt(val), nil
}

func testFailZero(val float64) (float64, error) {
	if val == 0 {
		return 0, zeroError
	}
	return 1, nil
}

type testCaseInput struct {
	expression  string
	result      float64
	resultError error
}

func newTestCaseInput(expression string, result float64, resultError error) testCaseInput {
	return testCaseInput{
		expression:  expression,
		result:      result,
		resultError: resultError,
	}
}

func (suite *ExpEvalTestSuite) SetupTest() {
	suite.ee = expeval.NewExpEval()
	suite.ee.RegisterFunction("sqrt", testSqrt)
	suite.ee.RegisterFunction("fail", testFailZero)
	suite.ee.SetVariable("five", 5)
	suite.ee.SetVariable("zero", 0)
}

func (suite *ExpEvalTestSuite) runTests(prefix string, tests []testCaseInput) {
	for _, tc := range tests {
		suite.T().Run(prefix+tc.expression, func(t *testing.T) {
			actual, err := suite.ee.Eval(tc.expression)
			if tc.resultError != nil {
				assert.ErrorIs(suite.T(), err, tc.resultError)
			} else {
				assert.Nil(t, err)
				assert.Equal(t, tc.result, actual)
			}
		})
	}
}

func (suite *ExpEvalTestSuite) TestBasics() {
	tests := []testCaseInput{
		newTestCaseInput("2+2", 4, nil),
		newTestCaseInput("2-2", 0, nil),
		newTestCaseInput("2 + 2 * 2", 6, nil),
		newTestCaseInput("10 / 2", 5.0, nil),
		newTestCaseInput("-5 + 10", 5.0, nil),
		newTestCaseInput(" ( -5 + 10  )  ", 5.0, nil),
	}
	suite.runTests("basics: ", tests)
}

func (suite *ExpEvalTestSuite) TestVariables() {
	tests := []testCaseInput{
		newTestCaseInput("1+6+five", 12, nil),
		newTestCaseInput("five+zero", 5, nil),
		newTestCaseInput("1+five+6*zero", 6, nil),
	}

	suite.runTests("variables: ", tests)
}

func (suite *ExpEvalTestSuite) TestFunctions() {
	tests := []testCaseInput{
		newTestCaseInput("sqrt(4)", 2, nil),
		newTestCaseInput("sqrt(2+2)", 2, nil),
		newTestCaseInput("2 + sqrt(3 * 3)", 5, nil),
		newTestCaseInput("fail(0)", 0, zeroError),
		newTestCaseInput("fail(1)", 1, nil),
	}

	suite.runTests("functions: ", tests)
}

func (suite *ExpEvalTestSuite) TestErrors() {
	tests := []testCaseInput{
		newTestCaseInput("4-", 0, expeval.ErrUnexpectedEndOfLine),
		newTestCaseInput("4++5", 0, expeval.ErrNoValidNumber),
		newTestCaseInput("test(1+1)", 0, expeval.ErrUnknownFunction),
		newTestCaseInput("unknown + 5", 0, expeval.ErrVariableNotFound),
		newTestCaseInput("5+5s", 0, expeval.ErrPartialProcessing),
		newTestCaseInput("(5+5", 0, expeval.ErrUnexpectedEndOfLine),
		newTestCaseInput("(5+5s", 0, expeval.ErrUnexpectedToken),
		newTestCaseInput("5.5.5+1", 0, expeval.ErrUnexpectedToken),
	}

	suite.runTests("errors: ", tests)
}

func TestExpEvalTestSuite(t *testing.T) {
	suite.Run(t, new(ExpEvalTestSuite))
}
