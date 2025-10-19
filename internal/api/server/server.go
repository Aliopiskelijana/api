package server

import (
	"context"
	"goapi/internal/api/handlers/data"
	"goapi/internal/api/middleware"
	dataService "goapi/internal/api/service/data"
	"log"
	"net/http"
	"time"
)

type Server struct {
	ctx        context.Context
	HTTPServer *http.Server
	logger     *log.Logger
}

// NewServer creates a new Server instance using the provided data service
func NewServer(ctx context.Context, ds dataService.DataService, logger *log.Logger) *Server {

	mux := http.NewServeMux()

	// mount /data (list, create, update)
	mux.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			data.GetHandler(w, r, logger, ds)
		case http.MethodPost:
			data.PostHandler(w, r, logger, ds)
		case http.MethodPut:
			data.PutHandler(w, r, logger, ds)
		default:
			http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		}
	})

	// mount /data/{id} (get one, delete)
	mux.HandleFunc("/data/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			data.GetByIDHandler(w, r, logger, ds)
		case http.MethodDelete:
			data.DeleteHandler(w, r, logger, ds)
		default:
			http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		}
	})

	// OPTIONS handler
	mux.HandleFunc("/options", func(w http.ResponseWriter, r *http.Request) {
		data.OptionsHandler(w, r)
	})

	// chain middleware: basic auth then common middleware
	var handler http.Handler = mux
	handler = middleware.ChainMiddleware(handler, middleware.BasicAuthenticationMiddleware, middleware.CommonMiddleware)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		ctx:        ctx,
		HTTPServer: srv,
		logger:     logger,
	}
}

func (s *Server) Start() error {
	s.logger.Printf("Starting server on %s\n", s.HTTPServer.Addr)
	return s.HTTPServer.ListenAndServe()
}

func (s *Server) Shutdown() error {
	s.logger.Println("Shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.HTTPServer.Shutdown(ctx)
}
