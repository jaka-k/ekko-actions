package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// run executes the CLI with args and returns everything written to stdout/stderr.
func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	root := newRootCmd()
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	_, err := root.ExecuteContextC(context.Background())
	return out.String(), err
}

func TestRootHelpShowsBannerAndCommands(t *testing.T) {
	for _, args := range [][]string{nil, {"--help"}, {"help"}} {
		out, err := run(t, args...)
		if err != nil {
			t.Fatalf("ekko %v: %v", args, err)
		}
		for _, want := range []string{bannerRows[0], "set-image", "promote", "autodev", "version"} {
			if !strings.Contains(out, want) {
				t.Errorf("ekko %v: output missing %q", args, want)
			}
		}
	}
}

func TestSubcommandHelpHasNoBanner(t *testing.T) {
	out, err := run(t, "set-image", "--help")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, bannerRows[0]) {
		t.Error("set-image --help printed the banner")
	}
	if !strings.Contains(out, "--image") {
		t.Error("set-image --help is missing its flags")
	}
}

func TestVersion(t *testing.T) {
	out, err := run(t, "version")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "ekko dev (commit none") {
		t.Errorf("version output = %q", out)
	}

	out, err = run(t, "--version")
	if err != nil {
		t.Fatal(err)
	}
	if out != "ekko "+versionString()+"\n" {
		t.Errorf("--version output = %q", out)
	}
}

func TestRequiredFlags(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"set-image"}, `"env", "image"`},
		{[]string{"set-image", "--env", "dev"}, `"image"`},
		{[]string{"promote", "--image", "ghcr.io/org/app"}, `"from", "to"`},
	}
	for _, tt := range tests {
		_, err := run(t, tt.args...)
		if err == nil || !strings.Contains(err.Error(), "required flag(s) "+tt.want) {
			t.Errorf("ekko %v: err = %v, want required flag(s) %s", tt.args, err, tt.want)
		}
	}
}

func TestUnimplementedCommandsFail(t *testing.T) {
	tests := [][]string{
		{"set-image", "--env", "dev", "--image", "ghcr.io/org/app:abc1234-dev"},
		{"promote", "--image", "ghcr.io/org/app", "--from", "abc1234", "--to", "v1.0.0"},
		{"autodev"},
	}
	for _, args := range tests {
		_, err := run(t, args...)
		if err == nil || !strings.Contains(err.Error(), "not implemented yet") {
			t.Errorf("ekko %v: err = %v, want not implemented", args, err)
		}
	}
}

func TestUnknownCommand(t *testing.T) {
	if _, err := run(t, "generate-images"); err == nil {
		t.Error("removed command generate-images still runs")
	}
}
