package health

import (
	"context"
	"crypto/subtle"
	"embed"

	"go.laravel.com/view"
	"go.laravel.com/web"
)

//go:embed views
var views embed.FS

func secretMatches(actual, expected string) bool {
	return actual != "" && expected != "" && subtle.ConstantTimeCompare([]byte(actual), []byte(expected)) == 1
}

func authorized(r *web.Request) bool {
	secret := From(r).config.SecretToken
	return secret == "" || secretMatches(r.Header.Get("X-Secret-Token"), secret)
}

func requestResults(r *web.Request) (*Snapshot, error) {
	h := From(r)
	if h.config.FreshResults || r.URL.Query().Has("fresh") {
		if _, err := h.Run(r, RunOptions{}); err != nil {
			return nil, err
		}
	}
	return h.Latest(r)
}

func JSONResults(r *web.Request) *web.Response {
	if !authorized(r) {
		return web.Abort(403)
	}
	return jsonResults(r)
}

func jsonResults(r *web.Request) *web.Response {
	snapshot, err := requestResults(r)
	if err != nil {
		return web.Fail(err)
	}
	status := 200
	if snapshot != nil && !snapshot.AllChecksOK(From(r).config.TreatSkippedAsFailure) {
		status = From(r).config.JSONFailureStatus
	}
	return web.JSON(snapshot).WithStatus(status).WithHeader("Cache-Control", "no-store, no-cache, must-revalidate")
}

func OhDear(r *web.Request) *web.Response {
	if !secretMatches(r.Header.Get("oh-dear-health-check-secret"), From(r).config.OhDearSecret) {
		return web.Abort(403)
	}
	return jsonResults(r)
}

func Simple(r *web.Request) *web.Response {
	if !authorized(r) {
		return web.Abort(403)
	}
	snapshot, err := requestResults(r)
	if err != nil {
		return web.Fail(err)
	}
	healthy := snapshot != nil && snapshot.AllChecksOK(From(r).config.TreatSkippedAsFailure)
	status := 200
	if !healthy {
		status = 503
	}
	return web.JSON(map[string]bool{"healthy": healthy}).WithStatus(status).WithHeader("Cache-Control", "no-store")
}

func Page(r *web.Request) *web.Response {
	if !authorized(r) {
		return web.Abort(403)
	}
	snapshot, err := requestResults(r)
	if err != nil {
		return web.Fail(err)
	}
	html, err := From(r).config.PageRenderer(r, snapshot)
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(html).WithHeader("Cache-Control", "no-store")
}

// Terminator is implemented by checks that observe completed HTTP responses.
type Terminator interface {
	OnTerminate(*web.Request, *web.Response) error
}

type Middleware struct{}

func (Middleware) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r).Then(func(r *web.Request, response *web.Response) error {
		for _, registration := range From(r).Checks() {
			if check, ok := registration.Check.(Terminator); ok {
				if err := check.OnTerminate(r, response); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// RenderPage renders health::dashboard using the application's view engine.
// Use an application context. Replace Config.PageRenderer for custom rendering.
func RenderPage(ctx context.Context, snapshot *Snapshot) (string, error) {
	html, err := view.Render(ctx, "health::dashboard", snapshot)
	return string(html), err
}
