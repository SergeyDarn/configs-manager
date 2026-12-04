// Package manager provides main application logic
package manager

import (
	"os"
	"path/filepath"
	"sync"

	"charm.land/log/v2"
	"github.com/SergeyDarn/git-repos-manager/env"
	reposManager "github.com/SergeyDarn/git-repos-manager/manager"
	errc "github.com/SergeyDarn/go-utils/errorcolor"
	"github.com/SergeyDarn/go-utils/json"
	logc "github.com/SergeyDarn/go-utils/logcolor"
)

func Init(shouldCloneRepos bool) {
	if shouldCloneRepos {
		reposManager.Init(log.DebugLevel)
	} else {
		// Required to set repos directory
		env.Init()
	}

	cwd, err := os.Getwd()
	errc.Handle(err, "couldn't get current working directory")

	var waitGroup sync.WaitGroup

	configJSON := ReadConfigJSON()
	for _, config := range configJSON.Configs {
		waitGroup.Add(1)

		go func() {
			linkConfig(config, cwd)
			defer waitGroup.Done()
		}()
	}

	waitGroup.Wait()
}

type Config struct {
	Src  string
	Dist string
}

type ConfigJSON struct {
	Configs []Config
}

const configFile = "configs.json"

func ReadConfigJSON() ConfigJSON {
	return json.Read[ConfigJSON](configFile)
}

func Symlink(src string, dist string) {
	err := os.Symlink(src, dist)
	if err == nil {
		logc.Successf("symlink to %s successfully created", dist)
		return
	}

	logc.Errorf(
		err,
		"couldn't create symlink for config %s %s",
		src,
		dist,
	)
}

func linkConfig(config Config, cwd string) {
	_, err := os.Lstat(config.Dist)
	isDistExists := !os.IsNotExist(err)

	if err != nil && isDistExists {
		logc.Errorf(err, "skipping %s", config.Src)
		return
	}

	if isDistExists {
		err = os.RemoveAll(config.Dist)
		if err != nil {
			logc.Errorf(err, "error while deleting symlink; dist %s", config.Dist)
			return
		}
	}

	srcFullPath := filepath.Join(
		cwd,
		env.GetReposDir(),
		config.Src,
	)
	Symlink(srcFullPath, config.Dist)
}
