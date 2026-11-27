package main

import (
	"net/http"
	"os"
	"time"

	"dtt-assessment/internal/config"
	"dtt-assessment/internal/csvstore"
	"dtt-assessment/internal/handlers"
	"dtt-assessment/internal/middleware"
	"dtt-assessment/internal/ml"
	"dtt-assessment/internal/reco"
	"dtt-assessment/internal/repo"
	"dtt-assessment/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg := config.Load()
	setupLogger(cfg.LogLevel)

	store, err := repo.NewFileStore(cfg.DataDir)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to initialize file store")
	}
	historyPaths := []string{
		"data/balho_2022.csv",
		"data/balho_2023.csv",
		"data/balho_2024.csv",
	}
	engineStore, err := csvstore.LoadBalho(historyPaths, "")
	if err != nil {
		log.Error().Err(err).Msg("failed to load balho csvs, fallback to store-based recommendations")
	}
	var engine *reco.Engine
	if err == nil {
		engine = &reco.Engine{Store: engineStore}
	}

	modelPath := "data/runtime/admission_model.json"
	admissionModel, err := ml.LoadAdmissionModel(modelPath)
	if err != nil {
		log.Warn().Err(err).Msg("admission model not found, training from historical balho data")
		admissionModel, err = ml.TrainAdmissionModel(historyPaths)
		if err != nil {
			log.Error().Err(err).Msg("failed to train admission model, fallback to legacy recommendation")
		} else if err := admissionModel.Save(modelPath); err != nil {
			log.Warn().Err(err).Msg("failed to save admission model")
		} else {
			log.Info().Str("model", modelPath).Msg("admission model trained and saved")
		}
	} else {
		log.Info().Str("model", modelPath).Msg("admission model loaded")
	}

	svc := service.New(store, engine, admissionModel)
	freeRangesByYear, err := service.LoadFreeAdmissionRangesByYear(historyPaths)
	if err != nil {
		log.Warn().Err(err).Msg("failed to load free-admission score ranges")
	} else {
		svc.FreeRangesByYear = freeRangesByYear
		log.Info().Int("majors", len(freeRangesByYear)).Msg("loaded free-admission score ranges")
	}
	h := handlers.New(svc)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS(cfg.CorsOrigins))
	r.Use(requestLogger())
	adminAuth := basicAuth(cfg.AdminUser, cfg.AdminPass)

	r.Static("/static", "./static")
	r.Static("/data", "./data")
	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.File("./static/index.html")
	})
	r.GET("/result.html", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.File("./static/result.html")
	})
	r.GET("/test.html", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.File("./static/test.html")
	})
	r.GET("/admin.html", adminAuth, func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.File("./static/admin.html")
	})

	h.Register(r, adminAuth)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	log.Info().Str("port", cfg.Port).Msg("server started")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("server stopped")
	}
}

func setupLogger(level string) {
	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		lvl = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(lvl)
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339})
}

func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Info().
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Int("status", c.Writer.Status()).
			Dur("latency", time.Since(start)).
			Msg("request")
	}
}

func basicAuth(user, pass string) gin.HandlerFunc {
	realm := `Basic realm="DTT Admin"`
	return func(c *gin.Context) {
		// Reuse existing admin session to avoid repeated auth popups on refresh.
		if v, err := c.Cookie("dtt_admin_auth"); err == nil && v == "1" {
			c.Next()
			return
		}

		u, p, ok := c.Request.BasicAuth()
		if !ok || u != user || p != pass {
			c.Header("WWW-Authenticate", realm)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		// Keep admin session for 8 hours.
		c.SetCookie("dtt_admin_auth", "1", 8*60*60, "/", "", false, true)
		c.Next()
	}
}
