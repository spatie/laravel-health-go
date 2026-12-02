package health

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

// HorizonCheck accepts the application's supervisor repository adapter.
// Laravel Go does not ship the PHP Horizon service.
type HorizonCheck struct {
	Supervisors  func(context.Context) ([]string, error)
	HeartbeatURL string
}

func (c HorizonCheck) Run(ctx context.Context) (Result, error) {
	if c.Supervisors == nil {
		return Result{Status: Failed, NotificationMessage: "Horizon does not seem to be installed correctly."}, nil
	}
	statuses, err := c.Supervisors(ctx)
	if err != nil {
		return Result{}, err
	}
	if len(statuses) == 0 {
		return Result{Status: Failed, ShortSummary: "Not running", NotificationMessage: "Horizon is not running."}, nil
	}
	if statuses[0] == "paused" {
		return Result{Status: Warning, ShortSummary: "Paused", NotificationMessage: "Horizon is running, but the status is paused."}, nil
	}
	if c.HeartbeatURL != "" {
		r, err := (PingCheck{URL: c.HeartbeatURL}).Run(ctx)
		if err != nil || r.Status != OK {
			return r, err
		}
	}
	return Result{Status: OK, ShortSummary: "Running"}, nil
}

// OptimizedAppCheck delegates deployment-specific verification to the host.
// PHP's config, route and event cache files do not exist in compiled Go apps.
type OptimizedAppCheck struct{ Verify func(context.Context) error }

func (c OptimizedAppCheck) Run(ctx context.Context) (Result, error) {
	if c.Verify == nil {
		return Result{Status: Failed, NotificationMessage: "Configure a deployment optimization verifier for your Go application."}, nil
	}
	if err := c.Verify(ctx); err != nil {
		return Result{Status: Failed, NotificationMessage: err.Error()}, nil
	}
	return Result{Status: OK}, nil
}

type FlareErrorOccurrenceCountCheck struct {
	ProjectID            int64
	APIToken, BaseURL    string
	Period               time.Duration
	WarnAbove, FailAbove float64
}

func (c FlareErrorOccurrenceCountCheck) Run(ctx context.Context) (Result, error) {
	if c.ProjectID <= 0 || c.APIToken == "" {
		return Result{}, fmt.Errorf("health: Flare requires ProjectID and APIToken")
	}
	base := c.BaseURL
	if base == "" {
		base = "https://flareapp.io"
	}
	period := c.Period
	if period == 0 {
		period = time.Hour
	}
	warn, fail := c.WarnAbove, c.FailAbove
	if warn == 0 {
		warn = 500
	}
	if fail == 0 {
		fail = 1000
	}
	return (ThresholdCheck{WarnAbove: &warn, FailAbove: fail, Unit: " errors", Measure: func(ctx context.Context) (float64, error) {
		now := date.Now(ctx).UTC()
		query := url.Values{"start_date": {now.Add(-period).Format("2006-01-02 15:04:05")}, "end_date": {now.Format("2006-01-02 15:04:05")}, "api_token": {c.APIToken}}
		body, err := httpclient.Timeout(10 * time.Second).GetJSON[struct {
			Count *float64 `json:"count"`
		}](ctx, fmt.Sprintf("%s/api/projects/%d/error-occurrence-count?%s", base, c.ProjectID, query.Encode()))
		if err != nil {
			return 0, err
		}
		if body.Count == nil {
			return 0, fmt.Errorf("health: Flare response did not contain count")
		}
		return *body.Count, nil
	}}).Run(ctx)
}

// ReverbCheck queries the authenticated Pusher-compatible channel listing.
type ReverbCheck struct {
	URL, AppID, Key, Secret string
	Timeout                 time.Duration
}

func (c ReverbCheck) Run(ctx context.Context) (Result, error) {
	if c.URL == "" || c.AppID == "" || c.Key == "" || c.Secret == "" {
		return Result{Status: Failed, ShortSummary: "Not configured", NotificationMessage: "Reverb requires URL, AppID, Key and Secret."}, nil
	}
	endpoint, err := url.Parse(c.URL)
	if err != nil {
		return Result{}, err
	}
	endpoint.Path += "/apps/" + url.PathEscape(c.AppID) + "/channels"
	query := url.Values{"auth_key": {c.Key}, "auth_timestamp": {strconv.FormatInt(date.Now(ctx).Unix(), 10)}, "auth_version": {"1.0"}}
	mac := hmac.New(sha256.New, []byte(c.Secret))
	mac.Write([]byte("GET\n" + endpoint.EscapedPath() + "\n" + query.Encode()))
	query.Set("auth_signature", hex.EncodeToString(mac.Sum(nil)))
	endpoint.RawQuery = query.Encode()
	timeout := c.Timeout
	if timeout == 0 {
		timeout = time.Second
	}
	res, err := httpclient.Timeout(timeout).Get(ctx, endpoint.String())
	if err != nil {
		return Result{Status: Failed, ShortSummary: "Unreachable", NotificationMessage: "Could not reach the Reverb server."}, nil
	}
	if res.Status == 401 || res.Status == 403 {
		return Result{Status: Failed, ShortSummary: "Unauthorized", NotificationMessage: "The Reverb server rejected the credentials."}, nil
	}
	var body struct {
		Channels json.RawMessage `json:"channels"`
	}
	err = json.Unmarshal(res.Body, &body)
	validChannels := len(body.Channels) > 0 && (body.Channels[0] == '{' || body.Channels[0] == '[')
	if err != nil || !res.Successful() || !validChannels {
		return Result{Status: Failed, ShortSummary: "Unexpected response", NotificationMessage: "The Reverb server did not return a channel listing."}, nil
	}
	return Result{Status: OK, ShortSummary: "Connected"}, nil
}
