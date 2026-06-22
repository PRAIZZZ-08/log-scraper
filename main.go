package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	//"github.com/PRAIZZZ-08/logger"
)

type NodeReport struct {
	NodeID   int     `json:"node_id"`
	CpuUsage float64 `json:"cpu_usage"`
	Online   bool    `json:"online"`
}

func reportHandler(w http.ResponseWriter, r *http.Request) {
	Report := NodeReport{
		NodeID:   1,
		CpuUsage: 75.5,
		Online:   true,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Report)
}

func main() {
	http.HandleFunc("/report", reportHandler)
	fmt.Println("Server is running on :8080")
	http.ListenAndServe(":8080", nil)

}
