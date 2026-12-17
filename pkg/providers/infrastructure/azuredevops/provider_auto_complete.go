package azuredevops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	log "github.com/sirupsen/logrus"

	globalEntities "github.com/rios0rios0/gitforge/v4/pkg/global/domain/entities"
)

const (
	// previewAPIVersion is the api-version of the two endpoints auto-complete
	// reads that Azure DevOps serves only as previews: connectionData answers
	// 7.0 with an HTTP 400, and the policy evaluations of a pull request are a
	// preview resource in every 7.x release.
	previewAPIVersion = "7.1-preview.1"

	// mergeStrategyPolicyTypeID identifies the "Require a merge strategy" branch
	// policy, whose settings list the merge strategies a target branch accepts.
	mergeStrategyPolicyTypeID = "fa4e907d-c16b-4a4c-9dfa-4916e5d171ab"

	// emptyIdentityID is the identity Azure DevOps reports, and accepts, for
	// "nobody": an autoCompleteSetBy carrying it means auto-complete is off.
	emptyIdentityID = "00000000-0000-0000-0000-000000000000"

	prStatusActive = "active"

	// autoCompleteHistoryThreadType is the type of the system thread Azure
	// DevOps writes on a pull request each time its auto-complete is set or
	// cancelled ("<person> set auto-complete", "<person> cancelled
	// auto-complete"), in its CodeReviewThreadType property.
	autoCompleteHistoryThreadType = "AutoCompleteUpdate"
	threadTypeProperty            = "CodeReviewThreadType"

	// legacySquashSetting is the only setting of a merge-strategy policy saved
	// before Azure DevOps offered four strategies: true restricts the branch to
	// squash, false to a merge commit.
	legacySquashSetting = "useSquashMerge"
)

// errAutoCompleteBypass is returned when EnableAutoComplete is asked to bypass
// branch policies: auto-complete is exactly the act of waiting for them.
var errAutoCompleteBypass = errors.New(
	"auto-complete waits for every required policy and cannot bypass them; complete the pull request with MergePullRequest instead",
)

// Ensure the optional auto-completer is implemented at compile time.
var _ globalEntities.PullRequestAutoCompleter = (*Provider)(nil)

// autoCompleteStrategy is a merge strategy auto-complete can request: its name in
// gitforge's vocabulary, the merge-strategy policy setting that allows it, and
// Azure DevOps' GitPullRequestMergeStrategy value.
type autoCompleteStrategy struct {
	name    string
	setting string
	value   int
}

// autoCompleteStrategies lists the merge strategies in the order an empty
// strategy prefers them when a merge-strategy policy allows more than one:
// Azure DevOps' own default, the merge commit, first.
func autoCompleteStrategies() []autoCompleteStrategy {
	return []autoCompleteStrategy{
		{name: "merge", setting: "allowNoFastForward", value: adoMergeStrategyNoFastForward},
		{name: "squash", setting: "allowSquash", value: adoMergeStrategySquash},
		{name: "rebase", setting: "allowRebase", value: adoMergeStrategyRebase},
		{name: "rebaseMerge", setting: "allowRebaseMerge", value: adoMergeStrategyRebaseMerge},
	}
}

// autoCompletePullRequest is the part of a pull request EnableAutoComplete reads.
type autoCompletePullRequest struct {
	Status            string `json:"status"`
	IsDraft           bool   `json:"isDraft"`
	AutoCompleteSetBy *struct {
		ID string `json:"id"`
	} `json:"autoCompleteSetBy"`
	Repository struct {
		Project struct {
			ID string `json:"id"`
		} `json:"project"`
	} `json:"repository"`
}

// policyEvaluation is one policy that applies to a pull request, as the policy
// evaluations API reports it.
type policyEvaluation struct {
	Configuration struct {
		ID         int  `json:"id"`
		IsBlocking bool `json:"isBlocking"`
		Type       struct {
			ID string `json:"id"`
		} `json:"type"`
		Settings map[string]any `json:"settings"`
	} `json:"configuration"`
}

// EnableAutoComplete sets the pull request to complete on its own once every
// required policy passes. It never overrides a person: it changes nothing on a
// pull request whose auto-complete is set, or whose history shows it was set or
// cancelled before. It refuses one that no required policy applies to (yet),
// which auto-complete would complete at once. Azure DevOps accepts only the caller's own identity as
// the one setting it (any other id, the literal "me" included, is refused with an
// HTTP 400), so it reads that identity from connectionData. The policies that
// apply are read from the pull request's policy evaluations rather than from the
// branch's policy configurations, because the configurations listed for a ref
// leave out every policy scoped to "the default branch". Two things come from
// them: the merge strategy, which must be one a merge-strategy policy allows or
// that policy rejects the completion and the pull request never completes, and
// the optional policies, which go into autoCompleteIgnoreConfigIds because
// auto-complete otherwise waits for them too, so an optional reviewer who never
// votes would hold the pull request forever.
func (p *Provider) EnableAutoComplete(
	ctx context.Context,
	repo globalEntities.Repository,
	prID int,
	strategy string,
	opts ...globalEntities.MergeOption,
) (bool, error) {
	options := globalEntities.ResolveMergeOptions(opts...)
	if options.Enabled {
		return false, errAutoCompleteBypass
	}

	baseURL := buildBaseURL(repo.Organization)
	endpoint := fmt.Sprintf(
		"/%s/_apis/git/repositories/%s/pullrequests/%d?api-version=%s",
		repo.Project, resolveRepoIdentifier(repo), prID, apiVersion,
	)

	pr, err := p.getAutoCompletePullRequest(ctx, baseURL, endpoint, prID)
	if err != nil {
		return false, err
	}
	if pr.AutoCompleteSetBy != nil && pr.AutoCompleteSetBy.ID != "" && pr.AutoCompleteSetBy.ID != emptyIdentityID {
		return false, nil
	}
	touched, err := p.hasAutoCompleteHistory(ctx, baseURL, repo, prID)
	if err != nil {
		return false, err
	}
	if touched {
		return false, nil
	}

	identityID, err := p.authenticatedIdentityID(ctx, baseURL)
	if err != nil {
		return false, err
	}

	evaluations, err := p.listPolicyEvaluations(ctx, baseURL, repo.Project, pr.Repository.Project.ID, prID)
	if err != nil {
		return false, err
	}

	if !slices.ContainsFunc(evaluations, func(evaluation policyEvaluation) bool {
		return evaluation.Configuration.IsBlocking
	}) {
		return false, fmt.Errorf(
			"no required policy applies to pull request %d (yet), so auto-complete would complete it at once", prID,
		)
	}

	mergeStrategy, err := resolveAutoCompleteStrategy(strategy, evaluations)
	if err != nil {
		return false, fmt.Errorf("pull request %d: %w", prID, err)
	}

	completionOptions := map[string]any{
		"deleteSourceBranch":          options.DeleteSourceBranch,
		"autoCompleteIgnoreConfigIds": optionalPolicyIDs(evaluations),
	}
	if mergeStrategy != 0 {
		completionOptions["mergeStrategy"] = mergeStrategy
	}
	body := map[string]any{
		"autoCompleteSetBy": map[string]string{"id": identityID},
		"completionOptions": completionOptions,
	}

	if _, patchErr := p.doRequest(ctx, baseURL, http.MethodPatch, endpoint, body); patchErr != nil {
		return false, fmt.Errorf("failed to set auto-complete on pull request %d: %w", prID, patchErr)
	}

	log.WithField(logFieldPRID, prID).Info("Set the pull request to auto-complete")
	return true, nil
}

// hasAutoCompleteHistory reports whether auto-complete was ever set or cancelled
// on the pull request, which Azure DevOps records as a system thread each time.
// EnableAutoComplete then changes nothing: whoever cancelled it keeps it
// cancelled, however often a caller asks again.
func (p *Provider) hasAutoCompleteHistory(
	ctx context.Context,
	baseURL string,
	repo globalEntities.Repository,
	prID int,
) (bool, error) {
	endpoint := fmt.Sprintf(
		"/%s/_apis/git/repositories/%s/pullrequests/%d/threads?api-version=%s",
		repo.Project, resolveRepoIdentifier(repo), prID, apiVersion,
	)
	resp, err := p.doRequest(ctx, baseURL, http.MethodGet, endpoint, nil)
	if err != nil {
		return false, fmt.Errorf("failed to read the history of pull request %d: %w", prID, err)
	}

	var result struct {
		Value []struct {
			Properties map[string]any `json:"properties"`
		} `json:"value"`
	}
	if unmarshalErr := json.Unmarshal(resp, &result); unmarshalErr != nil {
		return false, fmt.Errorf("failed to parse the history of pull request %d: %w", prID, unmarshalErr)
	}
	for _, thread := range result.Value {
		if threadType(thread.Properties) == autoCompleteHistoryThreadType {
			return true, nil
		}
	}
	return false, nil
}

// threadType reads a thread's CodeReviewThreadType, which Azure DevOps sends as a
// typed value (`{"$type": "System.String", "$value": "..."}`).
func threadType(properties map[string]any) string {
	switch value := properties[threadTypeProperty].(type) {
	case map[string]any:
		text, _ := value["$value"].(string)
		return text
	case string:
		return value
	default:
		return ""
	}
}

// getAutoCompletePullRequest reads the pull request and refuses one auto-complete
// cannot apply to: a pull request that is no longer active, or a draft, on which
// Azure DevOps offers no auto-complete until it is published.
func (p *Provider) getAutoCompletePullRequest(
	ctx context.Context,
	baseURL, endpoint string,
	prID int,
) (autoCompletePullRequest, error) {
	resp, err := p.doRequest(ctx, baseURL, http.MethodGet, endpoint, nil)
	if err != nil {
		return autoCompletePullRequest{}, fmt.Errorf("failed to get pull request %d: %w", prID, err)
	}

	var pr autoCompletePullRequest
	if unmarshalErr := json.Unmarshal(resp, &pr); unmarshalErr != nil {
		return autoCompletePullRequest{}, fmt.Errorf("failed to parse pull request %d: %w", prID, unmarshalErr)
	}
	if pr.Status != prStatusActive {
		return autoCompletePullRequest{}, fmt.Errorf(
			"pull request %d is %q, and auto-complete applies only to an active pull request", prID, pr.Status,
		)
	}
	if pr.IsDraft {
		return autoCompletePullRequest{}, fmt.Errorf(
			"pull request %d is a draft, and auto-complete applies only once it is published", prID,
		)
	}
	return pr, nil
}

// authenticatedIdentityID returns the id of the identity the token authenticates
// as in the organization.
func (p *Provider) authenticatedIdentityID(ctx context.Context, baseURL string) (string, error) {
	resp, err := p.doRequest(
		ctx, baseURL, http.MethodGet, "/_apis/connectionData?api-version="+previewAPIVersion, nil,
	)
	if err != nil {
		return "", fmt.Errorf("failed to read the authenticated identity: %w", err)
	}

	var data struct {
		AuthenticatedUser struct {
			ID string `json:"id"`
		} `json:"authenticatedUser"`
	}
	if unmarshalErr := json.Unmarshal(resp, &data); unmarshalErr != nil {
		return "", fmt.Errorf("failed to parse the authenticated identity: %w", unmarshalErr)
	}
	if data.AuthenticatedUser.ID == "" || data.AuthenticatedUser.ID == emptyIdentityID {
		return "", errors.New("connectionData named no authenticated identity")
	}
	return data.AuthenticatedUser.ID, nil
}

// listPolicyEvaluations returns the policies that apply to the pull request.
func (p *Provider) listPolicyEvaluations(
	ctx context.Context,
	baseURL, project, projectID string,
	prID int,
) ([]policyEvaluation, error) {
	if projectID == "" {
		return nil, fmt.Errorf("pull request %d does not name its project id", prID)
	}

	artifactID := fmt.Sprintf("vstfs:///CodeReview/CodeReviewId/%s/%d", projectID, prID)
	endpoint := fmt.Sprintf(
		"/%s/_apis/policy/evaluations?artifactId=%s&api-version=%s",
		project, url.QueryEscape(artifactID), previewAPIVersion,
	)
	resp, err := p.doRequest(ctx, baseURL, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list the policies of pull request %d: %w", prID, err)
	}

	var result struct {
		Value []policyEvaluation `json:"value"`
	}
	if unmarshalErr := json.Unmarshal(resp, &result); unmarshalErr != nil {
		return nil, fmt.Errorf("failed to parse the policies of pull request %d: %w", prID, unmarshalErr)
	}
	return result.Value, nil
}

// resolveAutoCompleteStrategy returns the GitPullRequestMergeStrategy value to
// complete with, or 0 to leave the choice to Azure DevOps, which happens only
// when no merge-strategy policy applies and no strategy was asked for.
func resolveAutoCompleteStrategy(strategy string, evaluations []policyEvaluation) (int, error) {
	allowed, governed := allowedMergeStrategies(evaluations)

	if strategy == "" {
		if !governed {
			return 0, nil
		}
		for _, candidate := range autoCompleteStrategies() {
			if allowed[candidate.name] {
				return candidate.value, nil
			}
		}
		return 0, errors.New("the merge-strategy policies of the target branch allow no strategy in common")
	}

	index := slices.IndexFunc(autoCompleteStrategies(), func(candidate autoCompleteStrategy) bool {
		return candidate.name == strategy
	})
	if index < 0 {
		return 0, fmt.Errorf("unknown merge strategy %q: use merge, squash, rebase or rebaseMerge", strategy)
	}
	if governed && !allowed[strategy] {
		return 0, fmt.Errorf(
			"merge strategy %q is not one the target branch's merge-strategy policy allows, so the pull request could never complete",
			strategy,
		)
	}
	return autoCompleteStrategies()[index].value, nil
}

// allowedMergeStrategies returns the strategies every blocking merge-strategy
// policy that applies to the pull request accepts, and whether any applies.
func allowedMergeStrategies(evaluations []policyEvaluation) (map[string]bool, bool) {
	var allowed map[string]bool
	for _, evaluation := range evaluations {
		configuration := evaluation.Configuration
		if configuration.Type.ID != mergeStrategyPolicyTypeID || !configuration.IsBlocking {
			continue
		}
		accepted := strategiesAcceptedBy(configuration.Settings)
		if allowed == nil {
			allowed = accepted
			continue
		}
		for name := range allowed {
			if !accepted[name] {
				delete(allowed, name)
			}
		}
	}
	return allowed, allowed != nil
}

// strategiesAcceptedBy reads the strategies one merge-strategy policy accepts.
func strategiesAcceptedBy(settings map[string]any) map[string]bool {
	accepted := map[string]bool{}
	for _, candidate := range autoCompleteStrategies() {
		if enabled, _ := settings[candidate.setting].(bool); enabled {
			accepted[candidate.name] = true
		}
	}
	if len(accepted) > 0 {
		return accepted
	}
	if squash, ok := settings[legacySquashSetting].(bool); ok {
		if squash {
			accepted["squash"] = true
		} else {
			accepted["merge"] = true
		}
	}
	return accepted
}

// optionalPolicyIDs returns the configuration ids of the optional policies that
// apply to the pull request, sorted and without duplicates. It is never nil, so
// the request always states the list, an empty one included.
func optionalPolicyIDs(evaluations []policyEvaluation) []int {
	ids := []int{}
	for _, evaluation := range evaluations {
		if !evaluation.Configuration.IsBlocking {
			ids = append(ids, evaluation.Configuration.ID)
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}
