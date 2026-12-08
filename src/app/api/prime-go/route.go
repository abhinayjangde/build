package route

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
)

func GET(w http.ResponseWriter, r *http.Request) {
	n := r.URL.Query().Get("n")
	number, err := strconv.ParseInt(n, 10, 64)
	if err != nil {
		http.Error(w, "query parameter n must be an integer", http.StatusBadRequest)
		return
	}

	start := time.Now()
	result := isPrime(number)
	runtime := time.Since(start)

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(struct {
		Runtime string `json:"runtime"`
		N       string `json:"n"`
		Result  string `json:"result"`
	}{
		Runtime: runtime.String(),
		N:       n,
		Result:  strconv.FormatBool(result),
	})
	if err != nil {
		log.Printf("failed to encode prime response: %v", err)
	}
}

func isPrime(n int64) bool {
	if n < 2 {
		return false
	}
	if n%2 == 0 {
		return n == 2
	}
	for divisor := int64(3); divisor <= n/divisor; divisor += 2 {
		if n%divisor == 0 {
			return false
		}
	}
	return true
}
