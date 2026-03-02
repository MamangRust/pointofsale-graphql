package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/MamangRust/pointofsalegraphql/internal/cache"
	"github.com/MamangRust/pointofsalegraphql/internal/graph"
	"github.com/MamangRust/pointofsalegraphql/internal/middlewares"
	"github.com/MamangRust/pointofsalegraphql/internal/repository"
	"github.com/MamangRust/pointofsalegraphql/internal/service"
	"github.com/MamangRust/pointofsalegraphql/pkg/auth"
	"github.com/MamangRust/pointofsalegraphql/pkg/database"
	db "github.com/MamangRust/pointofsalegraphql/pkg/database/schema"
	"github.com/MamangRust/pointofsalegraphql/pkg/database/seeder"
	"github.com/MamangRust/pointofsalegraphql/pkg/dotenv"
	"github.com/MamangRust/pointofsalegraphql/pkg/hash"
	"github.com/MamangRust/pointofsalegraphql/pkg/logger"
	"github.com/MamangRust/pointofsalegraphql/pkg/observability"
	"github.com/MamangRust/pointofsalegraphql/pkg/otel"
	"github.com/MamangRust/pointofsalegraphql/pkg/resilience"
	"github.com/MamangRust/pointofsalegraphql/pkg/upload_image"
	"github.com/grafana/pyroscope-go"
	"github.com/redis/go-redis/v9"

	"github.com/spf13/viper"
	"github.com/vektah/gqlparser/v2/ast"
	"go.uber.org/zap"
)

const defaultPort = "8080"

const (
	monitoringInterval     = 30 * time.Second
	cleanupInterval        = 120 * time.Second
	cacheRefCountThreshold = 500

	shutdownTimeout = 30 * time.Second

	redisDialTimeout  = 5 * time.Second
	redisReadTimeout  = 3 * time.Second
	redisWriteTimeout = 3 * time.Second
	redisPoolSize     = 10
	redisMinIdleConns = 3
)

type Server struct {
	Logger         logger.LoggerInterface
	DB             *db.Queries
	TokenManager   *auth.Manager
	Services       *service.Service
	Resolver       *graph.Resolver
	Ctx            context.Context
	Cancel         context.CancelFunc
	Port           string
	CacheStore     *cache.CacheStore
	Redis          *redis.Client
	Telemetry      *otel.Telemetry
	monitoringDone <-chan struct{}
	cleanupDone    <-chan struct{}
}

type Config struct {
	ServiceName    string
	ServiceVersion string
	Environment    string
	OtelEndpoint   string
}

func NewServer(cfg *Config) (*Server, error) {
	if _, err := pyroscope.Start(pyroscope.Config{
		ApplicationName: "server",
		ServerAddress:   os.Getenv("PYROSCOPE_SERVER"),
		ProfileTypes: []pyroscope.ProfileType{
			pyroscope.ProfileCPU,
			pyroscope.ProfileAllocObjects,
			pyroscope.ProfileAllocSpace,
			pyroscope.ProfileInuseObjects,
			pyroscope.ProfileInuseSpace,
		},
		Tags: map[string]string{
			"service": "grpc-server",
			"env":     os.Getenv("ENV"),
			"version": os.Getenv("VERSION"),
		},
	}); err != nil {
		log.Fatal("Failed to initialize pyroscope: ", err)
	}

	if cfg == nil {
		cfg = &Config{
			ServiceName:    "ecommerce-server",
			ServiceVersion: "1.0.0",
			Environment:    getEnv("ENVIRONMENT", "production"),
			OtelEndpoint:   getEnv("OTEL_ENDPOINT", "otel-collector:4317"),
		}
	}

	telemetry, err := initTelemetry(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize telemetry: %w", err)
	}

	cacheMetrics, err := observability.NewCacheMetrics("cache")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize cache metrics: %w", err)
	}

	appLogger, err := logger.NewLogger(cfg.ServiceName, telemetry.GetLogger())
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	if err := dotenv.Viper(); err != nil {
		appLogger.Fatal("Failed to load .env file", zap.Error(err))
	}

	tokenManager, err := auth.NewManager(viper.GetString("SECRET_KEY"), appLogger)
	if err != nil {
		appLogger.Fatal("Failed to create token manager", zap.Error(err))
	}

	conn, err := database.NewClient(appLogger)
	if err != nil {
		appLogger.Fatal("Failed to connect to database", zap.Error(err))
	}
	queries := db.New(conn)

	ctx, cancel := context.WithCancel(context.Background())

	redisClient, err := initRedisServer(ctx, appLogger)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to initialize Redis: %w", err)
	}

	cacheStore := cache.NewCacheStore(redisClient, appLogger, cacheMetrics)

	hashing := hash.NewHashingPassword()

	services := service.NewService(service.Deps{
		Repositories: repository.NewRepositories(queries),
		Hash:         hashing,
		Token:        tokenManager,
		Logger:       appLogger,
		Cache:        cacheStore,
	})

	// perm := permission.NewPermission(services.Role, services.Merchant)
	upload_image := upload_image.NewImageUpload(appLogger)

	resolver := graph.NewResolver(services, upload_image, appLogger)

	if err := runSeederIfEnabled(ctx, queries, hashing, appLogger); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to run seeder: %w", err)
	}

	port := viper.GetString("PORT")
	if port == "" {
		port = defaultPort
	}

	monitoringDone := spawnMonitoringTask(ctx, cacheStore)
	cleanupDone := spawnCleanupTask(ctx, cacheStore)

	return &Server{
		Logger:         appLogger,
		DB:             queries,
		TokenManager:   tokenManager,
		Services:       services,
		Resolver:       resolver,
		Ctx:            ctx,
		Cancel:         cancel,
		Port:           port,
		CacheStore:     cacheStore,
		Redis:          redisClient,
		Telemetry:      telemetry,
		monitoringDone: monitoringDone,
		cleanupDone:    cleanupDone,
	}, nil
}

func (s *Server) Run() error {
	s.Logger.Debug("Starting GraphQL server", zap.String("port", s.Port))

	srv := handler.New(graph.NewExecutableSchema(graph.Config{
		Resolvers: s.Resolver,
	}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})
	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))
	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	resilienceMiddleware := s.initResilience()
	authMiddleware := middlewares.AuthMiddleware(s.TokenManager, s.Logger)
	handlerChain := resilienceMiddleware.Middleware()(authMiddleware(srv))

	mux := http.NewServeMux()
	mux.Handle("/", playground.Handler("GraphQL Playground", "/query"))
	mux.Handle("/query", handlerChain)

	server := &http.Server{
		Addr:    ":" + s.Port,
		Handler: mux,
	}

	s.Logger.Info("GraphQL Playground running", zap.String("url", "http://localhost:"+s.Port))

	idleConnsClosed := make(chan struct{})
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, syscall.SIGINT, syscall.SIGTERM)
		<-sigint

		s.Logger.Info("Received shutdown signal, shutting down...")

		s.Cancel()
		<-s.monitoringDone
		<-s.cleanupDone

		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			s.Logger.Error("HTTP server shutdown error", zap.Error(err))
		}

		close(idleConnsClosed)
	}()

	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}

	<-idleConnsClosed
	s.Logger.Info("Server stopped")
	return nil
}

func (s *Server) initResilience() *middlewares.ResilienceMiddleware {
	return middlewares.NewResilienceMiddleware(
		resilience.NewLoadMonitor(),
		resilience.NewCircuitBreaker(100, 10, s.Logger),
		resilience.NewRequestLimiter(800, s.Logger),
	)
}

func (s *Server) Cleanup() {
	s.Logger.Info("Cleaning up resources...")

	if s.Redis != nil {
		if err := s.Redis.Close(); err != nil {
			s.Logger.Error("Failed to close Redis connection", zap.Error(err))
		} else {
			s.Logger.Info("Redis connection closed")
		}
	}

	if s.Telemetry != nil {
		if err := s.Telemetry.Shutdown(context.Background()); err != nil {
			s.Logger.Error("Failed to shutdown telemetry", zap.Error(err))
		} else {
			s.Logger.Info("Telemetry shutdown successfully")
		}
	}

	s.Logger.Info("Cleanup completed")
}

func initTelemetry(cfg *Config) (*otel.Telemetry, error) {
	telemetry := otel.NewTelemetry(otel.Config{
		ServiceName:            cfg.ServiceName,
		ServiceVersion:         cfg.ServiceVersion,
		Environment:            cfg.Environment,
		Endpoint:               cfg.OtelEndpoint,
		Insecure:               true,
		EnableRuntimeMetrics:   true,
		RuntimeMetricsInterval: 15 * time.Second,
	})

	if err := telemetry.Init(context.Background()); err != nil {
		return nil, err
	}

	return telemetry, nil
}

func initRedisServer(ctx context.Context, appLogger logger.LoggerInterface) (*redis.Client, error) {
	addr := fmt.Sprintf("%s:%s", viper.GetString("REDIS_HOST_SERVER"), viper.GetString("REDIS_PORT_SERVER"))

	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     viper.GetString("REDIS_PASSWORD_SERVER"),
		DB:           viper.GetInt("REDIS_DB_SERVER"),
		DialTimeout:  redisDialTimeout,
		ReadTimeout:  redisReadTimeout,
		WriteTimeout: redisWriteTimeout,
		PoolSize:     redisPoolSize,
		MinIdleConns: redisMinIdleConns,
	})

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		return nil, fmt.Errorf("failed to ping Redis at %s: %w", addr, err)
	}

	appLogger.Info("Redis connection established",
		zap.String("addr", addr),
		zap.Int("db", viper.GetInt("REDIS_DB_SERVER")),
	)

	return client, nil
}

func runSeederIfEnabled(ctx context.Context, queries *db.Queries, hasher hash.HashPassword, appLogger logger.LoggerInterface) error {
	if viper.GetString("DB_SEEDER") != "true" {
		return nil
	}

	appLogger.Info("Running database seeder")

	s := seeder.NewSeeder(seeder.Deps{
		Db:     queries,
		Hash:   hasher,
		Ctx:    ctx,
		Logger: appLogger,
	})

	if err := s.Run(); err != nil {
		return err
	}

	appLogger.Info("Database seeding completed successfully")
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func spawnMonitoringTask(ctx context.Context, cacheStore *cache.CacheStore) <-chan struct{} {
	done := make(chan struct{})

	go func() {
		defer close(done)

		ticker := time.NewTicker(monitoringInterval)
		defer ticker.Stop()

		cacheStore.Logger.Info("Cache monitoring task started",
			zap.Duration("interval", monitoringInterval),
		)

		for {
			select {
			case <-ctx.Done():
				cacheStore.Logger.Info("Cache monitoring task stopped")
				return
			case <-ticker.C:
				monitorCache(ctx, cacheStore)
			}
		}
	}()

	return done
}

func monitorCache(ctx context.Context, cacheStore *cache.CacheStore) {
	refCount := cacheStore.GetRefCount()

	stats, err := cacheStore.GetStats(ctx)
	if err != nil {
		cacheStore.Logger.Error("Failed to get cache stats", zap.Error(err))
		return
	}

	logLevel := zap.InfoLevel
	if refCount > cacheRefCountThreshold {
		logLevel = zap.WarnLevel
	}

	if ce := cacheStore.Logger.Check(logLevel, "Cache statistics"); ce != nil {
		ce.Write(
			zap.Int64("ref_count", refCount),
			zap.Int64("total_keys", stats.TotalKeys),
			zap.Float64("hit_rate", stats.HitRate),
			zap.String("memory_used", stats.MemoryUsedHuman),
			zap.Bool("high_ref_count", refCount > cacheRefCountThreshold),
		)
	}
}

func spawnCleanupTask(ctx context.Context, cacheStore *cache.CacheStore) <-chan struct{} {
	done := make(chan struct{})

	go func() {
		defer close(done)

		ticker := time.NewTicker(cleanupInterval)
		defer ticker.Stop()

		cacheStore.Logger.Info("Cache cleanup task started",
			zap.Duration("interval", cleanupInterval),
		)

		for {
			select {
			case <-ctx.Done():
				cacheStore.Logger.Info("Cache cleanup task stopped")
				return
			case <-ticker.C:
				cleanupCache(ctx, cacheStore)
			}
		}
	}()

	return done
}

func cleanupCache(ctx context.Context, cacheStore *cache.CacheStore) {
	cacheStore.Logger.Info("Starting periodic cache cleanup")

	statsBefore, err := cacheStore.GetStats(ctx)
	if err != nil {
		cacheStore.Logger.Error("Failed to get cache stats before cleanup", zap.Error(err))
		statsBefore = nil
	}

	scanned, err := cacheStore.ClearExpired(ctx)
	if err != nil {
		cacheStore.Logger.Error("Cache cleanup failed", zap.Error(err))
		return
	}

	statsAfter, err := cacheStore.GetStats(ctx)
	if err != nil {
		cacheStore.Logger.Error("Failed to get cache stats after cleanup", zap.Error(err))
		statsAfter = nil
	}

	logFields := []zap.Field{
		zap.Int64("scanned_keys", scanned),
		zap.Int64("ref_count", cacheStore.GetRefCount()),
	}

	if statsBefore != nil && statsAfter != nil {
		logFields = append(logFields,
			zap.Int64("keys_before", statsBefore.TotalKeys),
			zap.Int64("keys_after", statsAfter.TotalKeys),
			zap.Int64("keys_removed", statsBefore.TotalKeys-statsAfter.TotalKeys),
			zap.String("memory_before", statsBefore.MemoryUsedHuman),
			zap.String("memory_after", statsAfter.MemoryUsedHuman),
		)
	}

	cacheStore.Logger.Info("Cache cleanup completed", logFields...)
}
