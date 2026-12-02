package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/ai-studio-sdk-lab/backend/internal/lab"
	"example.com/ai-studio-sdk-lab/backend/internal/mockfnf"
	workflow "example.com/ai-studio-sdk-lab/backend/internal/workflow"
)

func main() {
	configPath := flag.String("config", "../config.local.json", "new local FnF config")
	mock := flag.Bool("mock", false, "use local TLS FnF fixture; no cloud calls")
	static := flag.String("static", "../frontend/dist", "built frontend directory")
	flag.Parse()
	var cfg lab.Config
	if *mock {
		cfg = lab.Config{Listen: "127.0.0.1:8088", Region: "cn-hangzhou", WidgetVersion: lab.DefaultWidgetVersion}
	} else {
		var err error
		cfg, err = lab.LoadConfig(*configPath)
		if err != nil {
			log.Fatal(err)
		}
	}
	sdkCfg := cfg.SDKConfig()
	if *mock {
		_, fake := mockfnf.New()
		defer fake.Close()
		sdkCfg.Endpoint = mockfnf.Host(fake)
		sdkCfg.AccessKeyID = "mock-id"
		sdkCfg.AccessKeySecret = "mock-secret"
		sdkCfg.HTTPClient = fake.Client()
		cfg.Endpoint = "local mock FnF (no cloud calls)"
	}
	host, _, err := net.SplitHostPort(cfg.Listen)
	if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		log.Fatal("listen must be a loopback IP:port, e.g. 127.0.0.1:8088")
	}
	sdk, err := workflow.NewClient(sdkCfg)
	if err != nil {
		log.Fatal(err)
	}
	bridge, err := lab.NewDebugBridge(sdkCfg)
	if err != nil {
		log.Fatal(err)
	}
	var resources *lab.ResourceBridge
	if !*mock {
		resources, err = lab.NewResourceBridge(cfg)
		if err != nil {
			log.Fatal(err)
		}
	}
	api := (&lab.Server{SDK: sdk, Debug: bridge, Resources: resources, Config: cfg, Mock: *mock}).Handler()
	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	mux.Handle("/data/", api)
	mux.Handle("/tool/sse/", api)
	// The published widget can preload its resource list before apiBase has
	// initialized. Keep this narrow legacy path local as well.
	mux.Handle("/developer/resources/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clone := r.Clone(r.Context())
		u := *r.URL
		u.Path = "/api" + u.Path
		clone.URL = &u
		api.ServeHTTP(w, clone)
	}))
	mux.Handle("/", http.FileServer(http.Dir(*static)))
	server := &http.Server{Addr: cfg.Listen, Handler: mux, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 90 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(c)
	}()
	fmt.Printf("Workflow AI Studio: http://%s\n", cfg.Listen)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
