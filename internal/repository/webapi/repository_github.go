package webapi

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/go-github/v84/github"
)

type RepositoryGitHubAPI struct {
	client *github.Client
}

func NewGitHubRepo(token string) *RepositoryGitHubAPI {
	return &RepositoryGitHubAPI{
		client: github.NewClient(nil).WithAuthToken(token),
	}
}

func (r *RepositoryGitHubAPI) RepoExists(ctx context.Context, owner, repo string) (bool, error) {
	_, resp, err := r.client.Repositories.Get(ctx, owner, repo)

	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return false, nil
		}

		if resp != nil && resp.StatusCode == http.StatusTooManyRequests {
			return false, fmt.Errorf("github rate limit exceeded: %w", err)
		}

		return false, fmt.Errorf("github api error: %w", err)
	}

	return true, nil
}

func (r *RepositoryGitHubAPI) GetLatestRelease(ctx context.Context, owner, repo string) (string, error) {
	release, resp, err := r.client.Repositories.GetLatestRelease(ctx, owner, repo)

	if err != nil {
		if resp != nil && resp.StatusCode == 404 {
			return "", nil
		}

		return "", fmt.Errorf("GitHubAPI.GetLatestRelease: %w", err)
	}

	if release == nil || release.TagName == nil {
		return "", nil
	}

	return *release.TagName, nil
}
