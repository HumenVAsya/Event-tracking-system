package utils

import (
    "encoding/json"
    "net/http"
    "strconv"
)

type ProblemJSON struct {
    Type     string `json:"type"`
    Title    string `json:"title"`
    Status   int    `json:"status"`
    Detail   string `json:"detail,omitempty"`
    Instance string `json:"instance,omitempty"`
}

func WriteProblemJSON(w http.ResponseWriter, status int, title, detail, instance string) {
    problem := ProblemJSON{
        Type:     "https://httpstatuses.com/" + strconv.Itoa(status),
        Title:    title,
        Status:   status,
        Detail:   detail,
        Instance: instance,
    }

    w.Header().Set("Content-Type", "application/problem+json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(problem)
}
