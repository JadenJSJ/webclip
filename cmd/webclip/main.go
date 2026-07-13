package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/JadenJSJ/webclip/internal/buildinfo"
	"github.com/JadenJSJ/webclip/internal/config"
	"github.com/JadenJSJ/webclip/internal/server"
	"github.com/JadenJSJ/webclip/internal/updater"
)

func main() {
	command := "serve"
	args := os.Args[1:]
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		command = args[0]
		args = args[1:]
	}

	switch command {
	case "serve":
		runServer(args)
	case "version":
		fmt.Printf("WebClip %s (commit %s, built %s)\n", buildinfo.Version, buildinfo.Commit, buildinfo.BuildDate)
	case "update":
		runUpdate(args)
	case "healthcheck":
		runHealthcheck(args)
	default:
		log.Fatalf("unknown command %q (use serve, version, update, or healthcheck)", command)
	}
}

func runServer(args []string) {
	flags := flag.NewFlagSet("webclip serve", flag.ExitOnError)
	configPath := flags.String("config", "", "path to config file")
	_ = flags.Parse(args)

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	app, err := server.New(cfg)
	if err != nil {
		log.Fatalf("create server: %v", err)
	}
	defer app.Close()

	serverCtx, stopServer := context.WithCancel(context.Background())
	defer stopServer()
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           app.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext: func(net.Listener) context.Context {
			return serverCtx
		},
	}
	srv.RegisterOnShutdown(app.CloseRealtime)

	errCh := make(chan error, 1)
	go func() {
		log.Printf("WebClip %s listening on %s base=%s data=%s", buildinfo.Version, cfg.Addr, cfg.BasePath, cfg.DataDir)
		errCh <- srv.ListenAndServe()
	}()

	updatedCh := make(chan updater.Result, 1)
	if cfg.AutoUpdate {
		client, err := updater.New(cfg.UpdateRepository)
		if err != nil {
			log.Printf("automatic updates disabled: %v", err)
		} else {
			go autoUpdateLoop(serverCtx, client, cfg.UpdateInterval, updatedCh)
		}
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, terminationSignals()...)
	defer signal.Stop(stop)

	restart := false
	restartPath := ""
	select {
	case sig := <-stop:
		log.Printf("received %s, shutting down", sig)
	case result := <-updatedCh:
		restart = true
		restartPath = result.Executable
		log.Printf("updated WebClip from %s to %s; restarting", result.Current, result.Latest)
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}

	stopServer()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown timed out: %v", err)
		if closeErr := srv.Close(); closeErr != nil && !errors.Is(closeErr, http.ErrServerClosed) {
			log.Printf("force close: %v", closeErr)
		}
	}
	app.Close()
	if restart {
		if err := restartCurrentProcess(restartPath); err != nil {
			log.Fatalf("restart after update: %v", err)
		}
	}
}

func autoUpdateLoop(ctx context.Context, client *updater.Client, interval time.Duration, updated chan<- updater.Result) {
	check := func() bool {
		result, err := client.Apply(ctx, buildinfo.Version)
		if err != nil {
			if errors.Is(err, updater.ErrDevelopmentBuild) {
				log.Printf("automatic updates skipped for development build")
				return true
			}
			log.Printf("automatic update check failed: %v", err)
			return false
		}
		if result.Updated {
			updated <- result
			return true
		}
		return false
	}
	if check() {
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if check() {
				return
			}
		}
	}
}

func runUpdate(args []string) {
	flags := flag.NewFlagSet("webclip update", flag.ExitOnError)
	configPath := flags.String("config", "", "path to config file")
	checkOnly := flags.Bool("check", false, "check without installing")
	_ = flags.Parse(args)
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	client, err := updater.New(cfg.UpdateRepository)
	if err != nil {
		log.Fatalf("create updater: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	var result updater.Result
	if *checkOnly {
		result, err = client.Check(ctx, buildinfo.Version)
	} else {
		result, err = client.Apply(ctx, buildinfo.Version)
	}
	if err != nil {
		log.Fatalf("update: %v", err)
	}
	switch {
	case result.Updated:
		fmt.Printf("Updated WebClip from %s to %s.\n", result.Current, result.Latest)
	case result.Available:
		fmt.Printf("WebClip %s is available: %s\n", result.Latest, result.ReleaseURL)
	default:
		fmt.Printf("WebClip %s is up to date.\n", result.Current)
	}
}

func runHealthcheck(args []string) {
	flags := flag.NewFlagSet("webclip healthcheck", flag.ExitOnError)
	endpoint := flags.String("url", defaultHealthURL(), "health endpoint")
	_ = flags.Parse(args)
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Get(*endpoint)
	if err != nil {
		log.Fatalf("healthcheck: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		log.Fatalf("healthcheck returned %s", response.Status)
	}
}

func defaultHealthURL() string {
	addr := os.Getenv("WEBCLIP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	_, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" {
		return "http://127.0.0.1:8080/healthz"
	}
	return "http://127.0.0.1:" + port + "/healthz"
}
