package config

import (
	"strings"
	"testing"
)

func TestActiveProfileConfigForgejo(t *testing.T) {
	cfg := &Config{
		DefaultProfile: "home",
		DefaultPrivate: true,
		Profiles: map[string]Profile{
			"home": {
				Provider: forgejoProvider,
				URL:      "https://forgejo.example.com/",
				Token:    "forgejo-token",
			},
		},
	}

	remote, provider, err := cfg.ActiveProfileConfig()
	if err != nil {
		t.Fatalf("ActiveProfileConfig() error = %v", err)
	}
	if provider != forgejoProvider || remote.ForgejoURL != "https://forgejo.example.com" || remote.Token != "forgejo-token" {
		t.Fatalf("unexpected Forgejo remote config: provider=%q url=%q token=%q", provider, remote.ForgejoURL, remote.Token)
	}
}

func TestActiveProfileConfigGitHub(t *testing.T) {
	cfg := &Config{
		DefaultProfile: "github",
		Profiles: map[string]Profile{
			"github": {
				Provider: githubProvider,
				URL:      defaultGitHubAPIURL,
				Token:    "github-token",
			},
		},
	}

	remote, provider, err := cfg.ActiveProfileConfig()
	if err != nil {
		t.Fatalf("ActiveProfileConfig() error = %v", err)
	}
	if provider != githubProvider || remote.GitHubAPIURL != defaultGitHubAPIURL || remote.GitHubToken != "github-token" {
		t.Fatalf("unexpected GitHub remote config: provider=%q url=%q token=%q", provider, remote.GitHubAPIURL, remote.GitHubToken)
	}
}

func TestActiveProfileConfigLocal(t *testing.T) {
	cfg := &Config{
		DefaultProfile: "home",
		Profiles: map[string]Profile{
			"home": {Provider: localProvider, URL: `G:\git-servers`},
		},
	}

	active, provider, err := cfg.ActiveProfileConfig()
	if err != nil {
		t.Fatalf("ActiveProfileConfig() error = %v", err)
	}
	if provider != localProvider || active.LocalRepoPath != `G:\git-servers` {
		t.Fatalf("unexpected local profile config: provider=%q path=%q", provider, active.LocalRepoPath)
	}
}

func TestActiveProfileConfigRequiresDefaultProfile(t *testing.T) {
	cfg := &Config{Profiles: map[string]Profile{}}
	if _, _, err := cfg.ActiveProfileConfig(); err == nil {
		t.Fatal("ActiveProfileConfig() should require a default profile")
	}
}

func TestHandleCommandRequiresDashedSubcommand(t *testing.T) {
	cfg := &Config{Profiles: map[string]Profile{}}
	err := HandleCommand(cfg, []string{"ls"})
	if err == nil || !strings.Contains(err.Error(), "未知 conf 子命令") {
		t.Fatalf("HandleCommand(ls) error = %v, want unknown command error", err)
	}
}
