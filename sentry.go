package mantra

import (
	"net/http"

	sentryhttp "github.com/getsentry/sentry-go/http"
)

// WithSentry reports panics in h to Sentry (or Tindra, which takes the Sentry protocol), and puts a hub
// carrying the request on its context for anything further in to report with. it re-panics so negroni's
// recovery still answers the request. with sentry.Init never called it reports nothing
func WithSentry(h http.Handler) http.Handler {
	return sentryhttp.New(sentryhttp.Options{Repanic: true}).Handle(h)
}
