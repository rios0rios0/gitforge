package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	gh "github.com/google/go-github/v93/github"
	globalEntities "github.com/rios0rios0/gitforge/v4/pkg/global/domain/entities"
	log "github.com/sirupsen/logrus"
)

func (p *Provider) DiscoverRepositories(
	ctx context.Context,
	org string,
) ([]globalEntities.Repository, error) {
	repos, err := p.discoverOrgRepos(ctx, org)
	if err != nil {
		var ghErr *gh.ErrorResponse
		if errors.As(err, &ghErr) && ghErr.Response.StatusCode == http.StatusNotFound {
			log.Debugf("Not an organization %q, falling back to user repos: %v", org, err)
			return p.discoverUserRepos(ctx, org)
		}
		return nil, err
	}
	return repos, nil
}

func (p *Provider) discoverOrgRepos(
	ctx context.Context,
	org string,
) ([]globalEntities.Repository, error) {
	var allRepos []globalEntities.Repository
	opts := &gh.RepositoryListByOrgOptions{
		PerPage: perPage,
	}

	for {
		repos, resp, err := p.client.Repositories.ListByOrg(ctx, org, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list org repos: %w", err)
		}

		for _, r := range repos {
			allRepos = append(allRepos, githubRepoToDomain(r, org))
		}

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allRepos, nil
}

func (p *Provider) discoverUserRepos(
	ctx context.Context,
	user string,
) ([]globalEntities.Repository, error) {
	// /users/{user}/repos only returns public repos, while /user/repos returns
	// every repo the token reaches, private ones included
	authenticatedUser, _, err := p.client.Users.Get(ctx, "")
	if err != nil {
		log.Debugf("Could not identify the authenticated user, listing only the public repos of %q: %v", user, err)
		return p.discoverPublicUserRepos(ctx, user)
	}
	if strings.EqualFold(authenticatedUser.GetLogin(), user) {
		log.Debugf("Authenticated user matches %q, using authenticated endpoint for private repos", user)
		return p.discoverAuthenticatedUserRepos(ctx, user)
	}

	// another account's token, such as a machine user's: the public listing misses the
	// private repos the owner shares with it as a collaborator, so those are added from
	// /user/repos. A token that only reads public repos keeps exactly the public listing
	publicRepos, err := p.discoverPublicUserRepos(ctx, user)
	if err != nil {
		return nil, err
	}

	sharedRepos, err := p.discoverCollaboratorRepos(ctx, user)
	if err != nil {
		log.Warnf("Could not list the repos %q shares with %q, keeping only its public repos: %v",
			user, authenticatedUser.GetLogin(), err)
		return publicRepos, nil
	}

	return appendUnseenRepos(publicRepos, sharedRepos), nil
}

// discoverCollaboratorRepos lists the repos owned by the given user that the authenticated
// user was added to as a collaborator, private ones included.
func (p *Provider) discoverCollaboratorRepos(
	ctx context.Context,
	user string,
) ([]globalEntities.Repository, error) {
	var allRepos []globalEntities.Repository
	opts := &gh.RepositoryListByAuthenticatedUserOptions{
		PerPage:     perPage,
		Affiliation: "collaborator",
	}

	for {
		repos, resp, err := p.client.Repositories.ListByAuthenticatedUser(ctx, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list collaborator repos: %w", err)
		}

		for _, r := range repos {
			if strings.EqualFold(r.GetOwner().GetLogin(), user) {
				allRepos = append(allRepos, githubRepoToDomain(r, user))
			}
		}

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allRepos, nil
}

// appendUnseenRepos appends to repos every entry of extra whose ID is not already present,
// keeping the order of both lists.
func appendUnseenRepos(repos, extra []globalEntities.Repository) []globalEntities.Repository {
	seen := make(map[string]struct{}, len(repos)+len(extra))
	for _, r := range repos {
		seen[r.ID] = struct{}{}
	}

	for _, r := range extra {
		if _, ok := seen[r.ID]; ok {
			continue
		}
		seen[r.ID] = struct{}{}
		repos = append(repos, r)
	}

	return repos
}

func (p *Provider) discoverAuthenticatedUserRepos(
	ctx context.Context,
	user string,
) ([]globalEntities.Repository, error) {
	var allRepos []globalEntities.Repository
	opts := &gh.RepositoryListByAuthenticatedUserOptions{
		PerPage:     perPage,
		Affiliation: "owner",
	}

	for {
		repos, resp, err := p.client.Repositories.ListByAuthenticatedUser(ctx, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list authenticated user repos: %w", err)
		}

		for _, r := range repos {
			allRepos = append(allRepos, githubRepoToDomain(r, user))
		}

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allRepos, nil
}

// discoverPublicUserRepos lists the public repos the given user owns. With `type=all` the
// listing also returns the repos the user only collaborates on, which other accounts own, so
// those are skipped instead of being labeled as the user's.
func (p *Provider) discoverPublicUserRepos(
	ctx context.Context,
	user string,
) ([]globalEntities.Repository, error) {
	var allRepos []globalEntities.Repository
	opts := &gh.RepositoryListByUserOptions{
		PerPage: perPage,
		Type:    "all",
	}

	for {
		repos, resp, err := p.client.Repositories.ListByUser(ctx, user, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list user repos for %q: %w", user, err)
		}

		for _, r := range repos {
			if strings.EqualFold(r.GetOwner().GetLogin(), user) {
				allRepos = append(allRepos, githubRepoToDomain(r, user))
			}
		}

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allRepos, nil
}

func githubRepoToDomain(r *gh.Repository, org string) globalEntities.Repository {
	defaultBranch := defaultBranchName
	if r.DefaultBranch != nil {
		defaultBranch = *r.DefaultBranch
	}
	return globalEntities.Repository{
		ID:            strconv.FormatInt(r.GetID(), 10),
		Name:          r.GetName(),
		Organization:  org,
		DefaultBranch: "refs/heads/" + defaultBranch,
		RemoteURL:     r.GetCloneURL(),
		SSHURL:        r.GetSSHURL(),
		ProviderName:  providerName,
		IsFork:        r.GetFork(),
		IsArchived:    r.GetArchived(),
		IsDisabled:    r.GetDisabled(),
	}
}
