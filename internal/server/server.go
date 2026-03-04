package server

import (
	"context"
	"embed"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

// Assets are kept under internal/server/web so go:embed patterns are valid.

//go:embed web/templates/*.html
var templatesFS embed.FS

//go:embed web/static/* web/static/css/* web/static/js/* web/static/images/* web/static/images/screens/*
var staticFS embed.FS

type Server struct {
	Engine *gin.Engine
	http   *http.Server
}

func New() (*Server, error) {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), SecurityHeaders(), gzip.Gzip(gzip.DefaultCompression))

	tmpl, err := loadTemplates()
	if err != nil {
		return nil, err
	}
	r.SetHTMLTemplate(tmpl)

	staticSub, err := fs.Sub(staticFS, "web/static")
	if err != nil {
		return nil, err
	}
	r.StaticFS("/static", http.FS(staticSub))

	r.GET("/robots.txt", func(c *gin.Context) {
		c.Header("Content-Type", "text/plain; charset=utf-8")
		c.FileFromFS("robots.txt", http.FS(staticSub))
	})

	r.GET("/sitemap.xml", func(c *gin.Context) {
		c.Header("Content-Type", "application/xml; charset=utf-8")
		c.FileFromFS("sitemap.xml", http.FS(staticSub))
	})


	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})

	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", gin.H{
			"Title":       "dbcareteam",
			"Description": "A premium challenge-based health tracker with daily check-ins, accountability, and AI insights.",
		})
	})

	r.GET("/privacy", func(c *gin.Context) { c.HTML(200, "privacy.html", gin.H{"Title": "Privacy • dbcareteam"}) })
	r.GET("/terms", func(c *gin.Context) { c.HTML(200, "terms.html", gin.H{"Title": "Terms • dbcareteam"}) })

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	return &Server{Engine: r, http: srv}, nil
}

func (s *Server) Run(addr string) error {
	s.http.Addr = addr
	return s.http.ListenAndServe()
}

func loadTemplates() (*template.Template, error) {
	t := template.New("")
	entries, err := templatesFS.ReadDir("web/templates")
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		b, err := templatesFS.ReadFile("web/templates/" + e.Name())
		if err != nil {
			return nil, err
		}
		_, err = t.New(e.Name()).Parse(string(b))
		if err != nil {
			return nil, err
		}
	}
	return t, nil
}
