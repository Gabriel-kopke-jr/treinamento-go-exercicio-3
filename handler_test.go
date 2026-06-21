package main

import (
	"testing"

	"github.com/go-playground/assert/v2"
)

func ShouldSumCorrect(t *testing.T) {

	var operationPositive MathOperation
	operationPositive.OperationName = "soma"
	operationPositive.Value1 = 1
	operationPositive.Value2 = 2

	var operationNegative MathOperation
	operationNegative.OperationName = "soma"
	operationNegative.Value1 = -1
	operationNegative.Value2 = -2

	var operationMixed MathOperation
	operationMixed.OperationName = "soma"
	operationMixed.Value1 = -1
	operationMixed.Value2 = 2

	var resultPositive = ResolveOperation(operationPositive)
	var resultNegative = ResolveOperation(operationNegative)
	var resultMixed = ResolveOperation(operationMixed)

	assert.Equal(t, resultPositive, 3)
	assert.Equal(t, resultNegative, -3)
	assert.Equal(t, resultMixed, 1)
}

func ShouldSubtractCorrect(t *testing.T) {

	var operationPositive MathOperation
	operationPositive.OperationName = "subtracao"
	operationPositive.Value1 = 1
	operationPositive.Value2 = 2

	var operationNegative MathOperation
	operationNegative.OperationName = "subtracao"
	operationNegative.Value1 = -1
	operationNegative.Value2 = -2

	var operationMixed MathOperation
	operationMixed.OperationName = "subtracao"
	operationMixed.Value1 = -1
	operationMixed.Value2 = 2

	var resultPositive = ResolveOperation(operationPositive)
	var resultNegative = ResolveOperation(operationNegative)
	var resultMixed = ResolveOperation(operationMixed)

	assert.Equal(t, resultPositive, -1)
	assert.Equal(t, resultNegative, 1)
	assert.Equal(t, resultMixed, -3)
}

func ShouldMultiplyCorrect(t *testing.T) {

	var operationPositive MathOperation
	operationPositive.OperationName = "multiplicacao"
	operationPositive.Value1 = 1
	operationPositive.Value2 = 2

	var operationNegative MathOperation
	operationNegative.OperationName = "multiplicacao"
	operationNegative.Value1 = -1
	operationNegative.Value2 = -2

	var operationMixed MathOperation
	operationMixed.OperationName = "multiplicacao"
	operationMixed.Value1 = -1
	operationMixed.Value2 = 2

	var resultPositive = ResolveOperation(operationPositive)
	var resultNegative = ResolveOperation(operationNegative)
	var resultMixed = ResolveOperation(operationMixed)

	assert.Equal(t, resultPositive, 2)
	assert.Equal(t, resultNegative, 2)
	assert.Equal(t, resultMixed, -2)
}

func ShouldDivideCorrect(t *testing.T) {

	var operationPositive MathOperation
	operationPositive.OperationName = "foo"
	operationPositive.Value1 = 1
	operationPositive.Value2 = 2

	var operationNegative MathOperation
	operationNegative.OperationName = "foo"
	operationNegative.Value1 = -1
	operationNegative.Value2 = -2

	var operationMixed MathOperation
	operationMixed.OperationName = "foo"
	operationMixed.Value1 = -1
	operationMixed.Value2 = 2

	var resultPositive = ResolveOperation(operationPositive)
	var resultNegative = ResolveOperation(operationNegative)
	var resultMixed = ResolveOperation(operationMixed)

	assert.Equal(t, resultPositive, 0.5)
	assert.Equal(t, resultNegative, 0.5)
	assert.Equal(t, resultMixed, -0.5)
}
