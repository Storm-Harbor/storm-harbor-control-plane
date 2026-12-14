package discovery

import (
	"regexp"
	"time"

	recovery "github.com/Storm-Harbor/storm-lib-recovery-contracts"
)

var aliasPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
var revisionPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

func alias(value string) bool { return len(value) <= 63 && aliasPattern.MatchString(value) }

// Validate checks structure against an independently supplied local expected
// scope. The caller must establish trusted identity/consent elsewhere.
func (r Request) Validate(expected recovery.Scope) error {
	if expected.Validate() != nil || r.Scope.Validate() != nil {
		return violation(InvalidScope)
	}
	if r.Scope != expected {
		return violation(ScopeMismatch)
	}
	if r.APIVersion != APIVersion {
		return violation(UnsupportedVersion)
	}
	if !alias(r.ID) || r.Mode != "read-only" || !alias(r.ConsentRef) || !alias(r.PolicyRef) {
		return violation(InvalidRequest)
	}
	l := r.Limits
	if l.DurationSeconds < 1 || l.DurationSeconds > MaxDuration || l.MaxResources < 1 || l.MaxResources > MaxResources || l.MaxBytes < 1 || l.MaxBytes > MaxBytes || l.MaxAgeSeconds < 1 || l.MaxAgeSeconds > MaxAge || len(r.Sources) < 1 || len(r.Sources) > MaxSources {
		return violation(LimitExceeded)
	}
	aliases, bindings := map[string]bool{}, map[string]bool{}
	for _, source := range r.Sources {
		if !alias(source.Alias) || !alias(source.BindingRef) || aliases[source.Alias] {
			return violation(InvalidRequest)
		}
		aliases[source.Alias] = true
		switch source.Kind {
		case Git:
			if !revisionPattern.MatchString(source.Revision) {
				return violation(InvalidRequest)
			}
		case Cloud, Kubernetes:
			if source.Revision != "" {
				return violation(InvalidRequest)
			}
		default:
			return violation(InvalidRequest)
		}
		key := string(source.Kind) + ":" + source.BindingRef + ":" + source.Revision
		if bindings[key] {
			return violation(InvalidRequest)
		}
		bindings[key] = true
	}
	return nil
}

func validTime(t time.Time) bool { return !t.IsZero() && t.Year() >= 1970 && t.Year() <= 9999 }
func validBasis(b Basis) bool {
	return b == Declared || b == Observed || b == Inferred || b == Unknown
}
func validKind(k AssetKind) bool {
	return k == Service || k == Workload || k == Database || k == ObjectStorage || k == Network || k == RecoveryPoint || k == Resource
}
func validGap(c GapCode) bool {
	return c == SourceUnavailable || c == SourcePartial || c == DeclaredObservedDrift || c == UnconfirmedDependency || c == MissingRecoveryObjective || c == UnverifiedRecoveryPoint
}

func references(refs []string, observations map[string]Observation) bool {
	if len(refs) > MaxEvidenceRefs {
		return false
	}
	seen := map[string]bool{}
	for _, ref := range refs {
		if _, ok := observations[ref]; !ok || seen[ref] {
			return false
		}
		seen[ref] = true
	}
	return true
}

// Validate checks snapshot consistency, bounded claims and collection freshness.
// It neither verifies the provenance's authenticity nor creates authorization,
// approved-plan identity, data eligibility or a readiness assessment.
func (s Snapshot) Validate(r Request, expected recovery.Scope, now time.Time) error {
	if err := r.Validate(expected); err != nil {
		return err
	}
	if s.Scope != expected {
		return violation(ScopeMismatch)
	}
	if s.APIVersion != APIVersion {
		return violation(UnsupportedVersion)
	}
	if s.RequestID != r.ID || !validTime(now) || !validTime(s.CapturedAt) || s.CapturedAt.After(now) {
		return violation(InvalidEvidence)
	}
	if now.Sub(s.CapturedAt) > time.Duration(r.Limits.MaxAgeSeconds)*time.Second {
		return violation(StaleEvidence)
	}
	if s.BytesRead < 0 || s.BytesRead > r.Limits.MaxBytes || len(s.Observations) > r.Limits.MaxResources || len(s.Dependencies) > 2*r.Limits.MaxResources || len(s.Gaps) > 2*r.Limits.MaxResources+MaxSources {
		return violation(LimitExceeded)
	}
	if len(s.Sources) != len(r.Sources) {
		return violation(InvalidProvenance)
	}
	requested := map[string]Source{}
	for _, source := range r.Sources {
		requested[source.Alias] = source
	}
	results := map[string]SourceResult{}
	for _, result := range s.Sources {
		source, ok := requested[result.Alias]
		_, duplicate := results[result.Alias]
		if !ok || duplicate || result.Revision != source.Revision || !validTime(result.ObservedAt) || result.ObservedAt.After(s.CapturedAt) || result.ObservedAt.Before(s.CapturedAt.Add(-time.Duration(r.Limits.DurationSeconds)*time.Second)) {
			return violation(InvalidProvenance)
		}
		if result.State != Complete && result.State != Partial && result.State != Unavailable {
			return violation(InvalidProvenance)
		}
		results[result.Alias] = result
	}
	observations, assets := map[string]Observation{}, map[string]bool{}
	for _, observation := range s.Observations {
		result, known := results[observation.SourceAlias]
		_, duplicate := observations[observation.ID]
		if !alias(observation.ID) || !alias(observation.AssetRef) || !known || duplicate || !validKind(observation.Kind) || !validBasis(observation.Basis) || (result.State == Unavailable && observation.Basis != Unknown) {
			return violation(InvalidEvidence)
		}
		observations[observation.ID], assets[observation.AssetRef] = observation, true
	}
	edges := map[string]bool{}
	for _, dependency := range s.Dependencies {
		key := dependency.FromAssetRef + ":" + dependency.ToAssetRef
		if !assets[dependency.FromAssetRef] || !assets[dependency.ToAssetRef] || dependency.FromAssetRef == dependency.ToAssetRef || edges[key] || !validBasis(dependency.Basis) || !references(dependency.EvidenceRefs, observations) {
			return violation(InvalidEvidence)
		}
		if dependency.Basis != Unknown {
			from, to := false, false
			for _, ref := range dependency.EvidenceRefs {
				observation := observations[ref]
				from = from || (observation.AssetRef == dependency.FromAssetRef && observation.Basis != Unknown)
				to = to || (observation.AssetRef == dependency.ToAssetRef && observation.Basis != Unknown)
			}
			if !from || !to {
				return violation(InvalidEvidence)
			}
		}
		edges[key] = true
	}
	gaps, partials, unavailable := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, gap := range s.Gaps {
		if !alias(gap.ID) || gaps[gap.ID] || !validGap(gap.Code) || !references(gap.EvidenceRefs, observations) {
			return violation(InvalidEvidence)
		}
		result, ok := results[gap.SourceAlias]
		if !ok || (gap.Code == SourceUnavailable && result.State != Unavailable) || (gap.Code == SourcePartial && result.State != Partial) {
			return violation(InvalidEvidence)
		}
		gaps[gap.ID] = true
		if gap.Code == SourcePartial {
			partials[gap.SourceAlias] = true
		}
		if gap.Code == SourceUnavailable {
			unavailable[gap.SourceAlias] = true
		}
	}
	for _, result := range results {
		if (result.State == Partial && !partials[result.Alias]) || (result.State == Unavailable && !unavailable[result.Alias]) {
			return violation(InvalidEvidence)
		}
	}
	return nil
}
