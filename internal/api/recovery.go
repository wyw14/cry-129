package api

import (
	"fmt"
	"net/http"
)

func (s *Server) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				writeError(writer, http.StatusInternalServerError, fmt.Errorf("request failed"))
			}
		}()
		next.ServeHTTP(writer, request)
	})
}
