package response

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Meta    interface{} `json:"meta,omitempty"`
	Error   interface{} `json:"error"`
}

func JSON(w http.ResponseWriter, status int, success bool, data interface{}, meta interface{}, err interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	resp := Response{
		Success: success,
		Data:    data,
		Meta:    meta,
		Error:   err,
	}

	json.NewEncoder(w).Encode(resp)
}

func Success(w http.ResponseWriter, status int, data interface{}, meta interface{}) {
	JSON(w, status, true, data, meta, nil)
}

func Error(w http.ResponseWriter, status int, err interface{}) {
	JSON(w, status, false, nil, nil, err)
}
