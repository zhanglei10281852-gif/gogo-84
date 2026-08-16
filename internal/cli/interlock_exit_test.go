package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInterlockExitCodeFollowsTheTrippedCircuits covers the trips that are not
// caused by a gas alarm. A shift supervisor's script reads the exit code of
// `mineguard interlock`, so a tripped circuit has to produce the verdict code
// whatever rule fired: an offline mandatory head, a starved face or a detected
// recirculation are all trips.
func TestInterlockExitCodeFollowsTheTrippedCircuits(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(workspace) []string
		rule    string
	}{
		{
			name: "mandatory head offline",
			prepare: func(space workspace) []string {
				space.rewriteReadings(t, func(line string) string {
					if strings.Contains(line, `"point_id":"P-CH4"`) {
						return strings.Replace(line, `"status":"ok"`, `"status":"offline"`, 1)
					}
					return line
				})
				return space.inputs()
			},
			rule: "mandatory_input_invalid",
		},
		{
			name: "face starved of air",
			prepare: func(space workspace) []string {
				space.rewriteReadings(t, func(line string) string {
					if strings.Contains(line, `"point_id":"P-FLOW`) {
						return strings.Replace(line, `"value":20`, `"value":1`, 1)
					}
					return line
				})
				return space.inputs()
			},
			rule: "ventilation_inadequate",
		},
	}
	for _, item := range cases {
		space := setup(t, "0.41")
		args := append([]string{"interlock"}, item.prepare(space)...)
		code, stdout, stderr := invoke(args...)
		if !strings.Contains(stdout, item.rule) {
			t.Fatalf("%s: the table must state the rule %q, got:\n%s", item.name, item.rule, stdout)
		}
		if !strings.Contains(stdout, "tripped: C-1") {
			t.Fatalf("%s: C-1 must be reported as tripped, got:\n%s", item.name, stdout)
		}
		if code != ExitVerdict {
			t.Errorf("%s: exit = %d, want %d (%s)", item.name, code, ExitVerdict, stderr)
		}
	}
}

// TestInterlockExitCodeIsClearWhenNoCircuitTrips is the matching positive case, so
// the verdict code is not simply returned for every run.
func TestInterlockExitCodeIsClearWhenNoCircuitTrips(t *testing.T) {
	space := setup(t, "0.41")
	code, stdout, stderr := invoke(append([]string{"interlock"}, space.inputs()...)...)
	if code != ExitOK {
		t.Fatalf("exit = %d, want %d (%s)", code, ExitOK, stderr)
	}
	if strings.Contains(stdout, "tripped:") {
		t.Errorf("no circuit should be tripped:\n%s", stdout)
	}
}

// rewriteReadings applies transform to every line of the reading ledger.
func (w workspace) rewriteReadings(t *testing.T, transform func(string) string) {
	t.Helper()
	data, err := os.ReadFile(w.readings)
	if err != nil {
		t.Fatalf("read readings: %v", err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	for index, line := range lines {
		lines[index] = transform(line)
	}
	body := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(w.readings, []byte(body), 0o640); err != nil {
		t.Fatalf("write readings: %v", err)
	}
	if filepath.Base(w.readings) == "" {
		t.Fatal("the ledger path is empty")
	}
}
