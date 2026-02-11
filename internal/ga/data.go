package ga

import (
	"context"
	"strconv"

	gacerrors "github.com/Softorize/gac/internal/errors"
	"google.golang.org/api/analyticsdata/v1beta"
)

// RunReport executes a standard GA4 report.
func (c *Client) RunReport(ctx context.Context, req *ReportRequest) (*ReportResult, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	apiReq := &analyticsdata.RunReportRequest{
		DateRanges: []*analyticsdata.DateRange{
			{StartDate: req.StartDate, EndDate: req.EndDate},
		},
		Dimensions: buildDimensions(req.Dimensions),
		Metrics:    buildMetrics(req.Metrics),
	}

	if req.Limit > 0 {
		apiReq.Limit = req.Limit
	}
	if req.Offset > 0 {
		apiReq.Offset = req.Offset
	}
	if len(req.Filters) > 0 {
		apiReq.DimensionFilter = buildDimensionFilter(req.Filters)
	}
	if len(req.OrderBys) > 0 {
		apiReq.OrderBys = buildOrderBys(req.OrderBys)
	}

	property := propertyName(req.PropertyID)
	resp, err := c.data.Properties.RunReport(property, apiReq).Context(ctx).Do()
	if err != nil {
		return nil, gacerrors.FromGoogleAPIError(err)
	}

	return convertReportResponse(resp), nil
}

// RunRealtimeReport executes a realtime report.
func (c *Client) RunRealtimeReport(ctx context.Context, req *ReportRequest) (*ReportResult, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	apiReq := &analyticsdata.RunRealtimeReportRequest{
		Dimensions: buildDimensions(req.Dimensions),
		Metrics:    buildMetrics(req.Metrics),
	}
	if len(req.Filters) > 0 {
		apiReq.DimensionFilter = buildDimensionFilter(req.Filters)
	}
	if req.Limit > 0 {
		apiReq.Limit = req.Limit
	}
	if len(req.OrderBys) > 0 {
		apiReq.OrderBys = buildOrderBys(req.OrderBys)
	}

	property := propertyName(req.PropertyID)
	resp, err := c.data.Properties.RunRealtimeReport(property, apiReq).Context(ctx).Do()
	if err != nil {
		return nil, gacerrors.FromGoogleAPIError(err)
	}

	return convertRealtimeResponse(resp), nil
}

// BatchRunReports executes multiple reports in a single batch call.
func (c *Client) BatchRunReports(ctx context.Context, propertyID string, requests []*ReportRequest) ([]*ReportResult, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	batchReqs := make([]*analyticsdata.RunReportRequest, len(requests))
	for i, req := range requests {
		batchReqs[i] = &analyticsdata.RunReportRequest{
			DateRanges: []*analyticsdata.DateRange{
				{StartDate: req.StartDate, EndDate: req.EndDate},
			},
			Dimensions: buildDimensions(req.Dimensions),
			Metrics:    buildMetrics(req.Metrics),
		}
		if req.Limit > 0 {
			batchReqs[i].Limit = req.Limit
		}
		if req.Offset > 0 {
			batchReqs[i].Offset = req.Offset
		}
		if len(req.Filters) > 0 {
			batchReqs[i].DimensionFilter = buildDimensionFilter(req.Filters)
		}
		if len(req.OrderBys) > 0 {
			batchReqs[i].OrderBys = buildOrderBys(req.OrderBys)
		}
	}

	property := propertyName(propertyID)
	resp, err := c.data.Properties.BatchRunReports(property, &analyticsdata.BatchRunReportsRequest{
		Requests: batchReqs,
	}).Context(ctx).Do()
	if err != nil {
		return nil, gacerrors.FromGoogleAPIError(err)
	}

	results := make([]*ReportResult, len(resp.Reports))
	for i, report := range resp.Reports {
		results[i] = convertReportResponse(report)
	}
	return results, nil
}

// RunPivotReport executes a pivot report.
func (c *Client) RunPivotReport(ctx context.Context, req *PivotRequest) (*ReportResult, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	pivotDims := buildDimensions(req.PivotDimensions)
	pivotMetrics := buildMetrics(req.PivotMetrics)

	apiReq := &analyticsdata.RunPivotReportRequest{
		DateRanges: []*analyticsdata.DateRange{
			{StartDate: req.StartDate, EndDate: req.EndDate},
		},
		Dimensions: buildDimensions(req.Dimensions),
		Metrics:    buildMetrics(req.Metrics),
		Pivots: []*analyticsdata.Pivot{
			{
				FieldNames:  dimensionNames(pivotDims),
				OrderBys:    buildOrderBys(req.OrderBys),
				MetricAggregations: []string{"TOTAL"},
			},
		},
	}

	// Suppress unused variable if pivotMetrics is only used for documentation.
	_ = pivotMetrics

	property := propertyName(req.PropertyID)
	resp, err := c.data.Properties.RunPivotReport(property, apiReq).Context(ctx).Do()
	if err != nil {
		return nil, gacerrors.FromGoogleAPIError(err)
	}

	return convertPivotResponse(resp), nil
}

// RunFunnelReport executes a funnel analysis by running sequential reports
// for each step and computing completion rates.
func (c *Client) RunFunnelReport(ctx context.Context, req *FunnelRequest) (*FunnelResult, error) {
	if len(req.Steps) == 0 {
		return &FunnelResult{}, nil
	}

	results := make([]FunnelStepResult, len(req.Steps))
	var prevUsers int64

	for i, step := range req.Steps {
		if err := c.acquireQuota(); err != nil {
			return nil, err
		}

		// Build a filter from the step's filter expression.
		apiReq := &analyticsdata.RunReportRequest{
			DateRanges: []*analyticsdata.DateRange{
				{StartDate: req.StartDate, EndDate: req.EndDate},
			},
			Metrics: []*analyticsdata.Metric{
				{Name: "activeUsers"},
			},
		}

		if step.FilterExpression != "" {
			filters, err := ParseFilters(step.FilterExpression)
			if err != nil {
				return nil, gacerrors.Wrap("invalid funnel step filter", err, gacerrors.ExitInvalidInput)
			}
			apiReq.DimensionFilter = buildDimensionFilter(filters)
		}

		property := propertyName(req.PropertyID)
		resp, err := c.data.Properties.RunReport(property, apiReq).Context(ctx).Do()
		if err != nil {
			return nil, gacerrors.FromGoogleAPIError(err)
		}

		var activeUsers int64
		if len(resp.Rows) > 0 && len(resp.Rows[0].MetricValues) > 0 {
			activeUsers, _ = strconv.ParseInt(resp.Rows[0].MetricValues[0].Value, 10, 64)
		}

		rate := 0.0
		if i == 0 {
			rate = 1.0
		} else if prevUsers > 0 {
			rate = float64(activeUsers) / float64(prevUsers)
		}

		results[i] = FunnelStepResult{
			Name:           step.Name,
			ActiveUsers:    activeUsers,
			CompletionRate: rate,
		}
		prevUsers = activeUsers
	}

	return &FunnelResult{Steps: results}, nil
}

// GetMetadata returns available dimensions and metrics for a property.
func (c *Client) GetMetadata(ctx context.Context, propertyID string) ([]MetadataItem, error) {
	if err := c.acquireQuota(); err != nil {
		return nil, err
	}

	name := propertyName(propertyID) + "/metadata"
	resp, err := c.data.Properties.GetMetadata(name).Context(ctx).Do()
	if err != nil {
		return nil, gacerrors.FromGoogleAPIError(err)
	}

	var items []MetadataItem
	for _, d := range resp.Dimensions {
		items = append(items, MetadataItem{
			APIName:     d.ApiName,
			UIName:      d.UiName,
			Description: d.Description,
			Category:    d.Category,
			Type:        "DIMENSION",
			Deprecated:  d.DeprecatedApiNames != nil,
		})
	}
	for _, m := range resp.Metrics {
		items = append(items, MetadataItem{
			APIName:     m.ApiName,
			UIName:      m.UiName,
			Description: m.Description,
			Category:    m.Category,
			Type:        "METRIC",
			DataType:    m.Type,
			Deprecated:  m.DeprecatedApiNames != nil,
		})
	}
	return items, nil
}

// --- helpers ---

func propertyName(id string) string {
	if len(id) > 0 && id[0] >= '0' && id[0] <= '9' {
		return "properties/" + id
	}
	return id
}

func buildDimensions(names []string) []*analyticsdata.Dimension {
	dims := make([]*analyticsdata.Dimension, len(names))
	for i, n := range names {
		dims[i] = &analyticsdata.Dimension{Name: n}
	}
	return dims
}

func buildMetrics(names []string) []*analyticsdata.Metric {
	mets := make([]*analyticsdata.Metric, len(names))
	for i, n := range names {
		mets[i] = &analyticsdata.Metric{Name: n}
	}
	return mets
}

func dimensionNames(dims []*analyticsdata.Dimension) []string {
	names := make([]string, len(dims))
	for i, d := range dims {
		names[i] = d.Name
	}
	return names
}

func buildDimensionFilter(filters []FilterExpression) *analyticsdata.FilterExpression {
	if len(filters) == 1 {
		return singleFilter(filters[0])
	}

	exprs := make([]*analyticsdata.FilterExpression, len(filters))
	for i, f := range filters {
		exprs[i] = singleFilter(f)
	}
	return &analyticsdata.FilterExpression{
		AndGroup: &analyticsdata.FilterExpressionList{
			Expressions: exprs,
		},
	}
}

func singleFilter(f FilterExpression) *analyticsdata.FilterExpression {
	filter := &analyticsdata.Filter{
		FieldName: f.Field,
	}

	switch f.Operator {
	case OpEquals:
		filter.StringFilter = &analyticsdata.StringFilter{
			MatchType: "EXACT",
			Value:     f.Value,
		}
	case OpNotEquals:
		return &analyticsdata.FilterExpression{
			NotExpression: singleFilterWithOp(f.Field, &analyticsdata.StringFilter{
				MatchType: "EXACT",
				Value:     f.Value,
			}),
		}
	case OpContains:
		filter.StringFilter = &analyticsdata.StringFilter{
			MatchType: "CONTAINS",
			Value:     f.Value,
		}
	case OpNotContains:
		return &analyticsdata.FilterExpression{
			NotExpression: singleFilterWithOp(f.Field, &analyticsdata.StringFilter{
				MatchType: "CONTAINS",
				Value:     f.Value,
			}),
		}
	case OpRegex:
		filter.StringFilter = &analyticsdata.StringFilter{
			MatchType: "FULL_REGEXP",
			Value:     f.Value,
		}
	case OpNotRegex:
		return &analyticsdata.FilterExpression{
			NotExpression: singleFilterWithOp(f.Field, &analyticsdata.StringFilter{
				MatchType: "FULL_REGEXP",
				Value:     f.Value,
			}),
		}
	case OpGreaterThan, OpGreaterThanOrEqual, OpLessThan, OpLessThanOrEqual:
		numVal, _ := strconv.ParseInt(f.Value, 10, 64)
		op := numericOp(f.Operator)
		filter.NumericFilter = &analyticsdata.NumericFilter{
			Operation: op,
			Value:     &analyticsdata.NumericValue{Int64Value: numVal},
		}
	}

	return &analyticsdata.FilterExpression{
		Filter: filter,
	}
}

func singleFilterWithOp(fieldName string, sf *analyticsdata.StringFilter) *analyticsdata.FilterExpression {
	return &analyticsdata.FilterExpression{
		Filter: &analyticsdata.Filter{
			FieldName:    fieldName,
			StringFilter: sf,
		},
	}
}

func numericOp(op FilterOperator) string {
	switch op {
	case OpGreaterThan:
		return "GREATER_THAN"
	case OpGreaterThanOrEqual:
		return "GREATER_THAN_OR_EQUAL"
	case OpLessThan:
		return "LESS_THAN"
	case OpLessThanOrEqual:
		return "LESS_THAN_OR_EQUAL"
	default:
		return "EQUAL"
	}
}

func buildOrderBys(orders []OrderBy) []*analyticsdata.OrderBy {
	obs := make([]*analyticsdata.OrderBy, len(orders))
	for i, o := range orders {
		ob := &analyticsdata.OrderBy{
			Desc: o.Desc,
		}
		if o.IsMetric {
			ob.Metric = &analyticsdata.MetricOrderBy{MetricName: o.FieldName}
		} else {
			ob.Dimension = &analyticsdata.DimensionOrderBy{DimensionName: o.FieldName}
		}
		obs[i] = ob
	}
	return obs
}

func convertReportResponse(resp *analyticsdata.RunReportResponse) *ReportResult {
	result := &ReportResult{
		RowCount: resp.RowCount,
	}

	if resp.Metadata != nil {
		result.Metadata = &ReportMetadata{
			CurrencyCode:          resp.Metadata.CurrencyCode,
			TimeZone:              resp.Metadata.TimeZone,
			SubjectToThresholding: resp.Metadata.SubjectToThresholding,
		}
	}

	for _, dh := range resp.DimensionHeaders {
		result.Headers = append(result.Headers, Header{Name: dh.Name, Type: "DIMENSION"})
	}
	for _, mh := range resp.MetricHeaders {
		result.Headers = append(result.Headers, Header{Name: mh.Name, Type: "METRIC"})
	}

	for _, row := range resp.Rows {
		r := Row{}
		for _, dv := range row.DimensionValues {
			r.Values = append(r.Values, dv.Value)
		}
		for _, mv := range row.MetricValues {
			r.Values = append(r.Values, mv.Value)
		}
		result.Rows = append(result.Rows, r)
	}

	return result
}

func convertRealtimeResponse(resp *analyticsdata.RunRealtimeReportResponse) *ReportResult {
	result := &ReportResult{
		RowCount: resp.RowCount,
	}

	for _, dh := range resp.DimensionHeaders {
		result.Headers = append(result.Headers, Header{Name: dh.Name, Type: "DIMENSION"})
	}
	for _, mh := range resp.MetricHeaders {
		result.Headers = append(result.Headers, Header{Name: mh.Name, Type: "METRIC"})
	}

	for _, row := range resp.Rows {
		r := Row{}
		for _, dv := range row.DimensionValues {
			r.Values = append(r.Values, dv.Value)
		}
		for _, mv := range row.MetricValues {
			r.Values = append(r.Values, mv.Value)
		}
		result.Rows = append(result.Rows, r)
	}

	return result
}

func convertPivotResponse(resp *analyticsdata.RunPivotReportResponse) *ReportResult {
	result := &ReportResult{
		RowCount: int64(len(resp.Rows)),
	}

	if resp.Metadata != nil {
		result.Metadata = &ReportMetadata{
			CurrencyCode:          resp.Metadata.CurrencyCode,
			TimeZone:              resp.Metadata.TimeZone,
			SubjectToThresholding: resp.Metadata.SubjectToThresholding,
		}
	}

	for _, dh := range resp.DimensionHeaders {
		result.Headers = append(result.Headers, Header{Name: dh.Name, Type: "DIMENSION"})
	}
	for _, mh := range resp.MetricHeaders {
		result.Headers = append(result.Headers, Header{Name: mh.Name, Type: "METRIC"})
	}

	for _, row := range resp.Rows {
		r := Row{}
		for _, dv := range row.DimensionValues {
			r.Values = append(r.Values, dv.Value)
		}
		for _, mv := range row.MetricValues {
			r.Values = append(r.Values, mv.Value)
		}
		result.Rows = append(result.Rows, r)
	}

	return result
}
