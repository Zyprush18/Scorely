package middleware

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/Zyprush18/Scorely/helper"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(helper.InternalServError)
				json.NewEncoder(w).Encode(helper.Messages{
					Message: "Something Went Wrong",
					Errors:  "Internal Server Error",
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}
