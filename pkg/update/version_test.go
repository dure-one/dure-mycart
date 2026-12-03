package update

import "testing"

func TestStripGDescribe(t *testing.T) {
	cases := []struct{ in, want string }{
		{"v0.0.17-109-gf56d5fe", "v0.0.17-109-f56d5fe"},
		{"v0.0.17-0-gabcdef01", "v0.0.17-0-abcdef01"},
		{"v0.0.17", "v0.0.17"},
		{"v1.2.3-rc1", "v1.2.3-rc1"},
		{"", ""},
	}
	for _, c := range cases {
		if got := StripGDescribe(c.in); got != c.want {
			t.Errorf("StripGDescribe(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestVersion_SetAndGet(t *testing.T) {
	// NOT t.Parallel — mutates package-level versionInfo.
	prev := versionInfo
	t.Cleanup(func() { versionInfo = prev })

	if VersionInfo() != prev {
		t.Fatalf("initial VersionInfo mismatch")
	}

	want := &Version{CurrentVersion: "1.2.3", GitCommit: "abc", BuildDate: "today"}
	SetVersion(want)

	got := VersionInfo()
	if got != want {
		t.Fatalf("VersionInfo returned %p, want %p", got, want)
	}
	if got.CurrentVersion != "1.2.3" || got.GitCommit != "abc" {
		t.Errorf("unexpected fields: %+v", got)
	}

	SetVersion(nil)
	if VersionInfo() != nil {
		t.Error("VersionInfo should return nil after SetVersion(nil)")
	}
}
