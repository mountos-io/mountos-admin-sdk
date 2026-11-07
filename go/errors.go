package sdk

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Error represents an API error response.
type Error struct {
	_         struct{} // callers must name fields
	Message   string
	Status    int
	ErrorCode int
}

func (e *Error) Error() string {
	if e.ErrorCode != 0 {
		return fmt.Sprintf("mountos: %s (status=%d, code=%d)", e.Message, e.Status, e.ErrorCode)
	}
	return fmt.Sprintf("mountos: %s (status=%d)", e.Message, e.Status)
}

// diskAttachedMessage is the part of the 409 message that a grow of an
// attached disk carries.
const diskAttachedMessage = "attached to a session"

// IsDiskAttached reports whether err is the refusal of a disk operation
// because the disk is attached to a session. The caller can detach the disk
// and try again later.
func IsDiskAttached(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Status == http.StatusConflict && strings.Contains(e.Message, diskAttachedMessage)
}
