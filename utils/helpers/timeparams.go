package helpers

import (
	"fmt"
	"net/http"
	"time"
)

type TimeParam struct {
	From *time.Time
	To   *time.Time
}

func ParseTimeQueryParams(r *http.Request) (*TimeParam, error) {
	var err error
	tp := &TimeParam{}

	if st := r.URL.Query().Get("from"); st != "" {
		var parsed time.Time

		parsed, err = time.Parse(time.RFC3339, st)
		if err != nil {
			return nil, fmt.Errorf("invalid from parameter format, expected ISO 8601")
		}
		tp.From = &parsed
	}

	if et := r.URL.Query().Get("to"); et != "" {
		var parsed time.Time

		parsed, err = time.Parse(time.RFC3339, et)
		if err != nil {
			return nil, fmt.Errorf("invalid to parameter format, expected ISO 8601")
		}
		tp.To = &parsed
	}

	return tp, nil
}
