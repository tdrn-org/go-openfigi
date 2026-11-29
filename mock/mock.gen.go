// Generated from api.StrictServerInterface
package mock

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"reflect"
	"sync"

	"github.com/tdrn-org/go-openfigi/api"
)

// ErrNoMock indicates a called handler is not mocked and simply fails with this error.
var ErrNoMock = errors.New("no mock")

// Server represents a mock instance.
type Server struct {
	httpListener net.Listener
	apiURL       *url.URL
	mockHandler  any
	logger       *slog.Logger
	stoppedWG    sync.WaitGroup
	httpServer   *http.Server
}

func startMockServer(mockHandler any, baseURL string, baseRouter api.ServeMux, middlewares ...api.MiddlewareFunc) *Server {
	httpListener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		panic(err)
	}
	apiURLString := fmt.Sprintf("http://%s", httpListener.Addr().String())
	apiURL, err := url.Parse(apiURLString)
	logger := slog.Default().With(slog.String("server", apiURLString))
	if err != nil {
		panic(err)
	}
	server := &Server{
		httpListener: httpListener,
		apiURL:       apiURL,
		mockHandler:  mockHandler,
		logger:       logger,
	}
	server.setupHttpServer(baseURL, baseRouter, middlewares...)
	server.stoppedWG.Go(server.listenAndServe)
	return server
}

// APIURL gets the API URL for this mock instance.
func (s *Server) APIURL() *url.URL {
	return s.apiURL
}

// Stop stops this mock instance.
func (s *Server) Stop(ctx context.Context) {
	s.httpServer.Shutdown(ctx)
	s.stoppedWG.Wait()
}

// See [api.GetMappingValuesKey]
func (s *Server) GetMappingValuesKey(ctx context.Context, request api.GetMappingValuesKeyRequestObject) (api.GetMappingValuesKeyResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("GetMappingValuesKey")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.GetMappingValuesKeyResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.PostFilter]
func (s *Server) PostFilter(ctx context.Context, request api.PostFilterRequestObject) (api.PostFilterResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("PostFilter")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.PostFilterResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.PostMapping]
func (s *Server) PostMapping(ctx context.Context, request api.PostMappingRequestObject) (api.PostMappingResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("PostMapping")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.PostMappingResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

// See [api.PostSearch]
func (s *Server) PostSearch(ctx context.Context, request api.PostSearchRequestObject) (api.PostSearchResponseObject, error) {
	mockMethod := reflect.ValueOf(s.mockHandler).MethodByName("PostSearch")
	if mockMethod.IsValid() {
		results := mockMethod.Call([]reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(request)})
		return safeCast[api.PostSearchResponseObject](results[0], nil), safeCast[error](results[1], nil)
	}
	return nil, ErrNoMock
}

func safeCast[T any](v reflect.Value, vNil T) T {
	vInterface := v.Interface()
	if vInterface == nil {
		return vNil
	}
	return vInterface.(T)
}

func (s *Server) setupHttpServer(baseURL string, baseRouter api.ServeMux, middlewares ...api.MiddlewareFunc) {
	strictHandlerMiddlewares := []api.StrictMiddlewareFunc{
		s.logOperationMiddleware,
	}
	strictHandlerOptions := api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  s.errorHandler,
		ResponseErrorHandlerFunc: s.errorHandler,
	}
	strictHandler := api.NewStrictHandlerWithOptions(s, strictHandlerMiddlewares, strictHandlerOptions)
	handlerOptions := api.StdHTTPServerOptions{
		BaseURL:          baseURL,
		BaseRouter:       baseRouter,
		Middlewares:      middlewares,
		ErrorHandlerFunc: s.errorHandler,
	}
	handler := api.HandlerWithOptions(strictHandler, handlerOptions)
	s.httpServer = &http.Server{
		Handler: handler,
	}
}

func (s *Server) logOperationMiddleware(f api.StrictHandlerFunc, operationID string) api.StrictHandlerFunc {
	s.logger.Info("mock call", slog.String("operation", operationID))
	return f
}

func (s *Server) errorHandler(w http.ResponseWriter, r *http.Request, err error) {
	s.logger.Error("mock handler failure", slog.String("url", r.URL.String()), slog.Any("err", err))
	w.WriteHeader(http.StatusInternalServerError)
}

func (s *Server) listenAndServe() {
	s.logger.Info("http server starting...")
	err := s.httpServer.Serve(s.httpListener)
	if !errors.Is(err, http.ErrServerClosed) {
		s.logger.Error("http server failure", slog.Any("err", err))
		return
	}
	s.logger.Info("http server stopped")
}
