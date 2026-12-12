// Package engineapi completes the article's Docker Engine API snippet:
// the TestMain below is the snippet in full, and the test drives the
// in-process daemon over the Docker Engine API the way the docker
// command or testcontainers-go would.
//
// No Docker daemon, root or docker CLI is involved: engine.Listen
// serves the API from this test process, and every "container" is a
// go-linux machine.
package engineapi

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/goccy/go-linux/engine"
)

func TestMain(m *testing.M) {
	daemon, err := engine.Listen(
		"127.0.0.1:0",
		engine.Options{},
	)
	if err != nil {
		log.Fatal(err)
	}

	os.Setenv("DOCKER_HOST", daemon.Host())
	os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")

	code := m.Run()

	daemon.Close()
	os.Exit(code)
}

// TestDockerEngineAPI pulls an image, runs a container and reads a file
// the container wrote, all through the Docker Engine API.
func TestDockerEngineAPI(t *testing.T) {
	base := "http://" + strings.TrimPrefix(os.Getenv("DOCKER_HOST"), "tcp://")

	// The daemon answers as a Docker daemon does.
	var version struct {
		APIVersion string `json:"ApiVersion"`
		OSType     string `json:"Os"`
	}
	getJSON(t, base+"/version", &version)
	if version.APIVersion == "" || version.OSType != "linux" {
		t.Fatalf("/version: %+v", version)
	}
	t.Logf("engine API %s, Os %s", version.APIVersion, version.OSType)

	// docker pull alpine:3.22
	post(t, base+"/images/create?fromImage=alpine&tag=3.22", nil, nil)

	// docker run alpine:3.22 sh -c 'echo ... > /tmp/hello'
	created := struct {
		Id       string
		Warnings []string
	}{}
	postJSON(t, base+"/containers/create", map[string]any{
		"Image": "alpine:3.22",
		"Cmd": []string{
			"sh", "-c",
			"echo hello from the docker engine api > /tmp/hello",
		},
	}, &created, http.StatusCreated)
	if created.Id == "" {
		t.Fatal("containers/create returned no Id")
	}
	t.Cleanup(func() {
		do(t, http.MethodDelete, base+"/containers/"+created.Id+"?force=1", nil, nil, http.StatusNoContent)
	})

	do(t, http.MethodPost, base+"/containers/"+created.Id+"/start", nil, nil, http.StatusNoContent)

	var waited struct {
		StatusCode int
	}
	postJSON(t, base+"/containers/"+created.Id+"/wait", nil, &waited, http.StatusOK)
	if waited.StatusCode != 0 {
		t.Fatalf("the container exited with %d", waited.StatusCode)
	}

	// docker cp container:/tmp/hello -
	content := readArchiveFile(t, base+"/containers/"+created.Id+"/archive?path=/tmp/hello")
	if got, want := string(content), "hello from the docker engine api\n"; got != want {
		t.Fatalf("the container's /tmp/hello = %q, want %q", got, want)
	}
}

// do makes one request and checks its status. A body, if given, is sent
// as JSON.
func do(t *testing.T, method, url string, body any, into any, wantStatus int) {
	t.Helper()
	var sent io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		sent = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, url, sent)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	answer, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != wantStatus {
		t.Fatalf("%s %s: status %d: %s", method, url, resp.StatusCode, answer)
	}
	if into != nil {
		if err := json.Unmarshal(answer, into); err != nil {
			t.Fatalf("%s %s: %v: %s", method, url, err, answer)
		}
	}
}

func getJSON(t *testing.T, url string, into any) {
	t.Helper()
	do(t, http.MethodGet, url, nil, into, http.StatusOK)
}

func post(t *testing.T, url string, body, into any) {
	t.Helper()
	do(t, http.MethodPost, url, body, into, http.StatusOK)
}

func postJSON(t *testing.T, url string, body, into any, wantStatus int) {
	t.Helper()
	do(t, http.MethodPost, url, body, into, wantStatus)
}

// readArchiveFile reads the single regular file of an archive the
// engine returns (docker cp).
func readArchiveFile(t *testing.T, url string) []byte {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		answer, _ := io.ReadAll(resp.Body)
		t.Fatalf("GET %s: status %d: %s", url, resp.StatusCode, answer)
	}
	tr := tar.NewReader(resp.Body)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		content, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		return content
	}
	t.Fatal("the archive held no file")
	return nil
}
