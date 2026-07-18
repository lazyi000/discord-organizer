package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"discord-organizer/internal/cli"
	"discord-organizer/internal/handler"
)

const defaultPort = "8484"

func main() {
	cliMode := flag.Bool("cli", false, "Run in CLI mode (terminal interface)")
	flag.Parse()

	if *cliMode {
		cli.Run()
		return
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	router := handler.NewRouter()

	srv := &http.Server{
		Addr:         net.JoinHostPort("127.0.0.1", port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	url := "http://" + srv.Addr

	go func() {
		fmt.Printf("\n  Discord Server Organizer\n")
		fmt.Printf("  ─────────────────────────\n")
		fmt.Printf("  Rodando em: %s\n\n", url)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "erro ao iniciar servidor: %v\n", err)
			os.Exit(1)
		}
	}()

	time.Sleep(300 * time.Millisecond)

	openBrowser(url)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\nEncerrando...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	srv.Shutdown(ctx)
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

	if cmd != nil {
		cmd.Start()
	}
}
