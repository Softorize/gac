package ga

// ReportRequest holds parameters for running a report.
type ReportRequest struct {
	PropertyID string
	Dimensions []string
	Metrics    []string
	StartDate  string
	EndDate    string
	Filters    []FilterExpression
	OrderBys   []OrderBy
	Limit      int64
	Offset     int64
}

// OrderBy specifies report ordering.
type OrderBy struct {
	FieldName string
	Desc      bool
	IsMetric  bool // true for metric, false for dimension
}

// ReportResult holds the output of a report.
type ReportResult struct {
	Headers  []Header
	Rows     []Row
	RowCount int64
	Metadata *ReportMetadata
}

// Header describes a column in a report result.
type Header struct {
	Name string
	Type string // "DIMENSION" or "METRIC"
}

// Row holds the values for a single report row.
type Row struct {
	Values []string
}

// ReportMetadata holds additional metadata about a report result.
type ReportMetadata struct {
	CurrencyCode          string
	TimeZone              string
	SubjectToThresholding bool
}

// PivotRequest extends ReportRequest with pivot configuration.
type PivotRequest struct {
	ReportRequest
	PivotDimensions []string
	PivotMetrics    []string
}

// FunnelStep defines a step in funnel analysis.
type FunnelStep struct {
	Name                 string `json:"name"`
	FilterExpression     string `json:"filter_expression"`
	IsDirectlyFollowedBy bool   `json:"is_directly_followed_by,omitempty"`
}

// FunnelRequest holds funnel analysis parameters.
type FunnelRequest struct {
	PropertyID string
	Steps      []FunnelStep
	StartDate  string
	EndDate    string
}

// FunnelResult holds funnel analysis output.
type FunnelResult struct {
	Steps []FunnelStepResult
}

// FunnelStepResult holds the result for a single funnel step.
type FunnelStepResult struct {
	Name           string
	ActiveUsers    int64
	CompletionRate float64
}

// Account represents a GA4 account.
type Account struct {
	ID          string
	DisplayName string
	CreateTime  string
	UpdateTime  string
}

// Property represents a GA4 property.
type Property struct {
	ID               string
	DisplayName      string
	AccountID        string
	TimeZone         string
	CurrencyCode     string
	IndustryCategory string
	ServiceLevel     string
	CreateTime       string
	UpdateTime       string
}

// DataStream represents a GA4 data stream.
type DataStream struct {
	ID            string
	DisplayName   string
	Type          string // WEB, ANDROID_APP, IOS_APP
	WebStreamData *WebStreamData
	CreateTime    string
	UpdateTime    string
}

// WebStreamData holds web-specific stream data.
type WebStreamData struct {
	MeasurementID string
	DefaultURI    string
}

// MetadataItem represents a dimension or metric definition.
type MetadataItem struct {
	APIName     string
	UIName      string
	Description string
	Category    string
	Type        string // "DIMENSION" or "METRIC"
	DataType    string
	Deprecated  bool
}

// Audience represents a GA4 audience.
type Audience struct {
	Name                      string
	DisplayName               string
	Description               string
	MembershipDuration        int32
	AdsPersonalizationEnabled bool
}

// CustomDimension represents a custom dimension.
type CustomDimension struct {
	Name                       string
	ParameterName              string
	DisplayName                string
	Description                string
	Scope                      string
	DisallowAdsPersonalization bool
}

// CustomMetric represents a custom metric.
type CustomMetric struct {
	Name            string
	ParameterName   string
	DisplayName     string
	Description     string
	Scope           string
	MeasurementUnit string
}
