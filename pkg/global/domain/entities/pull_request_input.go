package entities

// PullRequestInput contains the data needed to create a pull request.
type PullRequestInput struct {
	SourceBranch string
	TargetBranch string
	Title        string
	Description  string
	// AutoComplete sets the new pull request to complete on its own once its
	// policies pass, with the merge strategy the target branch's policy allows
	// (see [PullRequestAutoCompleter]). Only Azure DevOps acts on it; a failure
	// to set it is logged, never returned, because the pull request exists.
	AutoComplete bool
}
