package docker

import "testing"

func TestShortID(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want string
	}{
		{name: "sha256 prefix", id: "sha256:abcdef1234567890abcd", want: "abcdef123456"},
		{name: "plain long id", id: "abcdef1234567890abcd", want: "abcdef123456"},
		{name: "short id unchanged", id: "abc", want: "abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shortID(tt.id); got != tt.want {
				t.Fatalf("shortID(%q) = %q, want %q", tt.id, got, tt.want)
			}
		})
	}
}

func TestParseRepoTag(t *testing.T) {
	tests := []struct {
		name           string
		ref            string
		wantRepository string
		wantTag        string
	}{
		{name: "repo and tag", ref: "redis:7", wantRepository: "redis", wantTag: "7"},
		{name: "registry with port", ref: "localhost:5000/myapp:latest", wantRepository: "localhost:5000/myapp", wantTag: "latest"},
		{name: "no tag defaults latest", ref: "nginx", wantRepository: "nginx", wantTag: "latest"},
		{name: "dangling none", ref: "<none>:<none>", wantRepository: "<none>", wantTag: "<none>"},
		{name: "empty ref", ref: "", wantRepository: "<none>", wantTag: "<none>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository, tag := parseRepoTag(tt.ref)
			if repository != tt.wantRepository || tag != tt.wantTag {
				t.Fatalf("parseRepoTag(%q) = (%q, %q), want (%q, %q)",
					tt.ref, repository, tag, tt.wantRepository, tt.wantTag)
			}
		})
	}
}

func TestContainerName(t *testing.T) {
	if got := containerName([]string{"/my-app-db-1"}); got != "my-app-db-1" {
		t.Fatalf("containerName = %q, want my-app-db-1", got)
	}
	if got := containerName(nil); got != "" {
		t.Fatalf("containerName(nil) = %q, want empty", got)
	}
}

func TestIsSystemNetwork(t *testing.T) {
	for _, name := range []string{"bridge", "host", "none"} {
		if !isSystemNetwork(name) {
			t.Fatalf("expected %q to be a system network", name)
		}
	}
	if isSystemNetwork("myapp_default") {
		t.Fatal("expected custom network to not be system network")
	}
}
