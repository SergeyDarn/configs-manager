package main

import (
	"flag"

	"configs-manager/manager"

	"github.com/SergeyDarn/git-repos-manager/env"
	reposManager "github.com/SergeyDarn/git-repos-manager/manager"
)

// TODO: Update README
// TODO: move configs.json with my setup configs into a separate repository
func main() {
	shouldCloneRepos := flag.Bool(
		"clone",
		false,
		"Set to true on first usage to clone all your repos from the config file",
	)
	shouldPullRepos := flag.Bool(
		"pull",
		false,
		"Perform git pull in all your repos",
	)
	flag.Parse()

	if *shouldPullRepos {
		env.Init()
		reposManager.PullRepos()
		return
	}

	manager.Init(*shouldCloneRepos)
}
