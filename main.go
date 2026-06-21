package main

import "net/http"

type MathOperation struct {
	OperationName string  `json:"operation_name"`
	Value1        float64 `json:"value1"`
	Value2        float64 `json:"value2"`
}

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("POST /operations", HandleOperation)
	http.ListenAndServe(":8080", mux)

}
