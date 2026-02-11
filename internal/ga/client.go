package ga

import (
	"context"
	"fmt"

	"golang.org/x/oauth2"
	adminv1alpha "google.golang.org/api/analyticsadmin/v1alpha"
	adminv1beta "google.golang.org/api/analyticsadmin/v1beta"
	"google.golang.org/api/analyticsdata/v1beta"
	"google.golang.org/api/option"

	"github.com/Softorize/gac/internal/ratelimit"
)

// Client wraps GA4 Data and Admin API services.
type Client struct {
	data       *analyticsdata.Service
	admin      *adminv1beta.Service
	adminAlpha *adminv1alpha.Service
	limiter    *ratelimit.Limiter
}

// NewClient creates a new GA4 API client from an OAuth2 token source.
func NewClient(ctx context.Context, ts oauth2.TokenSource) (*Client, error) {
	opts := option.WithTokenSource(ts)

	dataSvc, err := analyticsdata.NewService(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("creating analytics data service: %w", err)
	}

	adminSvc, err := adminv1beta.NewService(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("creating analytics admin service: %w", err)
	}

	adminAlphaSvc, err := adminv1alpha.NewService(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("creating analytics admin alpha service: %w", err)
	}

	return &Client{
		data:       dataSvc,
		admin:      adminSvc,
		adminAlpha: adminAlphaSvc,
		limiter:    ratelimit.New(),
	}, nil
}

// acquireQuota attempts to consume a rate limit token, returning an error
// if the quota is exhausted.
func (c *Client) acquireQuota() error {
	if c.limiter.Acquire() {
		return nil
	}
	wait := c.limiter.WaitUntilAvailable()
	return fmt.Errorf("API quota exhausted, retry after %s", wait)
}
