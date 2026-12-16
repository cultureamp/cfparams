package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJSONFromFiles(t *testing.T) {
	dir := t.TempDir()
	fixture := func(name, contents string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	template := fixture("template.yaml", "Parameters:\n  Stage:\n    Type: String\n")
	params := fixture("parameters.yaml", "Stage: staging\n")
	tags := fixture("tags.yaml", "Stage: staging\n")
	invalidYAML := fixture("invalid.yaml", "Stage: [\n")
	missing := filepath.Join(dir, "missing.yaml")

	t.Run("CLI parameter overrides file", func(t *testing.T) {
		input := &Input{NoPrevious: true, ParametersCLI: []string{"Stage=production"}}
		got, err := jsonFromFiles(input, template, params, "")
		if err != nil {
			t.Fatal(err)
		}
		var items []ParameterItem
		if err := json.Unmarshal(got, &items); err != nil {
			t.Fatal(err)
		}
		if len(items) != 1 || items[0].ParameterKey != "Stage" || items[0].ParameterValue != "production" || items[0].UsePreviousValue {
			t.Fatalf("expected explicit Stage=production, got %s", got)
		}
	})

	t.Run("tags take precedence over template", func(t *testing.T) {
		input := &Input{ParametersCLI: []string{"Stage=production"}}
		got, err := jsonFromFiles(input, missing, "", tags)
		if err != nil {
			t.Fatal(err)
		}
		var items []jsonItem
		if err := json.Unmarshal(got, &items); err != nil {
			t.Fatal(err)
		}
		if len(items) != 1 || items[0] != (jsonItem{Key: "Stage", Value: "production"}) {
			t.Fatalf("expected Stage=production tag, got %s", got)
		}
	})

	for _, tc := range []struct {
		name, template, params, tags string
		args                         []string
		want                         string
	}{
		{name: "no source", want: "CloudFormation template or tags file required"},
		{name: "missing template", template: missing, want: "cannot read CloudFormation template"},
		{name: "missing tags do not fall back to template", template: template, tags: missing, want: "cannot read tags file"},
		{name: "missing parameter file", template: template, params: missing, want: "cannot read parameters file"},
		{name: "missing required parameter", template: template, want: "missing parameters: Stage"},
		{name: "unknown parameter", template: template, params: params, args: []string{"Stgae=production"}, want: "specified parameters not in template: Stgae"},
		{name: "malformed parameter override", template: template, args: []string{"Stage"}, want: "expected Key=value"},
		{name: "malformed tag override", tags: tags, args: []string{"Stage"}, want: "expected key=value"},
		{name: "invalid parameter YAML", template: template, params: invalidYAML, want: "error: yaml:"},
		{name: "invalid template YAML", template: invalidYAML, want: "error: yaml:"},
		{name: "invalid tag YAML", tags: invalidYAML, want: "error: yaml:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := &Input{NoPrevious: true, ParametersCLI: tc.args}
			got, err := jsonFromFiles(input, tc.template, tc.params, tc.tags)
			if got != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected no payload and error containing %q, got %q, %v", tc.want, got, err)
			}
		})
	}
}
