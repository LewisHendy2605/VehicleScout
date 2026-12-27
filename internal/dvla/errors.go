package dvla

import "fmt"

type APIError struct {
	Status string `json:"status"`
	Code   string `json:"code"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf(
		"DVLA API error [%s]: %s - %s",
		e.Code,
		e.Title,
		e.Detail,
	)
}
