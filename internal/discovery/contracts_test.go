package discovery

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	recovery "github.com/Storm-Harbor/storm-lib-recovery-contracts"
)

func fixture() (Request, Snapshot, recovery.Scope, time.Time) {
	scope := recovery.Scope{OrganizationID: "org-example", ProjectID: "project-example"}
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	r := Request{APIVersion: APIVersion, ID: "discovery-one", Scope: scope, Mode: "read-only", ConsentRef: "consent-one", PolicyRef: "policy-one", Limits: Limits{DurationSeconds: 300, MaxResources: 10, MaxBytes: 4096, MaxAgeSeconds: 600}, Sources: []Source{{Alias: "app-source", Kind: Git, BindingRef: "app-repository", Revision: strings.Repeat("a", 40)}, {Alias: "cloud-source", Kind: Cloud, BindingRef: "cloud-project"}, {Alias: "cluster-source", Kind: Kubernetes, BindingRef: "cluster-namespace"}}}
	s := Snapshot{APIVersion: APIVersion, RequestID: r.ID, Scope: scope, CapturedAt: now.Add(-time.Minute), BytesRead: 1024,
		Sources:      []SourceResult{{Alias: "app-source", Revision: r.Sources[0].Revision, ObservedAt: now.Add(-2 * time.Minute), State: Complete}, {Alias: "cloud-source", ObservedAt: now.Add(-2 * time.Minute), State: Complete}, {Alias: "cluster-source", ObservedAt: now.Add(-2 * time.Minute), State: Complete}},
		Observations: []Observation{{ID: "app-declared", AssetRef: "app", SourceAlias: "app-source", Kind: Workload, Basis: Declared}, {ID: "app-observed", AssetRef: "app", SourceAlias: "cluster-source", Kind: Workload, Basis: Observed}, {ID: "database-observed", AssetRef: "database", SourceAlias: "cloud-source", Kind: Database, Basis: Observed}},
		Dependencies: []Dependency{{FromAssetRef: "app", ToAssetRef: "database", Basis: Inferred, EvidenceRefs: []string{"app-declared", "database-observed"}}},
		Gaps:         []Gap{{ID: "drift-one", Code: DeclaredObservedDrift, SourceAlias: "app-source", EvidenceRefs: []string{"app-declared", "app-observed"}}}}
	return r, s, scope, now
}

func requireCode(t *testing.T, err error, code Code) {
	t.Helper()
	var v *Violation
	if !errors.As(err, &v) || v.Code != code || v.Module != "storm-discovery" || v.Category != "validation" || v.Key != "discovery."+string(code) || err.Error() != string(code) {
		t.Fatalf("expected safe %s violation, got %#v", code, err)
	}
}

func TestValidEvidencePreservesConflictingObservations(t *testing.T) {
	r, s, scope, now := fixture()
	before, _ := json.Marshal([]any{r, s})
	if err := s.Validate(r, scope, now); err != nil {
		t.Fatal(err)
	}
	after, _ := json.Marshal([]any{r, s})
	if string(before) != string(after) || s.Observations[0].Basis != Declared || s.Observations[1].Basis != Observed {
		t.Fatal("validation changed evidence")
	}
	for _, kind := range []AssetKind{Service, Workload, Database, ObjectStorage, Network, RecoveryPoint, Resource} {
		for _, basis := range []Basis{Declared, Observed, Inferred, Unknown} {
			s.Observations[0].Kind, s.Observations[0].Basis, s.Dependencies[0].Basis = kind, basis, basis
			if err := s.Validate(r, scope, now); err != nil {
				t.Fatalf("supported kind/basis rejected: %v", err)
			}
		}
	}
	s.Observations[0].Basis = Unknown
	s.Dependencies[0].Basis = Observed
	requireCode(t, s.Validate(r, scope, now), InvalidEvidence)
}

func TestPartialUnavailableAndCyclicInventoryRemainExplicit(t *testing.T) {
	for _, tc := range []struct {
		state SourceState
		code  GapCode
	}{{Partial, SourcePartial}, {Unavailable, SourceUnavailable}} {
		r, s, scope, now := fixture()
		s.Sources[1].State = tc.state
		s.Observations[2].Basis, s.Dependencies[0].Basis = Unknown, Unknown
		s.Dependencies[0].EvidenceRefs = nil
		s.Gaps = append(s.Gaps, Gap{ID: "source-gap", Code: tc.code, SourceAlias: "cloud-source"})
		if err := s.Validate(r, scope, now); err != nil {
			t.Fatal(err)
		}
	}
	r, s, scope, now := fixture()
	s.Dependencies = append(s.Dependencies, Dependency{FromAssetRef: "database", ToAssetRef: "app", Basis: Observed, EvidenceRefs: []string{"database-observed", "app-observed"}})
	for i, code := range []GapCode{UnconfirmedDependency, MissingRecoveryObjective, UnverifiedRecoveryPoint} {
		s.Gaps = append(s.Gaps, Gap{ID: fmt.Sprintf("gap-%d", i), Code: code, SourceAlias: "app-source"})
	}
	if err := s.Validate(r, scope, now); err != nil {
		t.Fatal(err)
	}
}

func TestRequestDenials(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Request, *recovery.Scope)
		code   Code
	}{
		{"invalid expected scope", func(r *Request, e *recovery.Scope) { e.OrganizationID = "" }, InvalidScope},
		{"invalid document scope", func(r *Request, e *recovery.Scope) { r.Scope.ProjectID = "" }, InvalidScope},
		{"foreign organization", func(r *Request, e *recovery.Scope) { r.Scope.OrganizationID = "org-other" }, ScopeMismatch},
		{"foreign project", func(r *Request, e *recovery.Scope) { r.Scope.ProjectID = "project-other" }, ScopeMismatch},
		{"unsupported version", func(r *Request, e *recovery.Scope) { r.APIVersion = "future" }, UnsupportedVersion},
		{"missing request", func(r *Request, e *recovery.Scope) { r.ID = "" }, InvalidRequest},
		{"write request", func(r *Request, e *recovery.Scope) { r.Mode = "execute" }, InvalidRequest},
		{"missing consent", func(r *Request, e *recovery.Scope) { r.ConsentRef = "" }, InvalidRequest},
		{"missing policy", func(r *Request, e *recovery.Scope) { r.PolicyRef = "" }, InvalidRequest},
		{"bad alias", func(r *Request, e *recovery.Scope) { r.Sources[0].Alias = "../SENSITIVE-CANARY" }, InvalidRequest},
		{"raw binding", func(r *Request, e *recovery.Scope) { r.Sources[0].BindingRef = "https://SENSITIVE-CANARY" }, InvalidRequest},
		{"long reference", func(r *Request, e *recovery.Scope) { r.ConsentRef = strings.Repeat("a", 64) }, InvalidRequest},
		{"duplicate alias", func(r *Request, e *recovery.Scope) { r.Sources[1].Alias = r.Sources[0].Alias }, InvalidRequest},
		{"moving git reference", func(r *Request, e *recovery.Scope) { r.Sources[0].Revision = "master" }, InvalidRequest},
		{"cloud git revision", func(r *Request, e *recovery.Scope) { r.Sources[1].Revision = strings.Repeat("a", 40) }, InvalidRequest},
		{"unknown source", func(r *Request, e *recovery.Scope) { r.Sources[1].Kind = "shell" }, InvalidRequest},
		{"duplicate binding", func(r *Request, e *recovery.Scope) {
			r.Sources[2] = r.Sources[1]
			r.Sources[2].Alias = "another-source"
		}, InvalidRequest},
		{"no sources", func(r *Request, e *recovery.Scope) { r.Sources = nil }, LimitExceeded},
		{"many sources", func(r *Request, e *recovery.Scope) { r.Sources = make([]Source, MaxSources+1) }, LimitExceeded},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, _, scope, _ := fixture()
			tc.change(&r, &scope)
			err := r.Validate(scope)
			requireCode(t, err, tc.code)
			if strings.Contains(err.Error(), "SENSITIVE-CANARY") {
				t.Fatal("input leaked")
			}
		})
	}
	for _, which := range []string{"duration", "resources", "bytes", "age"} {
		for _, upper := range []bool{false, true} {
			r, _, scope, _ := fixture()
			switch which {
			case "duration":
				r.Limits.DurationSeconds = 0
				if upper {
					r.Limits.DurationSeconds = MaxDuration + 1
				}
			case "resources":
				r.Limits.MaxResources = 0
				if upper {
					r.Limits.MaxResources = MaxResources + 1
				}
			case "bytes":
				r.Limits.MaxBytes = 0
				if upper {
					r.Limits.MaxBytes = MaxBytes + 1
				}
			case "age":
				r.Limits.MaxAgeSeconds = 0
				if upper {
					r.Limits.MaxAgeSeconds = MaxAge + 1
				}
			}
			requireCode(t, r.Validate(scope), LimitExceeded)
		}
	}
}

func TestSnapshotDenials(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Request, *Snapshot, *time.Time)
		code   Code
	}{
		{"invalid request", func(r *Request, s *Snapshot, n *time.Time) { r.Mode = "write" }, InvalidRequest},
		{"foreign snapshot", func(r *Request, s *Snapshot, n *time.Time) { s.Scope.ProjectID = "project-other" }, ScopeMismatch},
		{"unknown version", func(r *Request, s *Snapshot, n *time.Time) { s.APIVersion = "future" }, UnsupportedVersion},
		{"request mismatch", func(r *Request, s *Snapshot, n *time.Time) { s.RequestID = "another-request" }, InvalidEvidence},
		{"missing clock", func(r *Request, s *Snapshot, n *time.Time) { *n = time.Time{} }, InvalidEvidence},
		{"missing capture", func(r *Request, s *Snapshot, n *time.Time) { s.CapturedAt = time.Time{} }, InvalidEvidence},
		{"pre-epoch capture", func(r *Request, s *Snapshot, n *time.Time) {
			s.CapturedAt = time.Date(1969, 1, 1, 0, 0, 0, 0, time.UTC)
		}, InvalidEvidence},
		{"future capture", func(r *Request, s *Snapshot, n *time.Time) { s.CapturedAt = n.Add(time.Second) }, InvalidEvidence},
		{"stale capture", func(r *Request, s *Snapshot, n *time.Time) { *n = n.Add(601 * time.Second) }, StaleEvidence},
		{"negative bytes", func(r *Request, s *Snapshot, n *time.Time) { s.BytesRead = -1 }, LimitExceeded},
		{"excess bytes", func(r *Request, s *Snapshot, n *time.Time) { s.BytesRead = r.Limits.MaxBytes + 1 }, LimitExceeded},
		{"excess observations", func(r *Request, s *Snapshot, n *time.Time) {
			s.Observations = make([]Observation, r.Limits.MaxResources+1)
		}, LimitExceeded},
		{"excess edges", func(r *Request, s *Snapshot, n *time.Time) {
			s.Dependencies = make([]Dependency, 2*r.Limits.MaxResources+1)
		}, LimitExceeded},
		{"excess gaps", func(r *Request, s *Snapshot, n *time.Time) {
			s.Gaps = make([]Gap, 2*r.Limits.MaxResources+MaxSources+1)
		}, LimitExceeded},
		{"missing source result", func(r *Request, s *Snapshot, n *time.Time) { s.Sources = s.Sources[:2] }, InvalidProvenance},
		{"unknown source result", func(r *Request, s *Snapshot, n *time.Time) { s.Sources[0].Alias = "another-source" }, InvalidProvenance},
		{"duplicate source result", func(r *Request, s *Snapshot, n *time.Time) { s.Sources[1] = s.Sources[0] }, InvalidProvenance},
		{"changed source revision", func(r *Request, s *Snapshot, n *time.Time) { s.Sources[0].Revision = strings.Repeat("b", 40) }, InvalidProvenance},
		{"missing observation time", func(r *Request, s *Snapshot, n *time.Time) { s.Sources[0].ObservedAt = time.Time{} }, InvalidProvenance},
		{"future observation", func(r *Request, s *Snapshot, n *time.Time) { s.Sources[0].ObservedAt = *n }, InvalidProvenance},
		{"out of window", func(r *Request, s *Snapshot, n *time.Time) {
			s.Sources[0].ObservedAt = s.CapturedAt.Add(-301 * time.Second)
		}, InvalidProvenance},
		{"unknown completeness", func(r *Request, s *Snapshot, n *time.Time) { s.Sources[0].State = "healthy" }, InvalidProvenance},
		{"missing observation id", func(r *Request, s *Snapshot, n *time.Time) { s.Observations[0].ID = "" }, InvalidEvidence},
		{"invalid asset", func(r *Request, s *Snapshot, n *time.Time) { s.Observations[0].AssetRef = "sensitive/raw/path" }, InvalidEvidence},
		{"unknown observation source", func(r *Request, s *Snapshot, n *time.Time) { s.Observations[0].SourceAlias = "another-source" }, InvalidEvidence},
		{"duplicate observation", func(r *Request, s *Snapshot, n *time.Time) { s.Observations[1].ID = s.Observations[0].ID }, InvalidEvidence},
		{"unknown asset kind", func(r *Request, s *Snapshot, n *time.Time) { s.Observations[0].Kind = "raw-payload" }, InvalidEvidence},
		{"unknown basis", func(r *Request, s *Snapshot, n *time.Time) { s.Observations[0].Basis = "verified-healthy" }, InvalidEvidence},
		{"unavailable asserted as observed", func(r *Request, s *Snapshot, n *time.Time) { s.Sources[1].State = Unavailable }, InvalidEvidence},
		{"missing dependency endpoint", func(r *Request, s *Snapshot, n *time.Time) { s.Dependencies[0].ToAssetRef = "another-asset" }, InvalidEvidence},
		{"self dependency", func(r *Request, s *Snapshot, n *time.Time) { s.Dependencies[0].ToAssetRef = "app" }, InvalidEvidence},
		{"duplicate dependency", func(r *Request, s *Snapshot, n *time.Time) {
			s.Dependencies = append(s.Dependencies, s.Dependencies[0])
		}, InvalidEvidence},
		{"unknown dependency basis", func(r *Request, s *Snapshot, n *time.Time) { s.Dependencies[0].Basis = "approved" }, InvalidEvidence},
		{"unknown evidence ref", func(r *Request, s *Snapshot, n *time.Time) {
			s.Dependencies[0].EvidenceRefs = []string{"another-observation"}
		}, InvalidEvidence},
		{"duplicate evidence ref", func(r *Request, s *Snapshot, n *time.Time) {
			s.Dependencies[0].EvidenceRefs = []string{"app-declared", "app-declared"}
		}, InvalidEvidence},
		{"excess evidence refs", func(r *Request, s *Snapshot, n *time.Time) {
			s.Dependencies[0].EvidenceRefs = make([]string, MaxEvidenceRefs+1)
		}, InvalidEvidence},
		{"unsupported dependency claim", func(r *Request, s *Snapshot, n *time.Time) { s.Dependencies[0].EvidenceRefs = []string{"app-declared"} }, InvalidEvidence},
		{"missing gap id", func(r *Request, s *Snapshot, n *time.Time) { s.Gaps[0].ID = "" }, InvalidEvidence},
		{"duplicate gap", func(r *Request, s *Snapshot, n *time.Time) { s.Gaps = append(s.Gaps, s.Gaps[0]) }, InvalidEvidence},
		{"unknown gap code", func(r *Request, s *Snapshot, n *time.Time) { s.Gaps[0].Code = "READY" }, InvalidEvidence},
		{"invalid gap evidence", func(r *Request, s *Snapshot, n *time.Time) { s.Gaps[0].EvidenceRefs = []string{"another-observation"} }, InvalidEvidence},
		{"unknown gap source", func(r *Request, s *Snapshot, n *time.Time) { s.Gaps[0].SourceAlias = "another-source" }, InvalidEvidence},
		{"false unavailable gap", func(r *Request, s *Snapshot, n *time.Time) { s.Gaps[0].Code = SourceUnavailable }, InvalidEvidence},
		{"false partial gap", func(r *Request, s *Snapshot, n *time.Time) { s.Gaps[0].Code = SourcePartial }, InvalidEvidence},
		{"hidden partial collection", func(r *Request, s *Snapshot, n *time.Time) { s.Sources[1].State = Partial }, InvalidEvidence},
		{"hidden unavailable collection", func(r *Request, s *Snapshot, n *time.Time) {
			s.Sources[1].State = Unavailable
			s.Observations[2].Basis = Unknown
			s.Dependencies[0].Basis = Unknown
		}, InvalidEvidence},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, s, scope, now := fixture()
			tc.change(&r, &s, &now)
			requireCode(t, s.Validate(r, scope, now), tc.code)
		})
	}
}

func TestBoundsAndEmptyInventory(t *testing.T) {
	r, _, scope, now := fixture()
	r.Limits = Limits{DurationSeconds: MaxDuration, MaxResources: MaxResources, MaxBytes: MaxBytes, MaxAgeSeconds: MaxAge}
	r.Sources = nil
	for i := 0; i < MaxSources; i++ {
		r.Sources = append(r.Sources, Source{Alias: fmt.Sprintf("source-%d", i), Kind: Cloud, BindingRef: fmt.Sprintf("binding-%d", i)})
	}
	s := Snapshot{APIVersion: APIVersion, RequestID: r.ID, Scope: scope, CapturedAt: now, BytesRead: MaxBytes}
	for _, source := range r.Sources {
		s.Sources = append(s.Sources, SourceResult{Alias: source.Alias, ObservedAt: now.Add(-time.Duration(MaxDuration) * time.Second), State: Complete})
	}
	if err := s.Validate(r, scope, now.Add(time.Duration(MaxAge)*time.Second)); err != nil {
		t.Fatal(err)
	}
	r.Limits = Limits{DurationSeconds: 1, MaxResources: 1, MaxBytes: 1, MaxAgeSeconds: 1}
	r.Sources = r.Sources[:1]
	s.Sources = s.Sources[:1]
	s.Sources[0].ObservedAt = now
	s.BytesRead = 0
	if err := s.Validate(r, scope, now); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentLocalScopeExpectations(t *testing.T) {
	r, s, scope, now := fixture()
	var group sync.WaitGroup
	type result struct{ local, foreign error }
	results := make(chan result, 16)
	for i := 0; i < 16; i++ {
		group.Go(func() {
			local := s.Validate(r, scope, now)
			foreign := scope
			foreign.ProjectID = "project-other"
			results <- result{local: local, foreign: s.Validate(r, foreign, now)}
		})
	}
	group.Wait()
	close(results)
	for result := range results {
		if result.local != nil {
			t.Fatal(result.local)
		}
		requireCode(t, result.foreign, ScopeMismatch)
	}
}
