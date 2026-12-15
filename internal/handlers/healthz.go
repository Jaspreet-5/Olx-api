package handlers

import "net/http"

func Healthz(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(200)

	res.Write([]byte(`{"Status": "OK"}`))
}
