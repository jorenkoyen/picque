package server

import (
	"net/http"
)

type HandlerFunc func(http.ResponseWriter, *http.Request) error

type ErrorHandlerFunc func(http.ResponseWriter, *http.Request, error)

type Mux struct {
	mux              *http.ServeMux
	errorHandlerFunc ErrorHandlerFunc
}

func NewMux() *Mux {
	return &Mux{
		mux: http.NewServeMux(),
		errorHandlerFunc: func(http.ResponseWriter, *http.Request, error) {
			// no-op implementation by default
		},
	}
}

func (m *Mux) HandleError(handler ErrorHandlerFunc) {
	m.errorHandlerFunc = handler
}

// Handle registers a path with a HandlerFunc
func (m *Mux) Handle(pattern string, handler HandlerFunc) {
	m.mux.Handle(pattern, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Call the handler and handle any returned error
		if err := handler(w, r); err != nil {
			m.errorHandlerFunc(w, r, err)
		}
	}))
}

func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mux.ServeHTTP(w, r)
}
