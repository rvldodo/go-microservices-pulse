package rpc

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"connectrpc.com/connect"
)

func requestID() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			id := cmp.Or(req.Header().Get(HeaderRequestID), RequestID(ctx))
			if id == "" {
				id = NewRequestID()
			}
			req.Header().Set(HeaderRequestID, id)
			return next(WithRequestID(ctx, id), req)
		}
	}
}

func logging(log *slog.Logger) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()
			res, err := next(ctx, req)
			code, failed := classify(err)
			attrs := []any{
				"procedure", req.Spec().Procedure,
				"code", code,
				"ms", time.Since(start).Milliseconds(),
				"request_id", RequestID(ctx),
			}
			server := !req.Spec().IsClient
			switch {
			case failed:
				log.ErrorContext(ctx, "rpc failed", append(attrs, "err", err.Error())...)
			case server:
				log.InfoContext(ctx, "rpc", attrs...)
			}
			if server && code == connect.CodeInternal.String() {
				err = internal()
			}
			return res, err
		}
	}
}

func classify(err error) (code string, failed bool) {
	switch c := connect.CodeOf(err); {
	case err == nil:
		return "ok", false
	case errors.Is(err, context.Canceled):
		return connect.CodeCanceled.String(), false
	case errors.Is(err, context.DeadlineExceeded):
		return connect.CodeDeadlineExceeded.String(), true
	case c == connect.CodeUnknown, c == connect.CodeInternal:
		return connect.CodeInternal.String(), true
	case c == connect.CodeUnavailable, c == connect.CodeDeadlineExceeded:
		return c.String(), true
	default:
		return c.String(), false
	}
}

// internal is all a caller hears about a failure that's ours. The details stay in our log.
func internal() error {
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}

// recovered turns a panic in a handler into an internal error, and logs the stack.
// Connect runs it around unary calls and streams alike.
func recovered(log *slog.Logger) connect.HandlerOption {
	return connect.WithRecover(
		func(ctx context.Context, spec connect.Spec, _ http.Header, p any) error {
			log.ErrorContext(ctx, "panic", "procedure", spec.Procedure, "panic", fmt.Sprint(p),
				"stack", string(debug.Stack()), "request_id", RequestID(ctx))
			return internal()
		},
	)
}

// MinLeft is the least time worth starting a call with. With less, the
// server on the other side would start work that nobody waits for.
const MinLeft = 20 * time.Millisecond

// errLate is a call we didn't make, because its time was nearly up.
var errLate = errors.New("not started: too little time left")

// deadline keeps a unary call inside its request's time. A call made for a
// request has what's left of the request's deadline, and no more: Connect
// sends it along, and the server works to it. A call with no deadline, like a
// background job's, gets d. A stream gets none: it ends when its token does.
func deadline(d time.Duration) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			end, ok := ctx.Deadline()
			if !ok {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, d)
				defer cancel()
			} else if time.Until(end) < MinLeft {
				return nil, connect.NewError(connect.CodeDeadlineExceeded, errLate)
			}
			return next(ctx, req)
		}
	}
}
