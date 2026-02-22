package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/lsdpls/TwitchPrediction/internal/server"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"gopkg.in/yaml.v3"
)

//go:embed frontend/*
var assets embed.FS

// Вшиваются при сборке через:
//
//	go build -ldflags="-X main.clientID=xxx -X main.clientSecret=yyy" .
var (
	clientID     string
	clientSecret string
)

type Config struct {
	Port        int    `yaml:"port"`
	RedirectURI string `yaml:"redirect_uri"`
}

func main() {
	if clientID == "" || clientSecret == "" {
		log.Fatal("binary built without credentials: use -ldflags \"-X main.clientID=... -X main.clientSecret=...\"")
	}

	// Always work relative to the binary's own directory
	if exe, err := os.Executable(); err == nil {
		_ = os.Chdir(filepath.Dir(exe))
	}

	var cfg Config
	if data, err := os.ReadFile("config.yaml"); err == nil {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			log.Fatalf("invalid config.yaml: %v", err)
		}
	}

	if cfg.Port == 0 {
		cfg.Port = 8080
	}
	if cfg.RedirectURI == "" {
		cfg.RedirectURI = fmt.Sprintf("http://localhost:%d/auth/callback", cfg.Port)
	}

	srv, err := server.New(server.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  cfg.RedirectURI,
		Port:         cfg.Port,
	})
	if err != nil {
		log.Fatalf("init server: %v", err)
	}

	frontendFS, _ := fs.Sub(assets, "frontend")

	err = wails.Run(&options.App{
		Title:     "TwitchPredict",
		Width:     900,
		Height:    700,
		MinWidth:  560,
		MinHeight: 400,
		AssetServer: &assetserver.Options{
			Assets:  frontendFS,
			Handler: srv.Handler(),
		},
		OnStartup:     srv.OnStartup,
		OnShutdown:    srv.OnShutdown,
		OnBeforeClose: srv.OnBeforeClose,
	})
	if err != nil {
		log.Fatalf("wails: %v", err)
	}
}
