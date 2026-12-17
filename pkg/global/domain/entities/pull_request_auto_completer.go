package entities

import "context"

// PullRequestAutoCompleter is implemented by providers that can set a pull
// request to complete on its own once every policy it must pass has passed:
// Azure DevOps' auto-complete.
//
// It is an optional extension of [ReviewProvider] rather than a method on it, so
// adding it breaks no existing implementation; consumers type-assert to it, the
// same way they do for [OpenPullRequestFinder].
type PullRequestAutoCompleter interface {
	// EnableAutoComplete sets the pull request to complete on its own, as the
	// identity the provider's token authenticates as, with the given merge
	// strategy ("merge", "squash", "rebase" or "rebaseMerge"). An empty strategy
	// takes the one the target branch's merge-strategy policy allows. A strategy
	// that policy forbids is refused, because the pull request could then never
	// complete. [WithDeleteSourceBranch] is honoured; [WithBypassPolicy] is
	// refused, because auto-complete means waiting for the policies.
	//
	// It never overrides a person: it reports false, and changes nothing, when
	// auto-complete is set on the pull request or its history shows it was set
	// or cancelled before, so whoever cancelled it keeps it cancelled. It fails
	// on a draft, on a pull request that is not active, and on one that no
	// required policy applies to (yet), which auto-complete would complete at
	// once.
	EnableAutoComplete(
		ctx context.Context,
		repo Repository,
		prID int,
		strategy string,
		opts ...MergeOption,
	) (bool, error)
}
