package webapi

import (
	"context"
	"net/http"

	"github.com/google/go-github/v84/github"
	"github.com/umunevich/github-release-notification-api/internal/repository/webapi/giterror"
)

type GitHubApiRepo struct {
	client *github.Client
}

func NewGitHubRepo(token string) *GitHubApiRepo {
	return &GitHubApiRepo{
		client: github.NewClient(nil).WithAuthToken(token),
	}
}

func (r *GitHubApiRepo) RepoExists(ctx context.Context, owner, repo string) (bool, error) {
	_, resp, err := r.client.Repositories.Get(ctx, owner, repo)

	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return false, nil
		}

		if resp != nil && resp.StatusCode == http.StatusTooManyRequests {
			return false, giterror.RateLimit(err, "GitHubApiRepo.RepoExists")
		}

		return false, giterror.NotGetRepo(err, "GitHubApiRepo.RepoExists")
	}

	return true, nil
}

func (r *GitHubApiRepo) GetLatestRelease(ctx context.Context, owner, repo string) (string, error) {
	release, resp, err := r.client.Repositories.GetLatestRelease(ctx, owner, repo)

	if err != nil {
		if resp != nil && resp.StatusCode == 404 {
			return "", nil
		}

		return "", giterror.NotGetLatestRelease(err, "GitHubApiRepo.GetLatestRelease")
	}

	if release == nil || release.TagName == nil {
		return "", nil
	}

	return *release.TagName, nil
}
