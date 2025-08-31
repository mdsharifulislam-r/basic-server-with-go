package utils

import (
	"encoding/json"
	"net/http"
)

type SendResponseStruct struct {
	StatusCode int    `json:"statuscode"`
	Status     bool   `json:"status"`
	Message    string `json:"message"`
	Data       any    `json:"data"`
}

func SendResponse(w http.ResponseWriter, data SendResponseStruct) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(data.StatusCode)
	json.NewEncoder(w).Encode(data)

}
