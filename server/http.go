package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jorenkoyen/go-logger"
	"github.com/jorenkoyen/go-logger/log"
	"github.com/jorenkoyen/picque/model"
	"github.com/jorenkoyen/picque/service"
)

type Server struct {
	logger   *logger.Logger
	mux      *Mux
	srv      *http.Server
	staticFs http.FileSystem

	uploadService *service.UploadService
}

// NewServer creates a new HTTP server for handling UI serving and API requests.
func NewServer(staticDir string, uploadService *service.UploadService) *Server {
	s := &Server{
		logger: log.WithName("server"),
		mux:    NewMux(),

		staticFs:      http.Dir(staticDir),
		uploadService: uploadService,
	}

	s.logger.Tracef("Serving web files from directory=%s", staticDir)
	s.mux.Handle("/", s.handleServeStatic)
	s.mux.Handle("POST /api/upload", s.handleUploadFile)
	s.mux.Handle("GET /api/images/{filename}", s.handleGetImage)
	s.mux.Handle("GET /api/images", s.handleListImages)
	s.mux.HandleError(s.handleError)

	return s
}

// Start will start listing on the specified address for HTTP requests.
func (s *Server) Start(ctx context.Context, addr string) error {
	s.srv = &http.Server{
		Addr:    addr,
		Handler: s.mux,
	}

	// Channel to capture server startup errors
	errChan := make(chan error, 1)

	go func() {
		s.logger.Infof("Starting HTTP server on addr=%s", addr)
		if err := s.srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			// Non-graceful error
			errChan <- err
		}
		close(errChan)
	}()

	select {
	case <-ctx.Done():
		// Context cancelled → shutdown server gracefully
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.logger.Debug("Gracefully shutting down HTTP server")
		return s.srv.Shutdown(shutdownCtx)
	case err := <-errChan:
		return err
	}
}

func (s *Server) handleError(w http.ResponseWriter, r *http.Request, err error) {
	type response struct {
		Reason string `json:"reason"`
		Status int    `json:"status"`
	}

	res := &response{
		Reason: err.Error(),
		Status: http.StatusBadRequest,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.Status)
	_ = json.NewEncoder(w).Encode(res)
}

func (s *Server) handleServeStatic(w http.ResponseWriter, r *http.Request) error {
	http.FileServer(s.staticFs).ServeHTTP(w, r)
	return nil
}

func (s *Server) handleUploadFile(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	contentType := r.Header.Get("Content-Type")
	imageType, err := model.DetectImageTypeFromMime(contentType)
	if err != nil {
		s.logger.Warningf("Client tried to upload unsupported image type (type=%s, rsn=%v)", contentType, err)
		return err
	}

	defer r.Body.Close() // make sure to close request body
	err = s.uploadService.Upload(ctx, r.Body, imageType)
	if err != nil {
		return err
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"success": true}`))
	return nil
}

func (s *Server) handleGetImage(w http.ResponseWriter, r *http.Request) error {
	filename := r.PathValue("filename")
	f, err := s.uploadService.GetImage(r.Context(), filename)
	if err != nil {
		s.logger.Warningf("Failed to retrieve image with name=%s: %v", filename, err)
		return err
	}

	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		s.logger.Warningf("Failed to retrieve image stats (filename=%s): %v", filename, err)
		return err
	}

	http.ServeContent(w, r, stat.Name(), stat.ModTime(), f)
	return nil
}

func (s *Server) handleListImages(w http.ResponseWriter, r *http.Request) error {
	photos, err := s.uploadService.GetImageList(r.Context())
	if err != nil {
		s.logger.Warningf("Failed to get images: %v", err)
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(photos)
	return nil
}
