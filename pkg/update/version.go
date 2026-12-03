package update

import "regexp"

// Version is ...
type Version struct {
	CurrentVersion string `json:"current_version"`
	GitCommit      string `json:"gitCommit"`
	BuildDate      string `json:"buildDate"`
	NewVersion     string `json:"new,omitempty"`
	ReleaseURL     string `json:"release_url,omitempty"`
}

var versionInfo *Version

func SetVersion(ver *Version) {
	versionInfo = ver
}

func VersionInfo() *Version {
	return versionInfo
}

var gitDescribeRx = regexp.MustCompile(`-g([0-9a-f]+)$`)

// StripGDescribe removes the "g" prefix git describe adds to abbreviated commit hashes.
// "v0.0.17-109-gf56d5fe" → "v0.0.17-109-f56d5fe"; tags without a hash suffix are unchanged.
func StripGDescribe(v string) string {
	return gitDescribeRx.ReplaceAllString(v, "-$1")
}
