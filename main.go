package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"os/exec"
	"runtime"
	"time"
	"github.com/lsdpls/TwitchPrediction/internal/server"

	"gopkg.in/yaml.v3"
)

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

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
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

	url := fmt.Sprintf("http://localhost:%d", cfg.Port)

	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		// Port already in use — likely a previous instance, just open the browser
		log.Printf("Port %d already in use, opening browser to existing instance", cfg.Port)
		openBrowser(url)
		return
	}

	log.Printf("TwitchPredict running at %s", url)

	go func() {
		time.Sleep(300 * time.Millisecond)
		openBrowser(url)
	}()

	if err := http.Serve(ln, srv.Handler()); err != nil {
		log.Fatalf("server: %v", err)
	}
}
