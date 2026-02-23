package main

import (
	"embed"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/lsdpls/TwitchPrediction/internal/server"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"gopkg.in/yaml.v3"
)

//go:embed frontend/*
var assets embed.FS

// Injected at build time via:
//
//	go build -ldflags="-X main.clientID=xxx -X main.clientSecret=yyy" .
var (
	clientID     string
	clientSecret string
)

// Config holds optional settings loaded from config.yaml.
type Config struct {
	OAuthPorts []int `yaml:"oauth_ports"`
}

func main() {
	// Always work relative to the binary's own directory.
	// Skip chdir for temp binaries (Wails binding generation builds to /tmp).
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if !isTempDir(dir) {
			if err := os.Chdir(dir); err != nil {
				slog.Warn("chdir to binary directory", "error", err)
			}
		}
	}

	var cfg Config
	if data, err := os.ReadFile("config.yaml"); err == nil {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			slog.Error("invalid config.yaml", "error", err)
			os.Exit(1)
		}
	}

	oauthPorts := cfg.OAuthPorts
	if len(oauthPorts) == 0 {
		oauthPorts = server.DefaultOAuthPorts
	}

	srv, err := server.New(server.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		OAuthPorts:   oauthPorts,
	})
	if err != nil {
		slog.Error("init server", "error", err)
		os.Exit(1)
	}

	frontendFS, err := fs.Sub(assets, "frontend")
	if err != nil {
		slog.Error("load frontend assets", "error", err)
		os.Exit(1)
	}

	if err := wails.Run(&options.App{
		Title:     "TwitchPredict",
		Width:     900,
		Height:    700,
		MinWidth:  560,
		MinHeight: 400,
		AssetServer: &assetserver.Options{
			Assets:  frontendFS,
			Handler: srv.Handler(),
		},
		Bind:          []any{srv},
		OnStartup:     srv.OnStartup,
		OnShutdown:    srv.OnShutdown,
		OnBeforeClose: srv.OnBeforeClose,
	}); err != nil {
		slog.Error("wails", "error", err)
		os.Exit(1)
	}
}

// isTempDir returns true if the path is inside a system temp directory.
// Wails binding generation compiles the binary into /tmp, and we must not
// chdir there because wails.Run() expects the project working directory.
func isTempDir(dir string) bool {
	tmp := os.TempDir()
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	if resolved, err := filepath.EvalSymlinks(tmp); err == nil {
		tmp = resolved
	}
	return strings.HasPrefix(dir, tmp)
}
