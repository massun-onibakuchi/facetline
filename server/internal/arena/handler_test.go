package arena

import "net/http"

// handler serves whichever arena is running.
func handler(current func() *Arena, house bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current().Handler(Entrance{House: house}).ServeHTTP(w, r)
	})
}
