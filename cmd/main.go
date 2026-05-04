package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"Report/handler"
)

func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("GET /test/order/{id}/report", handler.ShowHtmlHandler)
	mux.HandleFunc("GET /order/{id}/report", handler.OrderReportHandler)

	fileServer := http.FileServer(http.Dir("../static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT)

	go func() {
		fmt.Println("http://localhost:8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Println("Server error")
		}
	}()

	<-done
	fmt.Println("Stopping the server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		fmt.Println("Shutdown error")
	} else {
		fmt.Println("The server is stopped")
	}
}
