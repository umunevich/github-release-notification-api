package midleware

// import (
// 	"net/http"
// )

// type responseWriter struct {
// 	http.ResponseWriter
// 	written bool
// }

// func (w *responseWriter) WriteHeader(statusCode int) {
// 	w.written = true
// 	w.ResponseWriter.WriteHeader(statusCode)
// }

// func ErrorHandler(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		rec := &responseWriter{ResponseWriter: w}

// 		next.ServeHTTP(rec, r)

// 		if rec.written {
// 			return
// 		}

// 		if errVal := r.Context().Value("error"); errVal != nil {
// 			err := errVal.(error)
// 			writeError(w, err)
// 		}
// 	})
// }
