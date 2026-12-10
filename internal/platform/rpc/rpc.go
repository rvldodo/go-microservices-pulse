package rpc

import (
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"
)

func HandlerOptions(log *slog.Logger) connect.HandlerOption {
	return connect.WithHandlerOptions(
		connect.WithInterceptors(requestID(), logging(log)),
		recovered(log),
	)
}

const DetaultTimeout = 2 * time.Second

func NewClient[T any](
	newClient func(connect.HTTPClient, string, ...connect.ClientOption) T,
	baseURL string,
	log *slog.Logger,
) T {
	return newClient(
		httpClient,
		baseURL,
		connect.WithInterceptors(requestID(), logging(log), deadline(DetaultTimeout)),
	)
}

var httpClient = newHTTPClient()

func newHTTPClient() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Protocols = new(http.Protocols)
	t.Protocols.SetUnencryptedHTTP2(true)
	return &http.Client{Transport: t}
}
