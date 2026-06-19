package congoco

import (
	"path/filepath"

	"congoco/internal/config"
	"congoco/internal/repo"
)

type Package struct {
	Name              string
	Path              string
	Include           []string
	ChangelogFileName string
	ChangelogPath     string
	Commits           []repo.Commit
}

func LoadPackages(cfg *config.Config, r *repo.Repo) ([]Package, error) {
	pckgs := []Package{}
	for name, param := range cfg.Packages {

		pckgChangelogFileName := param.ChangelogFileName
		if pckgChangelogFileName == "" {
			pckgChangelogFileName = cfg.ChangelogFileName
		}

		pckgChangelogPath := param.ChangelogPath
		if pckgChangelogPath == "" {
			pckgChangelogPath = filepath.Join(param.Path, pckgChangelogFileName)
		}

		pckg := Package{
			Name:              name,
			Path:              param.Path,
			Include:           append(param.Include, param.Path),
			ChangelogFileName: pckgChangelogFileName,
			ChangelogPath:     pckgChangelogPath,
			Commits:           []repo.Commit{},
		}
		pckgs = append(pckgs, pckg)
	}
	return pckgs, nil
}
