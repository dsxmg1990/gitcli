package gitea

import "strings"

const (
	RemoteTargetForgejo = "forgejo"
	RemoteTargetGitHub  = "github"
)

func ParseRemoteTarget(args []string) (string, []string) {
	if len(args) > 0 && strings.EqualFold(args[0], "-gh") {
		return RemoteTargetGitHub, args[1:]
	}
	return RemoteTargetForgejo, args
}
