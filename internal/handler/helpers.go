package handler

import (
	"encoding/json"
	"io"
	"net/http"
)

func readAll(r io.Reader) ([]byte, error) {
	return io.ReadAll(r)
}

func decodeJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}
