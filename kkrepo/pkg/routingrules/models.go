package routingrules

// RoutingRuleMode determines whether matching paths are allowed or blocked.
type RoutingRuleMode string

const (
	RoutingRuleModeAllow RoutingRuleMode = "ALLOW"
	RoutingRuleModeBlock RoutingRuleMode = "BLOCK"
)

// RoutingRuleConfiguration is a full routing-rule definition.
type RoutingRuleConfiguration struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Mode        RoutingRuleMode `json:"mode"`
	Matchers    []string        `json:"matchers"`
}

// RoutingRulePreview is a request to test expressions against a path.
type RoutingRulePreview struct {
	Mode     RoutingRuleMode `json:"mode"`
	Matchers []string        `json:"matchers"`
	Path     string          `json:"path"`
}

// RoutingRulePreviewResult contains the preview decision and all matching expressions.
type RoutingRulePreviewResult struct {
	Allowed             bool     `json:"allowed"`
	MatchingExpressions []string `json:"matchingExpressions"`
}
