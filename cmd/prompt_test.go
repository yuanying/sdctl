package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI_PromptTextSentVerbatim(t *testing.T) {
	for _, tc := range cliCases() {
		t.Run(tc.name, func(t *testing.T) {
			prompt := "watercolor"
			if tc.name == "txt2img" {
				prompt += "\n" + strings.Repeat("blue sky, ", 40)
			}
			srv := newFakeServer(t)
			t.Setenv("SDCTL_URL", srv.URL)
			t.Setenv("SDCTL_OUTPUT_DIR", t.TempDir())
			t.Setenv("SDCTL_PARAMS", writeParams(t, "negative_prompt: blur\n"))
			args := []string{tc.name, "--prompt", prompt}
			if tc.name != "txt2img" {
				args = append(args, writePNG(t))
			}
			runCLI(t, args...)
			body := srv.body(tc.endpoint)
			if body["prompt"] != prompt || body["negative_prompt"] != "blur" {
				t.Fatalf("unexpected prompts: %v", body)
			}
		})
	}
}

func TestCLI_PromptFileWithoutExtensionAllowsPositionalOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scene")
	if err := os.WriteFile(path, []byte("prompt: lake\nnegative_prompt: fog\n"), 0600); err != nil {
		t.Fatal(err)
	}
	srv := newFakeServer(t)
	t.Setenv("SDCTL_URL", srv.URL)
	t.Setenv("SDCTL_OUTPUT_DIR", t.TempDir())
	runCLI(t, "txt2img", "--prompt", path, "forest")
	body := srv.body("/sdapi/v1/txt2img")
	if body["prompt"] != "forest" || body["negative_prompt"] != "fog" {
		t.Fatalf("unexpected prompts: %v", body)
	}
}

func TestCLI_PromptFileErrorsAreNotTreatedAsText(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken")
	if err := os.WriteFile(broken, []byte("prompt: ["), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SDCTL_URL", newFakeServer(t).URL)
	t.Setenv("SDCTL_OUTPUT_DIR", t.TempDir())
	for _, path := range []string{dir, broken, filepath.Join(dir, "missing.yaml"), filepath.Join(dir, "missing.yml")} {
		_, err := runCLIErr(t, "txt2img", "--prompt", path)
		if err == nil || !strings.Contains(err.Error(), "loading prompt file") {
			t.Errorf("expected prompt file error for %q, got %v", path, err)
		}
	}
}

func TestCLI_DanglingPromptSymlinkFailsBeforeGeneration(t *testing.T) {
	link := filepath.Join(t.TempDir(), "scene")
	if err := os.Symlink("missing.yaml", link); err != nil {
		t.Fatal(err)
	}
	srv := newFakeServer(t)
	t.Setenv("SDCTL_URL", srv.URL)
	t.Setenv("SDCTL_OUTPUT_DIR", t.TempDir())

	_, err := runCLIErr(t, "txt2img", "--prompt", link)
	if err == nil {
		t.Error("expected an error for a dangling prompt symlink")
	}
	if srv.body("/sdapi/v1/txt2img") != nil {
		t.Error("unexpected generation request for a dangling prompt symlink")
	}
}

func TestCLI_UsageErrorsGiveOnlyErrorAndHelpHint(t *testing.T) {
	defer rootCmd.SetErr(nil)
	defer rootCmd.SetOut(nil)
	for _, tc := range []struct {
		args    []string
		command string
	}{
		{[]string{"txt2img", "--unknown"}, "txt2img"},
		{[]string{"img2img"}, "img2img"},
		{[]string{"hires", "input.png"}, "hires"},
		{[]string{"models", "set"}, "models set"},
		{[]string{"txt2img", "--quality", "0", "lake"}, "txt2img"},
	} {
		var stderr, usage bytes.Buffer
		rootCmd.SetErr(&stderr)
		rootCmd.SetOut(&usage)
		out, err := runCLIErr(t, tc.args...)
		lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
		if err == nil || out != "" || usage.Len() != 0 || len(lines) != 2 || !strings.Contains(lines[1], "sdctl "+tc.command+" --help") {
			t.Errorf("%v: stdout %q, stderr %q, error %v", tc.args, out+usage.String(), stderr.String(), err)
		}
	}
}
