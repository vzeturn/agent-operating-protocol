package shop

import (
	"io"
	"net/http"
)

// Store keeps the files of the customers.
type Store interface {
	Save(user, name string, data []byte) error
}

// Upload takes the file in the body of a request and gives it to the store.
func Upload(s Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "error", http.StatusBadRequest)
			return
		}
		if err := s.Save(r.Header.Get("X-User"), r.URL.Query().Get("name"), data); err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		w.WriteHeader(http.StatusCreated)
	})
}
