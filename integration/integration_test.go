//go:build e2e

// Package integration runs the built plugin inside TFLint.
package integration

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

type result struct {
	Issues []struct {
		Rule struct {
			Name string `json:"name"`
		} `json:"rule"`
		Range struct {
			Filename string `json:"filename"`
			Start    struct {
				Line int `json:"line"`
			} `json:"start"`
		} `json:"range"`
	} `json:"issues"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

func TestIntegration(t *testing.T) {
	pluginDir := buildPlugin(t)

	cases := []struct {
		dir string
		// want has one `<file>:<line> <rule>` entry for each issue.
		want []string
	}{
		{
			dir: "bad",
			want: []string{
				"main.tf:4 anthropic_provider_unofficial_source",
				"main.tf:14 anthropic_hardcoded_secret",
				"main.tf:23 anthropic_environment_packages_blocked",
				"main.tf:32 anthropic_unrestricted_networking",
				"main.tf:40 anthropic_write_only_version_missing",
				"main.tf:52 anthropic_federation_rule_missing_condition",
				"main.tf:60 anthropic_beta_type_superseded",
			},
		},
		{dir: "good"},
		{
			dir: "json",
			want: []string{
				"main.tf.json:5 anthropic_hardcoded_secret",
				"main.tf.json:14 anthropic_environment_packages_blocked",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.dir, func(t *testing.T) {
			got := runTFLint(t, pluginDir, filepath.Join("testdata", tc.dir))
			slices.Sort(got)
			slices.Sort(tc.want)
			if !slices.Equal(got, tc.want) {
				t.Errorf("got:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

// buildPlugin builds the plugin into a temporary plugin directory.
func buildPlugin(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	binary := filepath.Join(dir, "tflint-ruleset-anthropic")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", binary, "..").CombinedOutput(); err != nil {
		t.Fatalf("failed to build the plugin: %s\n%s", err, out)
	}
	return dir
}

// runTFLint returns the issues that TFLint reports for a directory.
func runTFLint(t *testing.T, pluginDir, dir string) []string {
	t.Helper()

	cmd := exec.Command("tflint", "--format", "json", "--force")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TFLINT_PLUGIN_DIR="+pluginDir)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("failed to run tflint: %s\n%s", err, out)
	}

	var parsed result
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("failed to parse the output: %s\n%s", err, out)
	}
	for _, e := range parsed.Errors {
		t.Errorf("tflint reported an error: %s", e.Message)
	}

	var issues []string
	for _, issue := range parsed.Issues {
		issues = append(issues, fmt.Sprintf("%s:%d %s", issue.Range.Filename, issue.Range.Start.Line, issue.Rule.Name))
	}
	return issues
}
