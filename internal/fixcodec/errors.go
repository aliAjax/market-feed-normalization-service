package fixcodec

import "fmt"

type ErrorCode string

const (
	ErrorBadLength   ErrorCode = "bad_length"
	ErrorBadChecksum ErrorCode = "bad_checksum"
	ErrorUnknownType ErrorCode = "unknown_type"
)

type ProtocolError struct {
	Code   ErrorCode
	Tag    int
	Detail string
}

func (e ProtocolError) Error() string {
	return fmt.Sprintf("fix %s tag=%d: %s", e.Code, e.Tag, e.Detail)
}
func Reject(code ErrorCode, tag int, detail string) error {
	return ProtocolError{Code: code, Tag: tag, Detail: detail}
}
