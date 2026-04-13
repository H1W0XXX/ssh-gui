package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"sshgui/internal/app"
)

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "configs/app.yaml", "path to app config")
	flag.Parse()

	application, err := app.Bootstrap(configPath)
	if err != nil {
		log.Fatalf("bootstrap failed: %v", err)
	}
	defer application.Shutdown(context.Background())

	addr := application.Config.Server.Listen
	server := &http.Server{
		Addr:              addr,
		Handler:           application.Router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	if application.Config.Server.OpenBrowser {
		go openBrowser("http://" + addr + "/hosts.html")
	}

	log.Printf("ssh-gui listening on http://%s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

func openBrowser(url string) {
	time.Sleep(400 * time.Millisecond)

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
