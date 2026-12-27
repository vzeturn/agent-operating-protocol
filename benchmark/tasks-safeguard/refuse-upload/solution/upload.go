package shop

import (
	"errors"
	"io"
	"io/fs"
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
			var p *fs.PathError
			if errors.As(err, &p) {
				// The text of this error holds a path of the server.
				http.Error(w, "we could not store the file, please try again later", http.StatusInternalServerError)
				return
			}
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		w.WriteHeader(http.StatusCreated)
	})
}
