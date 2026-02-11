package ga

import (
	"context"
	"fmt"
	"strings"

	gacerrors "github.com/Softorize/gac/internal/errors"
	adminv1beta "google.golang.org/api/analyticsadmin/v1beta"
)

// ListAccounts returns all accessible GA4 accounts.
func (c *Client) ListAccounts(ctx context.Context) ([]Account, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	var accounts []Account
	pageToken := ""

	for {
		call := c.admin.Accounts.List().Context(ctx)
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		resp, err := call.Do()
		if err != nil {
			return nil, gacerrors.FromGoogleAPIError(err)
		}

		for _, a := range resp.Accounts {
			accounts = append(accounts, Account{
				ID:          extractID(a.Name, "accounts/"),
				DisplayName: a.DisplayName,
				CreateTime:  a.CreateTime,
				UpdateTime:  a.UpdateTime,
			})
		}

		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}

	return accounts, nil
}

// GetAccount returns a specific account.
func (c *Client) GetAccount(ctx context.Context, accountID string) (*Account, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	name := accountName(accountID)
	a, err := c.admin.Accounts.Get(name).Context(ctx).Do()
	if err != nil {
		return nil, gacerrors.FromGoogleAPIError(err)
	}

	return &Account{
		ID:          extractID(a.Name, "accounts/"),
		DisplayName: a.DisplayName,
		CreateTime:  a.CreateTime,
		UpdateTime:  a.UpdateTime,
	}, nil
}

// ListProperties returns properties, optionally filtered by account.
// If accountID is empty, all accessible properties are returned.
func (c *Client) ListProperties(ctx context.Context, accountID string) ([]Property, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	var properties []Property
	pageToken := ""

	for {
		call := c.admin.Properties.List().Context(ctx)
		if accountID != "" {
			call = call.Filter(fmt.Sprintf("parent:%s", accountName(accountID)))
		}
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		resp, err := call.Do()
		if err != nil {
			return nil, gacerrors.FromGoogleAPIError(err)
		}

		for _, p := range resp.Properties {
			properties = append(properties, convertProperty(p))
		}

		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}

	return properties, nil
}

// GetProperty returns a specific property.
func (c *Client) GetProperty(ctx context.Context, propertyID string) (*Property, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	name := propertyName(propertyID)
	p, err := c.admin.Properties.Get(name).Context(ctx).Do()
	if err != nil {
		return nil, gacerrors.FromGoogleAPIError(err)
	}

	result := convertProperty(p)
	return &result, nil
}

// ListDataStreams returns data streams for a property.
func (c *Client) ListDataStreams(ctx context.Context, propertyID string) ([]DataStream, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	parent := propertyName(propertyID)
	var streams []DataStream
	pageToken := ""

	for {
		call := c.admin.Properties.DataStreams.List(parent).Context(ctx)
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		resp, err := call.Do()
		if err != nil {
			return nil, gacerrors.FromGoogleAPIError(err)
		}

		for _, ds := range resp.DataStreams {
			streams = append(streams, convertDataStream(ds))
		}

		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}

	return streams, nil
}

// GetDataStream returns a specific data stream.
func (c *Client) GetDataStream(ctx context.Context, propertyID, streamID string) (*DataStream, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	name := fmt.Sprintf("%s/dataStreams/%s", propertyName(propertyID), streamID)
	ds, err := c.admin.Properties.DataStreams.Get(name).Context(ctx).Do()
	if err != nil {
		return nil, gacerrors.FromGoogleAPIError(err)
	}

	result := convertDataStream(ds)
	return &result, nil
}

// ListCustomDimensions returns custom dimensions for a property.
func (c *Client) ListCustomDimensions(ctx context.Context, propertyID string) ([]CustomDimension, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	parent := propertyName(propertyID)
	var dims []CustomDimension
	pageToken := ""

	for {
		call := c.admin.Properties.CustomDimensions.List(parent).Context(ctx)
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		resp, err := call.Do()
		if err != nil {
			return nil, gacerrors.FromGoogleAPIError(err)
		}

		for _, cd := range resp.CustomDimensions {
			dims = append(dims, CustomDimension{
				Name:                       cd.Name,
				ParameterName:              cd.ParameterName,
				DisplayName:                cd.DisplayName,
				Description:                cd.Description,
				Scope:                      cd.Scope,
				DisallowAdsPersonalization: cd.DisallowAdsPersonalization,
			})
		}

		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}

	return dims, nil
}

// ListCustomMetrics returns custom metrics for a property.
func (c *Client) ListCustomMetrics(ctx context.Context, propertyID string) ([]CustomMetric, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	parent := propertyName(propertyID)
	var metrics []CustomMetric
	pageToken := ""

	for {
		call := c.admin.Properties.CustomMetrics.List(parent).Context(ctx)
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		resp, err := call.Do()
		if err != nil {
			return nil, gacerrors.FromGoogleAPIError(err)
		}

		for _, cm := range resp.CustomMetrics {
			metrics = append(metrics, CustomMetric{
				Name:            cm.Name,
				ParameterName:   cm.ParameterName,
				DisplayName:     cm.DisplayName,
				Description:     cm.Description,
				Scope:           cm.Scope,
				MeasurementUnit: cm.MeasurementUnit,
			})
		}

		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}

	return metrics, nil
}

// GetAudience returns a specific audience by name.
// Uses the Admin API v1alpha since audiences are not available in v1beta.
func (c *Client) GetAudience(ctx context.Context, propertyID, audienceID string) (*Audience, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	name := fmt.Sprintf("%s/audiences/%s", propertyName(propertyID), audienceID)
	a, err := c.adminAlpha.Properties.Audiences.Get(name).Context(ctx).Do()
	if err != nil {
		return nil, gacerrors.FromGoogleAPIError(err)
	}

	return &Audience{
		Name:                      a.Name,
		DisplayName:               a.DisplayName,
		Description:               a.Description,
		MembershipDuration:        int32(a.MembershipDurationDays),
		AdsPersonalizationEnabled: a.AdsPersonalizationEnabled,
	}, nil
}

// ListAudiences returns audiences for a property.
// Uses the Admin API v1alpha since audiences are not available in v1beta.
func (c *Client) ListAudiences(ctx context.Context, propertyID string) ([]Audience, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	parent := propertyName(propertyID)
	var audiences []Audience
	pageToken := ""

	for {
		call := c.adminAlpha.Properties.Audiences.List(parent).Context(ctx)
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		resp, err := call.Do()
		if err != nil {
			return nil, gacerrors.FromGoogleAPIError(err)
		}

		for _, a := range resp.Audiences {
			audiences = append(audiences, Audience{
				Name:                      a.Name,
				DisplayName:               a.DisplayName,
				Description:               a.Description,
				MembershipDuration:        int32(a.MembershipDurationDays),
				AdsPersonalizationEnabled: a.AdsPersonalizationEnabled,
			})
		}

		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}

	return audiences, nil
}

// --- helpers ---

func accountName(id string) string {
	if !strings.HasPrefix(id, "accounts/") {
		return "accounts/" + id
	}
	return id
}

func extractID(name, prefix string) string {
	return strings.TrimPrefix(name, prefix)
}

func convertProperty(p *adminv1beta.GoogleAnalyticsAdminV1betaProperty) Property {
	prop := Property{
		ID:               extractID(p.Name, "properties/"),
		DisplayName:      p.DisplayName,
		TimeZone:         p.TimeZone,
		CurrencyCode:     p.CurrencyCode,
		IndustryCategory: p.IndustryCategory,
		ServiceLevel:     p.ServiceLevel,
		CreateTime:       p.CreateTime,
		UpdateTime:       p.UpdateTime,
	}
	if p.Account != "" {
		prop.AccountID = extractID(p.Account, "accounts/")
	}
	return prop
}

func convertDataStream(ds *adminv1beta.GoogleAnalyticsAdminV1betaDataStream) DataStream {
	stream := DataStream{
		ID:          extractStreamID(ds.Name),
		DisplayName: ds.DisplayName,
		Type:        ds.Type,
		CreateTime:  ds.CreateTime,
		UpdateTime:  ds.UpdateTime,
	}
	if ds.WebStreamData != nil {
		stream.WebStreamData = &WebStreamData{
			MeasurementID: ds.WebStreamData.MeasurementId,
			DefaultURI:    ds.WebStreamData.DefaultUri,
		}
	}
	return stream
}

func extractStreamID(name string) string {
	idx := strings.LastIndex(name, "/")
	if idx >= 0 {
		return name[idx+1:]
	}
	return name
}
