// Package admission limits active handlers across one or more HTTP routes.
package admission

import "net/http"

type Pool chan struct{}

func New(limit int) Pool {
	if limit == 0 {
		return nil
	}
	return make(Pool, limit)
}

func (slots Pool) Wrap(next http.Handler, reject func(http.ResponseWriter)) http.Handler {
	if slots == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
			next.ServeHTTP(w, r)
		default:
			reject(w)
		}
	})
}
