package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"toubao/server/internal/http"
	"toubao/server/internal/notify"
	"toubao/server/internal/router"
	"toubao/server/internal/store"
)

func main() {
	port := os.Getenv("TOUBAO_SERVER_PORT")
	if port == "" {
		port = "8088"
	}
	dataPath := os.Getenv("TOUBAO_DATA_FILE")
	if dataPath == "" {
		dataPath = "./data/toubao.db"
	}
	uploadDir := os.Getenv("TOUBAO_UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./data/uploads"
	}
	endpoints := map[string]string{"sms": os.Getenv("TOUBAO_SMS_WEBHOOK_URL"), "wecom": os.Getenv("TOUBAO_WECOM_WEBHOOK_URL")}
	dataStore := store.New(dataPath)
	httpapi.SetAuthStore(dataStore)
	handler := &httpapi.Handler{Store: dataStore, UploadDir: uploadDir, Notifier: notify.New(endpoints)}
	server := &http.Server{Addr: "0.0.0.0:" + port, Handler: router.New(handler)}
	log.Printf("toubao server listening on :%s", port)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("toubao server stopped: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("toubao server shutdown: %v", err)
	}
}
