package helpers

import (
	"fmt"
	"net/http"
	"time"
)

type TimeParam struct {
	StartTime *time.Time
	EndTime   *time.Time
}

func ParseTimeQueryParams(r *http.Request) (*TimeParam, error) {
	var err error
	tp := &TimeParam{}

	if st := r.URL.Query().Get("start_time"); st != "" {
		var parsed time.Time

		parsed, err = time.Parse(time.RFC3339, st)
		if err != nil {
			return nil, fmt.Errorf("invalid start_time format, expected ISO 8601")
		}
		tp.StartTime = &parsed
	}

	if et := r.URL.Query().Get("end_time"); et != "" {
		var parsed time.Time

		parsed, err = time.Parse(time.RFC3339, et)
		if err != nil {
			return nil, fmt.Errorf("invalid end_time format, expected ISO 8601")
		}
		tp.EndTime = &parsed
	}

	return tp, nil
}
