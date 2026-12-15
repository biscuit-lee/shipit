package httpjson

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

const maxBytes = 1 << 20

func Decode(w http.ResponseWriter, r *http.Request, dst any) error {
	if r.ContentLength > maxBytes {
		return &http.MaxBytesError{Limit: maxBytes}
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	return DecodeOne(r.Body, dst)
}

func DecodeOne(r io.Reader, dst any) error {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		if err != nil {
			return err
		}
		return errors.New("expected a single JSON object")
	}
	return nil
}

func Error(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func Read(w http.ResponseWriter, r *http.Request, dst any) bool {
	err := Decode(w, r, dst)
	if err == nil {
		return true
	}
	var size *http.MaxBytesError
	if errors.As(err, &size) {
		Error(w, 413, "BODY_TOO_LARGE", "Request exceeds 1 MiB.")
	} else {
		Error(w, 400, "INVALID_REQUEST", "Invalid JSON or field value. Use whole grams for weights.")
	}
	return false
}
