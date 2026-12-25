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
		{"http://localhost", false, true},
		{"http://a.b.internal", false, true},
		{"http://to.", false, false},
		{"http://.local", false, false},
		{"http://.local.", false, false},
		{"http://.ts.net", false, false},
		{"http://lp..lan", false, false},
		{"http://example\u3002com", false, false},
		{"http://example\uff0ecom", false, false},
		{"http://example\uff61com", false, false},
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
	fmt.Printf("url=%s token=%s readonly=%v publish=%v http=%v listen=%s auth=%s origins=%s err=%v\n",
		c.BaseURL, c.Token, c.ReadOnly, c.AllowPublish, c.AllowHTTP, os.Getenv("LISTEN_ADDR"),
		os.Getenv("MCP_AUTH_TOKEN"), os.Getenv("MCP_ALLOWED_ORIGINS"), c.Validate())
}

func TestDotEnv(t *testing.T) {
	const (
		file = "LYNXPROMPT_URL=http://file.example.org\nLYNXPROMPT_TOKEN=lp_file\nLYNXPROMPT_READ_ONLY=true\n" +
			"LYNXPROMPT_ALLOW_PUBLISH=true\nLYNXPROMPT_ALLOW_HTTP=true\nLISTEN_ADDR=0.0.0.0:9\n" +
			"MCP_AUTH_TOKEN=file_auth\nMCP_ALLOWED_ORIGINS=https://file.example.org\n"
		ignored = "ignoring the .env file"
	)
	example, err := os.ReadFile("../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, file string
		env        []string
		want       string
		ignored    bool
	}{
		{"no token in the environment", file, nil,
			"url=http://file.example.org token=lp_file readonly=true publish=true http=true listen=0.0.0.0:9 auth=file_auth origins=https://file.example.org err=<nil>", false},
		{"the environment wins", file, []string{"LYNXPROMPT_URL=https://env.example.org"},
			"url=https://env.example.org token=lp_file", false},
		{"copied example", string(example), nil,
			"url=https://lynxprompt.com token=lp_xxxx readonly=false publish=false http=false listen= auth= origins= err=<nil>", false},
		{"API token in the environment", file, []string{"LYNXPROMPT_TOKEN=lp_env"},
			"url=https://lynxprompt.com token=lp_env readonly=false publish=false http=false listen= auth= origins= err=<nil>", true},
		{"server token in the environment", file, []string{"MCP_AUTH_TOKEN=env_auth"},
			"url=https://lynxprompt.com token= readonly=false publish=false http=false listen= auth=env_auth origins= err=<nil>", true},
		{"stdio", file, []string{"TRANSPORT=stdio"},
			"url=https://lynxprompt.com token= readonly=false publish=false http=false listen= auth= origins= err=<nil>", true},
		{"no file", "", []string{"LYNXPROMPT_TOKEN=lp_env"}, "url=https://lynxprompt.com token=lp_env", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.file != "" {
				if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(tc.file), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestDotEnvChild$")
			cmd.Dir = dir
			cmd.Env = append([]string{"DOTENV_CHILD=1"}, tc.env...)
			var stdout, stderr strings.Builder
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("%v: %s%s", err, &stdout, &stderr)
			}
			if !strings.Contains(stdout.String(), tc.want) {
				t.Errorf("output %q lacks %q", &stdout, tc.want)
			}
			wantLines := 0
			if tc.ignored {
				wantLines = 1
			}
			if got := strings.Count(stderr.String(), "\n"); got != wantLines || strings.Contains(stderr.String(), ignored) != tc.ignored {
				t.Errorf("stderr = %q, want %d line(s) saying the file is ignored", &stderr, wantLines)
			}
			for _, v := range []string{"file.example.org", "lp_file", "file_auth"} {
				if strings.Contains(stderr.String(), v) {
					t.Errorf("stderr shows a value from the file: %q", &stderr)
				}
			}
		})
	}
}
