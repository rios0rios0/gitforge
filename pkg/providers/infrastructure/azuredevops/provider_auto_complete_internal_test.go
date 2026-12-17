package azuredevops

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	globalEntities "github.com/rios0rios0/gitforge/v4/pkg/global/domain/entities"
)

const (
	autoCompletePullRequestPath = "/my-org/my-project/_apis/git/repositories/repo-1/pullrequests/42"
	autoCompleteIdentityID      = "6f1a2b3c-0000-4000-8000-000000000001"
	autoCompleteProjectID       = "c0ffee00-0000-4000-8000-000000000002"
	requiredReviewersTypeID     = "fd2167ab-b0be-447a-8ec8-39368250530e"
)

// autoCompleteServer is an in-memory Azure DevOps that serves one pull request,
// the policies that apply to it and the caller's identity, and records every
// update sent to the pull request.
type autoCompleteServer struct {
	pullRequest  map[string]any
	evaluations  []map[string]any
	threads      []map[string]any
	updateStatus int

	mu              sync.Mutex
	requests        int
	updates         []map[string]any
	evaluationQuery string
}

func newAutoCompleteServer() *autoCompleteServer {
	return &autoCompleteServer{
		pullRequest: map[string]any{
			"pullRequestId": 42,
			"status":        prStatusActive,
			"isDraft":       false,
			"repository": map[string]any{
				"project": map[string]any{"id": autoCompleteProjectID},
			},
		},
		evaluations:  []map[string]any{reviewerEvaluation(766, true)},
		threads:      []map[string]any{},
		updateStatus: http.StatusOK,
	}
}

func (s *autoCompleteServer) withPullRequestField(key string, value any) *autoCompleteServer {
	s.pullRequest[key] = value
	return s
}

func (s *autoCompleteServer) withEvaluations(evaluations ...map[string]any) *autoCompleteServer {
	s.evaluations = append(s.evaluations, evaluations...)
	return s
}

func (s *autoCompleteServer) withoutEvaluations() *autoCompleteServer {
	s.evaluations = []map[string]any{}
	return s
}

func (s *autoCompleteServer) withThreads(threads ...map[string]any) *autoCompleteServer {
	s.threads = append(s.threads, threads...)
	return s
}

func (s *autoCompleteServer) withUpdateStatus(status int) *autoCompleteServer {
	s.updateStatus = status
	return s
}

func (s *autoCompleteServer) handle(mux *http.ServeMux, pattern string, handler http.HandlerFunc) {
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests++
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		handler(w, r)
	})
}

// start serves the fixture and returns a provider whose requests reach it.
func (s *autoCompleteServer) start(t *testing.T) *Provider {
	t.Helper()
	mux := http.NewServeMux()
	s.handle(mux, "POST /my-org/my-project/_apis/git/repositories/repo-1/pullrequests",
		func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"pullRequestId":42,"title":"chore: x","url":"https://x","status":"active"}`))
		})
	s.handle(mux, "GET "+autoCompletePullRequestPath, func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(s.pullRequest)
	})
	s.handle(mux, "PATCH "+autoCompletePullRequestPath, func(w http.ResponseWriter, r *http.Request) {
		defer func() { _ = r.Body.Close() }()
		var update map[string]any
		_ = json.NewDecoder(r.Body).Decode(&update)
		s.mu.Lock()
		s.updates = append(s.updates, update)
		s.mu.Unlock()
		w.WriteHeader(s.updateStatus)
		_, _ = w.Write([]byte(`{"pullRequestId":42}`))
	})
	s.handle(mux, "GET "+autoCompletePullRequestPath+"/threads", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"count": len(s.threads), "value": s.threads})
	})
	s.handle(mux, "GET /my-org/_apis/connectionData", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"authenticatedUser":{"id":"` + autoCompleteIdentityID + `"}}`))
	})
	s.handle(mux, "GET /my-org/my-project/_apis/policy/evaluations", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.evaluationQuery = r.URL.Query().Get("artifactId")
		s.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"count": len(s.evaluations), "value": s.evaluations})
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return newTestProvider(t, server)
}

func (s *autoCompleteServer) recordedUpdates() []map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.updates
}

func (s *autoCompleteServer) recordedEvaluationQuery() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.evaluationQuery
}

func (s *autoCompleteServer) recordedRequests() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests
}

func mergeStrategyEvaluation(id int, settings map[string]any) map[string]any {
	return map[string]any{
		"status": "approved",
		"configuration": map[string]any{
			"id": id, "isBlocking": true,
			"type":     map[string]any{"id": mergeStrategyPolicyTypeID},
			"settings": settings,
		},
	}
}

func reviewerEvaluation(id int, blocking bool) map[string]any {
	return map[string]any{
		"status": "queued",
		"configuration": map[string]any{
			"id": id, "isBlocking": blocking,
			"type":     map[string]any{"id": requiredReviewersTypeID},
			"settings": map[string]any{},
		},
	}
}

// autoCompleteHistoryThread is the system thread Azure DevOps writes when a
// person sets (nowSet "1") or cancels (nowSet "0") a pull request's auto-complete.
func autoCompleteHistoryThread(nowSet string) map[string]any {
	return map[string]any{
		"id": 458920,
		"properties": map[string]any{
			"CodeReviewThreadType":         map[string]any{"$type": "System.String", "$value": "AutoCompleteUpdate"},
			"CodeReviewAutoCompleteNowSet": map[string]any{"$type": "System.String", "$value": nowSet},
		},
		"comments": []map[string]any{{"content": "Alice cancelled auto-complete", "commentType": "system"}},
	}
}

func completionOptionsOf(t *testing.T, update map[string]any) map[string]any {
	t.Helper()
	options, ok := update["completionOptions"].(map[string]any)
	require.True(t, ok, "the update must carry completionOptions")
	return options
}

func autoCompleteRepository() globalEntities.Repository {
	return globalEntities.Repository{Organization: "my-org", Project: "my-project", ID: "repo-1"}
}

func TestEnableAutoCompleteInternal(t *testing.T) {
	t.Parallel()

	t.Run(
		"should set auto-complete as the authenticated identity with the strategy the policy allows and skip the optional policies",
		func(t *testing.T) {
			t.Parallel()

			// given
			fixture := newAutoCompleteServer().withEvaluations(
				mergeStrategyEvaluation(497, map[string]any{"allowRebaseMerge": true}),
				reviewerEvaluation(766, true),
				reviewerEvaluation(33, false),
				reviewerEvaluation(31, false),
			)
			provider := fixture.start(t)

			// when
			enabled, err := provider.EnableAutoComplete(
				context.Background(), autoCompleteRepository(), 42, "", globalEntities.WithDeleteSourceBranch(),
			)

			// then
			require.NoError(t, err)
			assert.True(t, enabled)
			updates := fixture.recordedUpdates()
			require.Len(t, updates, 1)
			assert.Equal(t, map[string]any{"id": autoCompleteIdentityID}, updates[0]["autoCompleteSetBy"])
			options := completionOptionsOf(t, updates[0])
			assert.InDelta(t, adoMergeStrategyRebaseMerge, options["mergeStrategy"], 0)
			assert.Equal(t, true, options["deleteSourceBranch"])
			assert.Equal(t, []any{float64(31), float64(33)}, options["autoCompleteIgnoreConfigIds"])
			assert.NotContains(t, options, "bypassPolicy")
			assert.Equal(
				t,
				"vstfs:///CodeReview/CodeReviewId/"+autoCompleteProjectID+"/42",
				fixture.recordedEvaluationQuery(),
			)
		},
	)

	t.Run("should report false and change nothing when auto-complete is already set", func(t *testing.T) {
		t.Parallel()

		// given
		fixture := newAutoCompleteServer().
			withPullRequestField("autoCompleteSetBy", map[string]any{"id": "someone-else"})
		provider := fixture.start(t)

		// when
		enabled, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "")

		// then
		require.NoError(t, err)
		assert.False(t, enabled)
		assert.Empty(t, fixture.recordedUpdates())
	})

	t.Run(
		"should set auto-complete when the pull request reports the empty identity as its setter",
		func(t *testing.T) {
			t.Parallel()

			// given
			fixture := newAutoCompleteServer().
				withPullRequestField("autoCompleteSetBy", map[string]any{"id": emptyIdentityID})
			provider := fixture.start(t)

			// when
			enabled, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "")

			// then
			require.NoError(t, err)
			assert.True(t, enabled)
			assert.Len(t, fixture.recordedUpdates(), 1)
		},
	)

	t.Run("should refuse to bypass policies without calling Azure DevOps", func(t *testing.T) {
		t.Parallel()

		// given
		fixture := newAutoCompleteServer()
		provider := fixture.start(t)

		// when
		enabled, err := provider.EnableAutoComplete(
			context.Background(), autoCompleteRepository(), 42, "", globalEntities.WithBypassPolicy("urgent"),
		)

		// then
		require.ErrorIs(t, err, errAutoCompleteBypass)
		assert.False(t, enabled)
		assert.Zero(t, fixture.recordedRequests())
	})

	t.Run("should refuse a draft pull request without updating it", func(t *testing.T) {
		t.Parallel()

		// given
		fixture := newAutoCompleteServer().withPullRequestField("isDraft", true)
		provider := fixture.start(t)

		// when
		enabled, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "")

		// then
		require.ErrorContains(t, err, "draft")
		assert.False(t, enabled)
		assert.Empty(t, fixture.recordedUpdates())
	})

	t.Run("should refuse a pull request that is no longer active without updating it", func(t *testing.T) {
		t.Parallel()

		// given
		fixture := newAutoCompleteServer().withPullRequestField("status", "completed")
		provider := fixture.start(t)

		// when
		enabled, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "")

		// then
		require.ErrorContains(t, err, `"completed"`)
		assert.False(t, enabled)
		assert.Empty(t, fixture.recordedUpdates())
	})

	t.Run("should use the requested merge strategy when the policy allows it", func(t *testing.T) {
		t.Parallel()

		// given
		fixture := newAutoCompleteServer().withEvaluations(mergeStrategyEvaluation(497, map[string]any{
			"allowNoFastForward": true, "allowRebaseMerge": true,
		}))
		provider := fixture.start(t)

		// when
		_, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "rebaseMerge")

		// then
		require.NoError(t, err)
		updates := fixture.recordedUpdates()
		require.Len(t, updates, 1)
		assert.InDelta(t, adoMergeStrategyRebaseMerge, completionOptionsOf(t, updates[0])["mergeStrategy"], 0)
	})

	t.Run(
		"should prefer a merge commit when the policy allows several strategies and none is requested",
		func(t *testing.T) {
			t.Parallel()

			// given
			fixture := newAutoCompleteServer().withEvaluations(mergeStrategyEvaluation(497, map[string]any{
				"allowRebaseMerge": true, "allowNoFastForward": true,
			}))
			provider := fixture.start(t)

			// when
			_, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "")

			// then
			require.NoError(t, err)
			updates := fixture.recordedUpdates()
			require.Len(t, updates, 1)
			assert.InDelta(t, adoMergeStrategyNoFastForward, completionOptionsOf(t, updates[0])["mergeStrategy"], 0)
		},
	)

	t.Run("should refuse a merge strategy the policy forbids without updating the pull request", func(t *testing.T) {
		t.Parallel()

		// given
		fixture := newAutoCompleteServer().withEvaluations(
			mergeStrategyEvaluation(497, map[string]any{"allowRebaseMerge": true}),
		)
		provider := fixture.start(t)

		// when
		enabled, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "squash")

		// then
		require.ErrorContains(t, err, "could never complete")
		assert.False(t, enabled)
		assert.Empty(t, fixture.recordedUpdates())
	})

	t.Run("should refuse an unknown merge strategy without updating the pull request", func(t *testing.T) {
		t.Parallel()

		// given
		fixture := newAutoCompleteServer()
		provider := fixture.start(t)

		// when
		enabled, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "fast-forward")

		// then
		require.ErrorContains(t, err, "unknown merge strategy")
		assert.False(t, enabled)
		assert.Empty(t, fixture.recordedUpdates())
	})

	t.Run("should leave the merge strategy to Azure DevOps when no merge-strategy policy applies", func(t *testing.T) {
		t.Parallel()

		// given
		fixture := newAutoCompleteServer()
		provider := fixture.start(t)

		// when
		_, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "")

		// then
		require.NoError(t, err)
		updates := fixture.recordedUpdates()
		require.Len(t, updates, 1)
		options := completionOptionsOf(t, updates[0])
		assert.NotContains(t, options, "mergeStrategy")
		assert.Equal(t, []any{}, options["autoCompleteIgnoreConfigIds"])
	})

	t.Run("should read a merge-strategy policy saved with the legacy squash setting", func(t *testing.T) {
		t.Parallel()

		// given
		fixture := newAutoCompleteServer().withEvaluations(
			mergeStrategyEvaluation(12, map[string]any{"useSquashMerge": true}),
		)
		provider := fixture.start(t)

		// when
		_, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "")

		// then
		require.NoError(t, err)
		updates := fixture.recordedUpdates()
		require.Len(t, updates, 1)
		assert.InDelta(t, adoMergeStrategySquash, completionOptionsOf(t, updates[0])["mergeStrategy"], 0)
	})

	t.Run(
		"should change nothing when a person cancelled auto-complete before, so it stays cancelled",
		func(t *testing.T) {
			t.Parallel()

			// given: auto-complete is off now, and the history shows someone
			// turned it off.
			fixture := newAutoCompleteServer().withThreads(
				autoCompleteHistoryThread("1"),
				autoCompleteHistoryThread("0"),
			)
			provider := fixture.start(t)

			// when
			enabled, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "")

			// then
			require.NoError(t, err)
			assert.False(t, enabled)
			assert.Empty(t, fixture.recordedUpdates())
		},
	)

	t.Run("should ignore threads that are not auto-complete history", func(t *testing.T) {
		t.Parallel()

		// given
		fixture := newAutoCompleteServer().withThreads(map[string]any{
			"id": 7,
			"properties": map[string]any{
				"CodeReviewThreadType": map[string]any{"$type": "System.String", "$value": "VoteUpdate"},
			},
		})
		provider := fixture.start(t)

		// when
		enabled, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "")

		// then
		require.NoError(t, err)
		assert.True(t, enabled)
		assert.Len(t, fixture.recordedUpdates(), 1)
	})

	t.Run(
		"should refuse a pull request no required policy applies to, which would complete at once",
		func(t *testing.T) {
			t.Parallel()

			// given: only an optional policy applies, or the evaluations are not
			// there yet.
			fixture := newAutoCompleteServer().withoutEvaluations().withEvaluations(reviewerEvaluation(33, false))
			provider := fixture.start(t)

			// when
			enabled, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "")

			// then
			require.ErrorContains(t, err, "no required policy applies")
			assert.False(t, enabled)
			assert.Empty(t, fixture.recordedUpdates())
		},
	)

	t.Run("should return the error when Azure DevOps rejects the update", func(t *testing.T) {
		t.Parallel()

		// given
		fixture := newAutoCompleteServer().withUpdateStatus(http.StatusBadRequest)
		provider := fixture.start(t)

		// when
		enabled, err := provider.EnableAutoComplete(context.Background(), autoCompleteRepository(), 42, "")

		// then
		require.ErrorContains(t, err, "failed to set auto-complete on pull request 42")
		assert.False(t, enabled)
	})
}

func TestCreatePullRequestAutoCompleteInternal(t *testing.T) {
	t.Parallel()

	t.Run(
		"should set auto-complete as the authenticated identity, not the literal me, when AutoComplete is set",
		func(t *testing.T) {
			t.Parallel()

			// given
			fixture := newAutoCompleteServer().withEvaluations(
				mergeStrategyEvaluation(497, map[string]any{"allowRebaseMerge": true}),
			)
			provider := fixture.start(t)
			input := globalEntities.PullRequestInput{
				SourceBranch: "chore/x", TargetBranch: "main", Title: "chore: x", AutoComplete: true,
			}

			// when
			pr, err := provider.CreatePullRequest(context.Background(), autoCompleteRepository(), input)

			// then
			require.NoError(t, err)
			assert.Equal(t, 42, pr.ID)
			updates := fixture.recordedUpdates()
			require.Len(t, updates, 1)
			assert.Equal(t, map[string]any{"id": autoCompleteIdentityID}, updates[0]["autoCompleteSetBy"])
			assert.InDelta(t, adoMergeStrategyRebaseMerge, completionOptionsOf(t, updates[0])["mergeStrategy"], 0)
		},
	)

	t.Run("should still return the created pull request when auto-complete cannot be set", func(t *testing.T) {
		t.Parallel()

		// given
		fixture := newAutoCompleteServer().withUpdateStatus(http.StatusBadRequest)
		provider := fixture.start(t)
		input := globalEntities.PullRequestInput{
			SourceBranch: "chore/x", TargetBranch: "main", Title: "chore: x", AutoComplete: true,
		}

		// when
		pr, err := provider.CreatePullRequest(context.Background(), autoCompleteRepository(), input)

		// then
		require.NoError(t, err)
		require.NotNil(t, pr)
		assert.Equal(t, 42, pr.ID)
	})

	t.Run("should not touch auto-complete when AutoComplete is not set", func(t *testing.T) {
		t.Parallel()

		// given
		fixture := newAutoCompleteServer()
		provider := fixture.start(t)
		input := globalEntities.PullRequestInput{SourceBranch: "chore/x", TargetBranch: "main", Title: "chore: x"}

		// when
		_, err := provider.CreatePullRequest(context.Background(), autoCompleteRepository(), input)

		// then
		require.NoError(t, err)
		assert.Empty(t, fixture.recordedUpdates())
		assert.Equal(t, 1, fixture.recordedRequests())
	})
}
