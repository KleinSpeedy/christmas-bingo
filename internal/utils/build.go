package utils

import (
	"fmt"
	"regexp"
	"runtime/debug"
	"strconv"

	"github.com/kleinspeedy/christmas-bingo/internal/models"
)

var versionRegex = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)(?:-(?:.*-)?([a-f0-9]+))?(?:\+.*)?$`)

func GetVersion() (models.AppVersion, error) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return models.AppVersion{}, fmt.Errorf("could not read build info")
	}

	matches := versionRegex.FindStringSubmatch(info.Main.Version)
	if len(matches) < 4 {
		return models.AppVersion{}, fmt.Errorf("invalid version format: %q", info.Main.Version)
	}

	// atoi cant fail after regex matched it
	major, _ := strconv.Atoi(matches[1])
	minor, _ := strconv.Atoi(matches[2])
	bugfix, _ := strconv.Atoi(matches[3])

	return models.AppVersion{
		Major:  major,
		Minor:  minor,
		Bugfix: bugfix,
		Hash:   matches[4],
	}, nil
}
