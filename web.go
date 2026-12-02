package health

import (
	"bytes"
	"context"
	"crypto/subtle"
	"html/template"

	"go.laravel.com/web"
)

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

// RenderPage escapes all check content. Replace Config.PageRenderer for custom views.
func RenderPage(ctx context.Context, snapshot *Snapshot) (string, error) {
	var buf bytes.Buffer
	err := dashboard.Execute(&buf, snapshot)
	return buf.String(), err
}

var dashboard = template.Must(template.New("health").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Application health</title>
<style>
:root{color-scheme:light dark;--canvas:#f7f8fa;--surface:#fff;--ink:#17202d;--muted:#536174;--line:#e1e5eb;--ok:#17633c;--warning:#885300;--failed:#b42531}
@media(prefers-color-scheme:dark){:root{--canvas:#12161c;--surface:#1a2029;--ink:#eef1f6;--muted:#a7b3c4;--line:#343d49;--ok:#84d9a7;--warning:#f0c577;--failed:#ff9aa4}}
*{box-sizing:border-box}body{margin:0;background:var(--canvas);color:var(--ink);font:16px/1.5 system-ui,sans-serif}main{max-width:880px;margin:72px auto;padding:0 24px}h1{font-size:32px;letter-spacing:-.6px;margin:0 0 8px}header p{color:var(--muted);margin:0 0 32px}.results{background:var(--surface);border:1px solid var(--line);border-radius:8px;overflow:hidden}article{padding:20px 24px;border-bottom:1px solid var(--line);display:grid;grid-template-columns:minmax(0,1fr) auto;gap:6px 24px}article:last-child{border:0}h2{font-size:17px;margin:0;font-weight:600}.status{font-weight:600;font-size:14px;text-transform:capitalize}.ok{color:var(--ok)}.warning{color:var(--warning)}.failed,.crashed{color:var(--failed)}.skipped{color:var(--muted)}.summary{margin:0;color:var(--muted);grid-column:1/-1;overflow-wrap:anywhere}.empty{padding:32px;color:var(--muted)}footer{color:var(--muted);font-size:14px;margin-top:24px}@media(max-width:500px){main{margin:32px auto}article{padding:16px;gap:8px}}
</style></head><body><main><header><h1>Application health</h1><p>Results from your application's registered health checks.</p></header>
<section class="results" aria-label="Health check results">{{if .}}{{range .CheckResults}}<article><h2>{{.Label}}</h2><span class="status {{.Status}}">{{.Status}}</span><p class="summary">{{.Summary}}{{if .NotificationMessage}} · {{.NotificationMessage}}{{end}}</p></article>{{else}}<p class="empty">No checks registered. Add checks to your health configuration.</p>{{end}}{{else}}<p class="empty">No results yet. Run health:check to collect your first results.</p>{{end}}</section><footer>Spatie Laravel Health for Go</footer></main></body></html>`))
