package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/rvldodo/pulse/gen/pulse/identity/v1/identityv1connect"
	"github.com/rvldodo/pulse/internal/gateway"
	"github.com/rvldodo/pulse/internal/platform/config"
	"github.com/rvldodo/pulse/internal/platform/logs"
	"github.com/rvldodo/pulse/internal/platform/rpc"
	"github.com/rvldodo/pulse/internal/platform/server"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gateway:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load("gateway", ":8080", os.Getenv, config.Identity)
	if err != nil {
		return err
	}
	log := logs.New(os.Stdout, cfg.Service, cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	orgs := rpc.NewClient(identityv1connect.NewOrganizationServiceClient, cfg.IdentityURL, log)

	srv := server.New(log)
	srv.Handle("/v1/", gateway.New(log, orgs).Handler())
	return srv.Run(ctx, cfg.HTTPAddr, cfg.ShutdownTimeout)
}
