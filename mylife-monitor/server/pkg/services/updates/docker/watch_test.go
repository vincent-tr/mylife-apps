package docker

import (
	"strings"
	"testing"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/memfs"
)

const deploymentManifest = `
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: test
spec:
  selector:
    matchLabels:
      app: web
  template:
    metadata:
      labels:
        app: web
    spec:
      containers:
      - name: nginx
        image: nginx:1.31.10
`

func writeFile(t *testing.T, fs billy.Filesystem, filePath string, content string) {
	t.Helper()

	file, err := fs.Create(filePath)
	if err != nil {
		t.Fatalf("create %s: %v", filePath, err)
	}

	defer file.Close()

	if _, err := file.Write([]byte(content)); err != nil {
		t.Fatalf("write %s: %v", filePath, err)
	}
}

func TestWatchList(t *testing.T) {
	fs := memfs.New()

	writeFile(t, fs, "images-watch.txt", ""+
		"# kept so the release check goes on\n"+
		"\n"+
		"esphome/esphome:2026.11.1 # pinned in esphome-data/Makefile\n"+
		"   ghcr.io/foo/bar:1.2.3   \n")
	writeFile(t, fs, "kube/images-watch.txt", "nginx:1.31.10\n")
	writeFile(t, fs, "kube/app.yaml", deploymentManifest)

	versions, err := readFiles(fs.Root(), fs)
	if err != nil {
		t.Fatalf("readFiles: %v", err)
	}

	type entry struct {
		path    string
		version string
	}

	got := make([]entry, 0, len(versions))
	for _, version := range versions {
		got = append(got, entry{path: strings.Join(version.Path, "/"), version: version.CurrentVersion})
	}

	want := []entry{
		{"watch/esphome/esphome", "esphome/esphome:2026.11.1"},
		{"watch/ghcr.io/foo/bar", "ghcr.io/foo/bar:1.2.3"},
		{"watch/kube/nginx", "nginx:1.31.10"},
		{"k8s/kube/app/test/web/nginx", "nginx:1.31.10"},
	}

	if len(got) != len(want) {
		t.Fatalf("got %d versions, want %d: %v", len(got), len(want), got)
	}

	for index, w := range want {
		if got[index] != w {
			t.Errorf("entry %d: got %v, want %v", index, got[index], w)
		}
	}
}

func TestImageName(t *testing.T) {
	cases := map[string]string{
		"esphome/esphome:2026.11.1":     "esphome/esphome",
		"nginx:1.31.10":                 "nginx",
		"ghcr.io/foo/bar:1.2.3":         "ghcr.io/foo/bar",
		"registry.local:5000/app":       "registry.local:5000/app",
		"registry.local:5000/app:1.0.0": "registry.local:5000/app",
		"nginx":                         "nginx",
	}

	for image, want := range cases {
		if got := imageName(image); got != want {
			t.Errorf("imageName(%q) = %q, want %q", image, got, want)
		}
	}
}
