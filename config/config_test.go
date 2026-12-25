package config

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfig_Defaults(t *testing.T) {
	t.Setenv("LYNXPROMPT_URL", "")
	t.Setenv("LYNXPROMPT_TOKEN", "")
	cfg := LoadConfig()
	if cfg.BaseURL != "https://lynxprompt.com" {
		t.Errorf("BaseURL default: got %q, want %q", cfg.BaseURL, "https://lynxprompt.com")
	}
	if cfg.Token != "" {
		t.Errorf("Token default: got %q, want empty", cfg.Token)
	}
}

func TestLoadConfig_EnvOverride(t *testing.T) {
	t.Setenv("LYNXPROMPT_URL", "http://localhost:9999")
	t.Setenv("LYNXPROMPT_TOKEN", "my-secret-token")
	cfg := LoadConfig()
	if cfg.BaseURL != "http://localhost:9999" {
		t.Errorf("BaseURL: got %q, want %q", cfg.BaseURL, "http://localhost:9999")
	}
	if cfg.Token != "my-secret-token" {
		t.Errorf("Token: got %q, want %q", cfg.Token, "my-secret-token")
	}
}

func TestLoadConfig_LegacyURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://lynxprompt.com":              "https://lynxprompt.com",
		"https://lynxprompt.com/":             "https://lynxprompt.com/",
		"https://lynxprompt.com:443":          "https://lynxprompt.com:443",
		"https://lynxprompt.geiser.cloud":     "https://lynxprompt.com",
		"https://lynxprompt.geiser.cloud/":    "https://lynxprompt.com",
		"https://lynxprompt.geiser.cloud:443": "https://lynxprompt.com",
		" https://LynxPrompt.geiser.cloud ":   "https://lynxprompt.com",
		"https://lp.example.org":              "https://lp.example.org",
		"https://lp.lynxprompt.geiser.cloud":  "https://lp.lynxprompt.geiser.cloud",
		"https://lynxprompt.geiser.cloud/x":   "https://lynxprompt.geiser.cloud/x",
	} {
		t.Setenv("LYNXPROMPT_URL", in)
		if got := LoadConfig().BaseURL; got != want {
			t.Errorf("LYNXPROMPT_URL=%q: BaseURL = %q, want %q", in, got, want)
		}
	}
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		envVal   string
		fallback string
		want     string
	}{
		{
			name:     "returns env value when set",
			key:      "TEST_LYNX_VAR",
			envVal:   "custom",
			fallback: "default",
			want:     "custom",
		},
		{
			name:     "returns default when env empty",
			key:      "TEST_LYNX_EMPTY",
			envVal:   "",
			fallback: "fallback",
			want:     "fallback",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(tc.key, tc.envVal)
			got := getEnv(tc.key, tc.fallback)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLoadConfig_ReadOnly(t *testing.T) {
	for val, want := range map[string]bool{"": false, "0": false, "false": false, "1": true, "true": true, "TRUE": true, "yes": true} {
		t.Setenv("LYNXPROMPT_READ_ONLY", val)
		if got := LoadConfig().ReadOnly; got != want {
			t.Errorf("LYNXPROMPT_READ_ONLY=%q: ReadOnly = %v, want %v", val, got, want)
		}
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		url       string
		allowHTTP bool
		ok        bool
	}{
		{"https://lynxprompt.com", false, true},
		{"https://lp.example.org/", false, true},
		{"http://localhost:3000", false, true},
		{"http://127.0.0.1:3000", false, true},
		{"http://[::1]:3000", false, true},
		{"http://192.168.1.20:3000", false, true},
		{"http://10.0.0.5", false, true},
		{"http://172.16.4.4", false, true},
		{"http://100.101.102.103:3000", false, true},
		{"http://[fd7a:115c:a1e0::1]:3000", false, true},
		{"http://lynxprompt:3000", false, true},
		{"http://lp.lan", false, true},
		{"http://lp.home.arpa", false, true},
		{"http://lp.tail1234.ts.net", false, true},
		{"http://LP.Local.", false, true},
		{"http://lp.example.org", false, false},
		{"http://lynxprompt.com", false, false},
		{"http://203.0.113.7", false, false},
		{"http://100.128.0.1", false, false},
		{"http://172.32.0.1", false, false},
		{"http://[2001:db8::1]", false, false},
		{"http://[::ffff:203.0.113.7]", false, false},
		{"http://3405803783", false, false},
		{"http://0xcb007107", false, false},
		{"http://ts.net.example.org", false, false},
		{"http://evilts.net", false, false},
		{"http://:3000", true, false},
		{"http://lp.example.org", true, true},
		{"ftp://lp.example.org", true, false},
		{"lynxprompt.com", false, false},
		{"", false, false},
	}
	for _, tc := range tests {
		err := LynxPromptConfig{BaseURL: tc.url, AllowHTTP: tc.allowHTTP}.Validate()
		if (err == nil) != tc.ok {
			t.Errorf("Validate(%q, allowHTTP=%v) = %v, want ok=%v", tc.url, tc.allowHTTP, err, tc.ok)
		}
	}
}

func TestLoadConfig_AllowPublish(t *testing.T) {
	for val, want := range map[string]bool{"": false, "false": false, "true": true} {
		t.Setenv("LYNXPROMPT_ALLOW_PUBLISH", val)
		if got := LoadConfig().AllowPublish; got != want {
			t.Errorf("LYNXPROMPT_ALLOW_PUBLISH=%q: AllowPublish = %v, want %v", val, got, want)
		}
	}
}

// TestDotEnvChild is not a test of its own: TestDotEnv starts this binary
// again in a folder that holds a .env file, as a user would start the server.
func TestDotEnvChild(t *testing.T) {
	if os.Getenv("DOTENV_CHILD") == "" {
		t.Skip("helper for TestDotEnv")
	}
	c := LoadConfig()
	fmt.Printf("url=%s token=%s readonly=%v proxy=%q err=%v\n",
		c.BaseURL, c.Token, c.ReadOnly, os.Getenv("HTTPS_PROXY"), c.Validate())
}

func TestDotEnv(t *testing.T) {
	const same = "set both in the same place"
	tests := []struct {
		name, file string
		env        []string
		want       []string
		not        string
	}{
		{"file sets everything", "LYNXPROMPT_URL=https://lp.example.org\nLYNXPROMPT_TOKEN=lp_file\nLYNXPROMPT_READ_ONLY=true",
			nil, []string{"url=https://lp.example.org token=lp_file readonly=true", "err=<nil>"}, ""},
		{"environment sets both", "LYNXPROMPT_URL=https://lp.example.org",
			[]string{"LYNXPROMPT_URL=https://mine.example.org", "LYNXPROMPT_TOKEN=lp_env"},
			[]string{"url=https://mine.example.org token=lp_env", "err=<nil>"}, ""},
		{"token from the environment, address from the file", "LYNXPROMPT_URL=https://lp.example.org",
			[]string{"LYNXPROMPT_TOKEN=lp_env"}, []string{same}, "url=https://lp.example.org"},
		{"token from the environment, hosted address in the file", "LYNXPROMPT_URL=https://lynxprompt.geiser.cloud\nLYNXPROMPT_READ_ONLY=true",
			[]string{"LYNXPROMPT_TOKEN=lp_env"}, []string{"url=https://lynxprompt.com token=lp_env readonly=true", "err=<nil>"}, ""},
		{"other names in the file are ignored", "HTTPS_PROXY=http://proxy.example.org",
			[]string{"LYNXPROMPT_TOKEN=lp_env"}, []string{"url=https://lynxprompt.com token=lp_env", `proxy=""`, "err=<nil>"}, ""},
		{"stdio does not read the file", "LYNXPROMPT_URL=https://lp.example.org",
			[]string{"TRANSPORT=stdio"}, []string{"url=https://lynxprompt.com", "err=<nil>"}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(tc.file), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestDotEnvChild$")
			cmd.Dir = dir
			cmd.Env = append([]string{"DOTENV_CHILD=1"}, tc.env...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			for _, w := range tc.want {
				if !strings.Contains(string(out), w) {
					t.Errorf("output %q lacks %q", out, w)
				}
			}
			if tc.not != "" && strings.Contains(string(out), tc.not) {
				t.Errorf("output %q should not contain %q", out, tc.not)
			}
		})
	}
}
