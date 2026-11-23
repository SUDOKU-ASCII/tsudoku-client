package main

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

// Android orders the versions of an app by its versionCode, not its name:
// one that does not grow, an installer takes for the version installed,
// and keeps it. mygo makes it of 1.0.0 alone, the same for each rc, so
// mygo.json sets it, as major·10⁶ + minor·10⁴ + patch·10² + the rc's
// number, or 99 for no rc, above its rcs.
func TestVersionCode(t *testing.T) {
	b, err := os.ReadFile("../../mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Version string `json:"version"`
		Android struct {
			VersionCode int `json:"versionCode"`
		} `json:"android"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	var major, minor, patch, rc int
	if n, _ := fmt.Sscanf(c.Version, "%d.%d.%d-rc%d", &major, &minor, &patch, &rc); n < 3 {
		t.Fatalf("version %q", c.Version)
	} else if n == 3 {
		rc = 99
	}
	if want := major*1_000_000 + minor*10_000 + patch*100 + rc; c.Android.VersionCode != want {
		t.Errorf("android.versionCode is %d; for %s it is %d", c.Android.VersionCode, c.Version, want)
	}
}
