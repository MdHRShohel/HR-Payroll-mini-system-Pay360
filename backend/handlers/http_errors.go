package handlers

import (
	"github.com/lib/pq"
)

func isPQError(err error, code string) bool {
	if err == nil {
		return false
	}

	pqErr, ok := err.(*pq.Error)
	return ok && string(pqErr.Code) == code
}
