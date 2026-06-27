package docker

import (
	"strings"
	"testing"
)

func TestExtractComposeLabels(t *testing.T) {
	tests := []struct {
		name              string
		labels            map[string]string
		wantProject       string
		wantService       string
		wantComposeVolume string
		wantWorkingDir    string
		wantConfigFiles   string
	}{
		{
			name: "full compose labels",
			labels: map[string]string{
				composeProjectLabel:        "myapp",
				composeServiceLabel:        "postgres",
				composeVolumeLabel:         "pgdata",
				composeWorkingDirLabel:     "/home/user/projects/myapp",
				composeConfigFilesLabel:    "docker-compose.yml",
			},
			wantProject:       "myapp",
			wantService:       "postgres",
			wantComposeVolume: "pgdata",
			wantWorkingDir:    "/home/user/projects/myapp",
			wantConfigFiles:   "docker-compose.yml",
		},
		{
			name:   "nil labels",
			labels: nil,
		},
		{
			name:   "empty labels",
			labels: map[string]string{},
		},
		{
			name: "partial labels",
			labels: map[string]string{
				composeProjectLabel: "stack",
			},
			wantProject: "stack",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			project, service, composeVol, workingDir, configFiles := extractComposeLabels(tt.labels)
			if project != tt.wantProject {
				t.Fatalf("project = %q, want %q", project, tt.wantProject)
			}
			if service != tt.wantService {
				t.Fatalf("service = %q, want %q", service, tt.wantService)
			}
			if composeVol != tt.wantComposeVolume {
				t.Fatalf("composeVolume = %q, want %q", composeVol, tt.wantComposeVolume)
			}
			if workingDir != tt.wantWorkingDir {
				t.Fatalf("workingDir = %q, want %q", workingDir, tt.wantWorkingDir)
			}
			if configFiles != tt.wantConfigFiles {
				t.Fatalf("configFiles = %q, want %q", configFiles, tt.wantConfigFiles)
			}
		})
	}
}

func TestInferProjectFromVolumeName(t *testing.T) {
	tests := []struct {
		name string
		vol  string
		want string
	}{
		{name: "compose default", vol: "myapp_postgres_data", want: "myapp"},
		{name: "single suffix", vol: "myapp_data", want: "myapp"},
		{name: "no underscore", vol: "myapp", want: ""},
		{name: "leading underscore", vol: "_data", want: ""},
		{name: "empty name", vol: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := inferProjectFromVolumeName(tt.vol); got != tt.want {
				t.Fatalf("inferProjectFromVolumeName(%q) = %q, want %q", tt.vol, got, tt.want)
			}
		})
	}
}

func TestBuildVolumeContext(t *testing.T) {
	sizes := map[string]int64{
		"myapp_postgres_data": 1288490188,
	}
	containerIndex := map[string][]containerRef{
		"myapp_postgres_data": {
			{name: "myapp-db-1", project: "myapp", service: "postgres"},
		},
	}

	vol := Volume{
		Name:       "myapp_postgres_data",
		Mountpoint: "/var/lib/docker/volumes/myapp_postgres_data/_data",
		Labels: map[string]string{
			composeProjectLabel: "myapp",
			composeServiceLabel: "postgres",
		},
	}

	vc := buildVolumeContext(vol, sizes, containerIndex)
	if vc.Project != "myapp" {
		t.Fatalf("Project = %q, want myapp", vc.Project)
	}
	if vc.Service != "postgres" {
		t.Fatalf("Service = %q, want postgres", vc.Service)
	}
	if len(vc.UsedBy) != 1 || vc.UsedBy[0] != "myapp-db-1" {
		t.Fatalf("UsedBy = %v, want [myapp-db-1]", vc.UsedBy)
	}
	if vc.Size != 1288490188 {
		t.Fatalf("Size = %d, want 1288490188", vc.Size)
	}
	if vc.InferredProject != "" {
		t.Fatalf("InferredProject = %q, want empty when labels provide project", vc.InferredProject)
	}
}

func TestBuildVolumeContextNameHeuristic(t *testing.T) {
	vc := buildVolumeContext(Volume{Name: "myapp_data"}, nil, nil)
	if vc.InferredProject != "myapp" {
		t.Fatalf("InferredProject = %q, want myapp", vc.InferredProject)
	}
	if vc.Project != "myapp" {
		t.Fatalf("Project = %q, want myapp", vc.Project)
	}
}

func TestBuildVolumeContextContainerReverseLookup(t *testing.T) {
	containerIndex := map[string][]containerRef{
		"orphan_vol": {
			{name: "legacy-app-1", project: "legacy", service: "web"},
		},
	}

	vc := buildVolumeContext(Volume{Name: "orphan_vol"}, nil, containerIndex)
	if vc.Project != "legacy" {
		t.Fatalf("Project = %q, want legacy from container labels", vc.Project)
	}
	if vc.Service != "web" {
		t.Fatalf("Service = %q, want web", vc.Service)
	}
	if len(vc.UsedBy) != 1 || vc.UsedBy[0] != "legacy-app-1" {
		t.Fatalf("UsedBy = %v, want [legacy-app-1]", vc.UsedBy)
	}
}

func TestVolumeContextDescription(t *testing.T) {
	vc := VolumeContext{
		Project: "myapp",
		Service: "postgres",
		UsedBy:  []string{"myapp-db-1"},
		Size:    1288490188,
	}
	desc := vc.Description("")
	for _, want := range []string{"project=myapp", "service=postgres", "used_by=[myapp-db-1]", "size=", "GB"} {
		if !strings.Contains(desc, want) {
			t.Fatalf("Description() = %q, missing %q", desc, want)
		}
	}

	vcNoCompose := VolumeContext{
		UsedBy: []string{"standalone-1"},
	}
	desc = vcNoCompose.Description("/var/lib/docker/volumes/foo/_data")
	for _, want := range []string{"used_by=[standalone-1]", "mountpoint="} {
		if !strings.Contains(desc, want) {
			t.Fatalf("Description() without compose = %q, missing %q", desc, want)
		}
	}
}

func TestTruncatePath(t *testing.T) {
	long := "/var/lib/docker/volumes/some-very-long-volume-name/_data/subdir"
	got := truncatePath(long, 30)
	if len(got) > 30 {
		t.Fatalf("truncatePath result length %d exceeds max %d: %q", len(got), 30, got)
	}
	if !strings.HasPrefix(got, "...") {
		t.Fatalf("truncatePath = %q, want ... prefix", got)
	}
}
