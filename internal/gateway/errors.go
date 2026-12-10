package gateway

import (
	"errors"
	"net/http"

	"connectrpc.com/connect"
	"github.com/rvldodo/pulse/internal/platform/rpc"
)

// kinds is the one place a Connect code becomes a kind of problem.
// A code that isn't here is an internal error.
var kinds = map[connect.Code]int{
	connect.CodeInvalidArgument:  http.StatusBadRequest,
	connect.CodeNotFound:         http.StatusNotFound,
	connect.CodeAlreadyExists:    http.StatusConflict,
	connect.CodeUnavailable:      http.StatusServiceUnavailable,
	connect.CodeDeadlineExceeded: http.StatusGatewayTimeout,
}

type problem struct {
	Code      string `json:"code,omitempty"`
	Message   string `json:"message,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

// fail answers with the problem for err. Only what the caller got wrong is
// described. Our own failures get their title, and nothing else.
func (a *API) fail(w http.ResponseWriter, r *http.Request, err error) {
	code := connect.CodeOf(err)
	status, ok := kinds[code]
	if !ok {
		code, status = connect.CodeInternal, http.StatusInternalServerError
	}
	msg := http.StatusText(status)
	if cerr := new(connect.Error); status < 500 && errors.As(err, &cerr) {
		msg = cerr.Message()
	}
	respond(
		w,
		status,
		problem{Code: code.String(), Message: msg, RequestID: rpc.RequestID(r.Context())},
	)
}
