package middleware

import (
	"log"
	"net/http"

	"github.com/elzidanecodes/Task-Management/internal/response"
)

func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		defer func() {
			if err := recover(); err != nil {

				log.Printf("PANIC: %v", err)

				response.WriteJSON(w, http.StatusInternalServerError, response.APIResponse{
					Status:  "error",
					Message: "internal server error",
				})
			}
		}()

		next.ServeHTTP(w, r)
	})
}