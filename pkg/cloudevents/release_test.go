package cloudevents

import (
	"encoding/json"
	"testing"
)

func TestReleaseCreatedFindingsSummaryJSON(t *testing.T) {
	const payload = `{"findings_summary":{"low":1,"medium":2,"high":3,"critical":4}}`
	want := Summary{Low: 1, Medium: 2, High: 3, Critical: 4}

	var release ReleaseCreated
	if err := json.Unmarshal([]byte(payload), &release); err != nil {
		t.Fatal(err)
	}
	if release.FindingsSummary != want {
		t.Fatalf("findings summary = %+v, want %+v", release.FindingsSummary, want)
	}

	data, err := json.Marshal(release)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	var got Summary
	if err := json.Unmarshal(fields["findings_summary"], &got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("encoded findings summary = %+v, want %+v", got, want)
	}
	for _, key := range []string{
		"posture_finding_summary",
		"image_finding_summary",
		"violation_summary",
		"vulnerability_summary",
	} {
		if _, ok := fields[key]; ok {
			t.Errorf("unexpected summary key %q", key)
		}
	}
}
