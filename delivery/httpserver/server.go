package httpserver

import (
	"fmt"
	"game-app/config"
	"game-app/delivery/httpserver/backofficeuserhanler"
	"game-app/delivery/httpserver/matchinghandler"
	"game-app/delivery/httpserver/userhandler"
	"game-app/logger"
	"game-app/pkg/metrics"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

type HTTPServer struct {
	Router            *echo.Echo
	config            config.Config
	userHandler       userhandler.Handler
	backOfficeHandler backofficeuserhanler.Handler
	matchingHandler   matchinghandler.Handler
}

func New(config config.Config, userHandler userhandler.Handler,
	backOfficeHandler backofficeuserhanler.Handler, matchinghandler matchinghandler.Handler) *HTTPServer {
	return &HTTPServer{
		Router:            echo.New(),
		config:            config,
		userHandler:       userHandler,
		backOfficeHandler: backOfficeHandler,
		matchingHandler:   matchinghandler,
	}
}

func (s *HTTPServer) Serve() {

	// Middleware
	s.Router.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:           true,
		LogStatus:        true,
		LogHost:          true,
		LogRemoteIP:      true,
		LogRequestID:     true,
		LogMethod:        true,
		LogContentLength: true,
		LogResponseSize:  true,
		LogLatency:       true,
		LogError:         true,
		LogProtocol:      true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			errMsg := ""
			if v.Error != nil {
				errMsg = v.Error.Error()
			}
			logger.Logger.Named("HTTPServer").Info(
				"request",
				zap.String("request_id", v.RequestID),
				zap.String("host", v.Host),
				zap.String("content_length", v.ContentLength),
				zap.String("protocol", v.Protocol),
				zap.String("method", v.Method),
				zap.Duration("latency", v.Latency),
				zap.String("error", errMsg),
				zap.String("remote_ip", v.RemoteIP),
				zap.Int64("response_size", v.ResponseSize),
				zap.String("uri", v.URI),
				zap.Int("status", v.Status),
			)

			return nil
		},
	}))
	s.Router.Use(middleware.RequestID())
	s.Router.Use(middleware.Recover())

	// Routes
	s.Router.GET("/health-check", s.healthCheckHandler)
	s.Router.GET("/metrics", metrics.PromHandler)

	s.userHandler.SetRoutes(s.Router)
	s.backOfficeHandler.SetRoutes(s.Router)
	s.matchingHandler.SetRoutes(s.Router)

	// Start server
	s.Router.Logger.Fatal(s.Router.Start(fmt.Sprintf(":%d", s.config.HTTPServerConfig.Port)))

}

func (s *HTTPServer) healthCheckHandler(c echo.Context) error {
	metrics.Metrics.HealthCheckCounter.Inc()
	return c.JSON(http.StatusOK, echo.Map{"status": "ok"})
}
