// Package contracts holds the generated Go types for the
// Switchyard x WoolRadar bridge contracts. Source of truth:
// schema/*.schema.json in this repository. Do not edit by hand
// without updating the schema and fixtures in the same change.
package contracts

const SchemaVersion = "0.1"

type OfferRegistryDocument struct {
	SchemaVersion  string        `json:"schema_version"`
	GeneratedAt    string        `json:"generated_at"`
	Source         string        `json:"source"`
	Count          int           `json:"count"`
	ActiveCount    int           `json:"active_count,omitempty"`
	VerifiedCount  int           `json:"verified_count,omitempty"`
	ProvidersCount int           `json:"providers_count"`
	Offers         []OfferRecord `json:"offers"`
}

type OfferRecord struct {
	OfferID            string            `json:"offer_id"`
	ProviderID         string            `json:"provider_id"`
	ProviderName       string            `json:"provider_name"`
	ModelID            string            `json:"model_id"`
	BaseURL            string            `json:"base_url"`
	APIFormat          string            `json:"api_format"`
	Quota              OfferQuota        `json:"quota"`
	Eligibility        OfferEligibility  `json:"eligibility"`
	TermsRisk          string            `json:"terms_risk"`
	TermsNotes         string            `json:"terms_notes,omitempty"`
	Verification       OfferVerification `json:"verification"`
	LifecycleState     string            `json:"lifecycle_state"`
	LifecycleReason    string            `json:"lifecycle_reason,omitempty"`
	LifecycleUpdatedAt string            `json:"lifecycle_updated_at,omitempty"`
	ClaimURL           string            `json:"claim_url"`
	SourceWoolIDs      []string          `json:"source_wool_ids,omitempty"`
	Switchyard         *SwitchyardHint   `json:"switchyard,omitempty"`
}

type OfferQuota struct {
	Amount     *float64 `json:"amount"`
	Unit       string   `json:"unit"`
	ResetCycle string   `json:"reset_cycle"`
	ExpiresAt  *string  `json:"expires_at"`
	RPM        *int     `json:"rpm,omitempty"`
	RPD        *int     `json:"rpd,omitempty"`
	TPD        *int     `json:"tpd,omitempty"`
	Summary    string   `json:"summary"`
}

type OfferEligibility struct {
	RequiresRealName   bool     `json:"requires_real_name"`
	RequiresCreditCard bool     `json:"requires_credit_card"`
	RequiresPhone      bool     `json:"requires_phone"`
	NewUserOnly        bool     `json:"new_user_only"`
	Regions            []string `json:"regions,omitempty"`
	Summary            string   `json:"summary"`
}

type OfferVerification struct {
	Status          string `json:"status"`
	EvidenceURL     string `json:"evidence_url"`
	CheckedAt       string `json:"checked_at"`
	ProbeHTTPStatus *int   `json:"probe_http_status,omitempty"`
	Note            string `json:"note,omitempty"`
}

// SwitchyardHint is the routing hint embedded in an offer: which
// provider type/route prefix to create and which alias pools the
// offer suggests joining (pool decision flow input).
type SwitchyardHint struct {
	ProviderType     string   `json:"provider_type"`
	RoutePrefix      string   `json:"route_prefix"`
	SuggestedAliases []string `json:"suggested_aliases,omitempty"`
	KeyEnvHint       string   `json:"key_env_hint,omitempty"`
}

type ProbeEvidenceDocument struct {
	ProbedAt      string        `json:"probed_at"`
	Count         int           `json:"count"`
	VerifiedCount int           `json:"verified_count"`
	FailedCount   int           `json:"failed_count"`
	Results       []ProbeRecord `json:"results"`
}

type ProbeRecord struct {
	OfferID        string  `json:"offer_id"`
	ProviderID     string  `json:"provider_id"`
	ModelID        string  `json:"model_id"`
	ProbedAt       string  `json:"probed_at"`
	Mode           string  `json:"mode"` // catalog | key_pinned
	CatalogPresent *bool   `json:"catalog_present"`
	InferenceOK    *bool   `json:"inference_ok"`
	IdentityOK     *bool   `json:"identity_ok"`
	HTTPStatus     *int    `json:"http_status"`
	LatencyMs      *int64  `json:"latency_ms"`
	SuggestedState *string `json:"suggested_state"`
	Reason         string  `json:"reason"`
}

type LifecycleEvent struct {
	ProviderID string `json:"provider_id"`
	ModelID    string `json:"model_id"`
	Event      string `json:"event"` // exhausted | provider_withdrawn | identity_mismatch | rate_limited | expired | recovered
	ObservedAt string `json:"observed_at"`
	HTTPStatus int    `json:"http_status,omitempty"`
	Reason     string `json:"reason"`
}
