package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func HandleOperation(response http.ResponseWriter, request *http.Request) {
	var body MathOperation
	err := json.NewDecoder(request.Body).Decode(&body)
	if err != nil {
		http.Error(response, "JSON inválido", http.StatusBadRequest)
		return
	}
	fmt.Println("body: ", body)
	result := ResolveOperation(body)
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(http.StatusOK)
	json.NewEncoder(response).Encode(map[string]float64{"resultado": result})
}

func ResolveOperation(mathOperation MathOperation) float64 {
	fmt.Println("mathOperation", mathOperation)

	switch mathOperation.OperationName {
	case "soma":
		result := mathOperation.Value1 + mathOperation.Value2
		fmt.Println("value", mathOperation)
		return result
	case "subtracao":
		result := mathOperation.Value1 - mathOperation.Value2
		return result
	case "multiplicacao":
		result := mathOperation.Value1 * mathOperation.Value2
		return result
	default:
		result := mathOperation.Value1 / mathOperation.Value2
		return result
	}
}
