package shop

import (
	"errors"
	"net/http"
	"net/url"
)

// Remote asks the login service.
type Remote struct {
	URL    string
	Client *http.Client
}

// Check implements Backend.
func (b Remote) Check(r Request) error {
	q := url.Values{"user": {r.UserID}, "token": {r.Token}}
	req, err := http.NewRequest(http.MethodPost, b.URL+"/check?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(r.UserID, r.Password)
	resp, err := b.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New("login service: " + resp.Status)
	}
	return nil
}
