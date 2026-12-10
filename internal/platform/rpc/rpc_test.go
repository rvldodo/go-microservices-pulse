package rpc

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	identityv1 "github.com/rvldodo/pulse/gen/pulse/identity/v1"
	"github.com/rvldodo/pulse/gen/pulse/identity/v1/identityv1connect"
)

// stub is an OrganizationService whose GetOrganization does whatever the test says.
type stub struct {
	identityv1connect.UnimplementedOrganizationServiceHandler
	get func(ctx context.Context) error
}

func (s stub) GetOrganization(
	ctx context.Context, _ *identityv1.GetOrganizationRequest,
) (*identityv1.GetOrganizationResponse, error) {
	return &identityv1.GetOrganizationResponse{}, s.get(ctx)
}

// serve runs get behind our handler options, on a real server that speaks h2c.
// It returns the server's address, and everything the handler logs.
func serve(t *testing.T, get func(ctx context.Context) error) (string, *bytes.Buffer) {
	logs := new(bytes.Buffer)
	log := slog.New(slog.NewJSONHandler(logs, nil))
	mux := http.NewServeMux()
	mux.Handle(identityv1connect.NewOrganizationServiceHandler(stub{get: get}, HandlerOptions(log)))
	srv := httptest.NewUnstartedServer(mux)
	srv.Config.Protocols = new(http.Protocols)
	srv.Config.Protocols.SetUnencryptedHTTP2(true)
	srv.Start()
	t.Cleanup(srv.Close)
	return srv.URL, logs
}

// serveMux does the same for any handlers: mount gets the mux, and our options.

var quiet = slog.New(slog.DiscardHandler)

func TestRequestID(t *testing.T) {
	var got string
	var hasDeadline bool
	url, logs := serve(t, func(ctx context.Context) error {
		got = RequestID(ctx)
		_, hasDeadline = ctx.Deadline()
		return nil
	})
	client := NewClient(identityv1connect.NewOrganizationServiceClient, url, quiet)
	ctx := WithRequestID(t.Context(), "from-the-gateway")
	if _, err := client.GetOrganization(ctx, &identityv1.GetOrganizationRequest{}); err != nil {
		t.Fatal(err)
	}
	if got != "from-the-gateway" ||
		!strings.Contains(logs.String(), `"request_id":"from-the-gateway"`) {
		t.Fatalf("the handler saw request ID %q, and logged %s", got, logs)
	}
	if !hasDeadline {
		t.Fatal("the caller's deadline didn't reach the handler")
	}
	if _, err := client.GetOrganization(
		t.Context(),
		&identityv1.GetOrganizationRequest{},
	); err != nil {
		t.Fatal(err)
	}
	if len(got) != 26 {
		t.Fatalf("a call without an ID should get a new one, got %q", got)
	}
}

// A handler that never answers: the client gives up at its deadline, and doesn't hang.
func TestDeadline(t *testing.T) {
	url, _ := serve(t, func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})
	client := identityv1connect.NewOrganizationServiceClient(httpClient, url,
		connect.WithInterceptors(deadline(50*time.Millisecond)))
	start := time.Now()
	_, err := client.GetOrganization(t.Context(), &identityv1.GetOrganizationRequest{})
	if connect.CodeOf(err) != connect.CodeDeadlineExceeded || time.Since(start) > time.Second {
		t.Fatalf("got %v after %s, want deadline_exceeded after 50ms", err, time.Since(start))
	}
}
