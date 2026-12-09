package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/foundation50/classroom50-cli-shared/ghutil"
	"github.com/foundation50/gh-student/internal/assignments"
	"github.com/foundation50/gh-student/internal/classroomcfg"
	"github.com/foundation50/gh-student/internal/githubapi"
	"github.com/foundation50/gh-student/internal/ui"
)

// writePermissionReadback answers GET .../collaborators/{u}/permission with the
// effective role GitHub would report for a grant of `set`: push collapses to
// the legacy "write" role, admin stays admin. Lets the accept tests satisfy
// inviteFounder's post-grant verification.
func writePermissionReadback(w http.ResponseWriter, set string) {
	legacy, role := set, set
	if set == "push" {
		legacy, role = "write", "push"
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"permission": legacy, "role_name": role})
}

func TestCreateTemplatedPrivateAssignmentRepoInOrg(t *testing.T) {
	tmpl := assignments.TemplateRef{Owner: "cs50", Repo: "hello-template", Branch: "main"}

	// The generate body carries include_all_branches as passed — false by
	// default, true when the assignment opts in (copies all template branches).
	t.Run("generate body carries include_all_branches", func(t *testing.T) {
		for _, want := range []bool{false, true} {
			var body map[string]any
			mux := http.NewServeMux()
			mux.HandleFunc("/repos/cs50/hello-template/generate", func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewDecoder(r.Body).Decode(&body)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"full_name":      "o/cs-principles-hello-alice",
					"html_url":       "https://github.com/o/cs-principles-hello-alice",
					"default_branch": "main",
				})
			})
			mux.HandleFunc("/repos/o/cs-principles-hello-alice", func(w http.ResponseWriter, _ *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]string{"default_branch": "main"})
			})
			mux.HandleFunc("/repos/o/cs-principles-hello-alice/branches", func(w http.ResponseWriter, _ *http.Request) {
				_ = json.NewEncoder(w).Encode([]map[string]string{{"name": "main"}})
			})
			server := httptest.NewServer(mux)
			t.Cleanup(server.Close)
			var out bytes.Buffer
			_, _, _, _, err := createTemplatedAssignmentRepoInOrg(newTestRESTClient(t, server), ui.NewForced(&out, false), false, "alice", "cs-principles", "hello", "o", tmpl, nil, want, false)
			if err != nil {
				t.Fatalf("include_all_branches=%v: unexpected error: %v", want, err)
			}
			if body["include_all_branches"] != want {
				t.Errorf("include_all_branches=%v: generate body = %v, want include_all_branches:%v", want, body, want)
			}
		}
	})

	t.Run("success: generate then patch, returns new repo", func(t *testing.T) {
		var generated, patched bool
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/cs50/hello-template/generate", func(w http.ResponseWriter, r *http.Request) {
			generated = true
			_ = json.NewEncoder(w).Encode(map[string]string{
				"full_name":      "o/cs-principles-hello-alice",
				"html_url":       "https://github.com/o/cs-principles-hello-alice",
				"default_branch": "main",
			})
		})
		mux.HandleFunc("/repos/o/cs-principles-hello-alice", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPatch {
				patched = true
			}
			_ = json.NewEncoder(w).Encode(map[string]string{
				"full_name":      "o/cs-principles-hello-alice",
				"html_url":       "https://github.com/o/cs-principles-hello-alice",
				"default_branch": "main",
			})
		})
		mux.HandleFunc("/repos/o/cs-principles-hello-alice/branches", func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode([]map[string]string{{"name": "main"}})
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		client := newTestRESTClient(t, server)

		var out bytes.Buffer
		allOff := &assignments.RepoFeatures{
			Issues: boolPtr(false), Wiki: boolPtr(false), Projects: boolPtr(false),
		}
		htmlURL, fullName, branch, already, err := createTemplatedAssignmentRepoInOrg(client, ui.NewForced(&out, false), false, "alice", "cs-principles", "hello", "o", tmpl, allOff, false, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if already {
			t.Error("alreadyExisted = true, want false on a fresh create")
		}
		if branch != "main" {
			t.Errorf("branch = %q, want main", branch)
		}
		if !generated || !patched {
			t.Errorf("generated=%v patched=%v, want both true", generated, patched)
		}
		if fullName != "o/cs-principles-hello-alice" || !strings.Contains(htmlURL, "cs-principles-hello-alice") {
			t.Errorf("got (%q, %q), want the generated repo coordinates", htmlURL, fullName)
		}
	})

	t.Run("master-default org: generated repo's branch (not the template's) is returned", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/cs50/hello-template/generate", func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]string{
				"full_name":      "o/cs-principles-hello-alice",
				"html_url":       "https://github.com/o/cs-principles-hello-alice",
				"default_branch": "master",
			})
		})
		mux.HandleFunc("/repos/o/cs-principles-hello-alice", func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]string{
				"full_name":      "o/cs-principles-hello-alice",
				"html_url":       "https://github.com/o/cs-principles-hello-alice",
				"default_branch": "master",
			})
		})
		mux.HandleFunc("/repos/o/cs-principles-hello-alice/branches", func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode([]map[string]string{{"name": "master"}})
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		var out bytes.Buffer
		_, _, branch, _, err := createTemplatedAssignmentRepoInOrg(newTestRESTClient(t, server), ui.NewForced(&out, false), false, "alice", "cs-principles", "hello", "o", tmpl, nil, false, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if branch != "master" {
			t.Errorf("branch = %q, want master (the generated repo's default branch)", branch)
		}
	})

	t.Run("stale default_branch: settles to the branch that materializes", func(t *testing.T) {
		var branchesGets int
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/cs50/hello-template/generate", func(w http.ResponseWriter, r *http.Request) {
			// Generate echoes the transient org default `main`, but the template
			// really produces `master`.
			_ = json.NewEncoder(w).Encode(map[string]string{
				"full_name":      "o/cs-principles-hello-alice",
				"html_url":       "https://github.com/o/cs-principles-hello-alice",
				"default_branch": "main",
			})
		})
		mux.HandleFunc("/repos/o/cs-principles-hello-alice/branches", func(w http.ResponseWriter, _ *http.Request) {
			branchesGets++
			_ = json.NewEncoder(w).Encode([]map[string]string{{"name": "master"}})
		})
		mux.HandleFunc("/repos/o/cs-principles-hello-alice", func(w http.ResponseWriter, r *http.Request) {
			body := map[string]string{
				"full_name": "o/cs-principles-hello-alice",
				"html_url":  "https://github.com/o/cs-principles-hello-alice",
			}
			if r.Method == http.MethodGet {
				// The settled repo reports the real branch.
				body["default_branch"] = "master"
			}
			_ = json.NewEncoder(w).Encode(body)
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		var out bytes.Buffer
		_, _, branch, _, err := createTemplatedAssignmentRepoInOrg(newTestRESTClient(t, server), ui.NewForced(&out, false), false, "alice", "cs-principles", "hello", "o", tmpl, nil, false, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if branchesGets == 0 {
			t.Error("expected the settle-resolver to poll the branches endpoint")
		}
		if branch != "master" {
			t.Errorf("branch = %q, want master (the branch that materialized, not the stale main echo)", branch)
		}
	})

	t.Run("422 already-exists short-circuits to alreadyExisted via follow-up GET", func(t *testing.T) {
		var patchAttempted bool
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/cs50/hello-template/generate", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"message":"Repository creation failed: name already exists on this account"}`))
		})
		mux.HandleFunc("/repos/o/cs-principles-hello-alice", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPatch {
				patchAttempted = true
			}
			_ = json.NewEncoder(w).Encode(map[string]string{
				"full_name": "o/cs-principles-hello-alice",
				"html_url":  "https://github.com/o/cs-principles-hello-alice",
			})
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		client := newTestRESTClient(t, server)

		var out bytes.Buffer
		_, fullName, _, already, err := createTemplatedAssignmentRepoInOrg(client, ui.NewForced(&out, false), false, "alice", "cs-principles", "hello", "o", tmpl, nil, false, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !already {
			t.Error("alreadyExisted = false, want true on a 422 already-exists")
		}
		if patchAttempted {
			t.Error("PATCH should be skipped on the already-exists path")
		}
		if fullName != "o/cs-principles-hello-alice" {
			t.Errorf("fullName = %q, want the existing repo from the follow-up GET", fullName)
		}
	})

	// #691: a composed repo name over GitHub's 100-char limit must surface a
	// legible "too long" error, NOT be mistaken for already-exists (whose
	// follow-up GET would 404 on the never-created repo).
	t.Run("422 name-too-long returns an actionable error, no follow-up GET", func(t *testing.T) {
		var getAttempted bool
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/cs50/hello-template/generate", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"message":"Repository creation failed:","errors":[{"resource":"Repository","field":"name","code":"custom","message":"name is too long (maximum is 100 characters)"}]}`))
		})
		mux.HandleFunc("/repos/o/cs-principles-hello-alice", func(w http.ResponseWriter, r *http.Request) {
			getAttempted = true
			http.NotFound(w, r)
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		client := newTestRESTClient(t, server)

		var out bytes.Buffer
		_, _, _, already, err := createTemplatedAssignmentRepoInOrg(client, ui.NewForced(&out, false), false, "alice", "cs-principles", "hello", "o", tmpl, nil, false, false)
		if err == nil || !strings.Contains(err.Error(), "too long") {
			t.Fatalf("err = %v, want a 'too long' error", err)
		}
		if already {
			t.Error("alreadyExisted = true, want false on a name-too-long 422")
		}
		if getAttempted {
			t.Error("no follow-up GET should run on the name-too-long path")
		}
	})

	t.Run("404 on generate → cross-org visibility message", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/cs50/hello-template/generate", func(w http.ResponseWriter, r *http.Request) {
			http.NotFound(w, r)
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		client := newTestRESTClient(t, server)

		var out bytes.Buffer
		_, _, _, _, err := createTemplatedAssignmentRepoInOrg(client, ui.NewForced(&out, false), false, "alice", "cs-principles", "hello", "o", tmpl, nil, false, false)
		if err == nil || !strings.Contains(err.Error(), "not accessible to you") {
			t.Fatalf("err = %v, want the cross-org 'not accessible' message", err)
		}
	})

	// Issue #468: an in-org fork template whose cross-org upstream org has revoked
	// the app. The generate 403's body names the upstream org, and the follow-up
	// fork read is ALSO blocked — so the parent org is recovered from the message.
	t.Run("403 on generate → names the fork's upstream org from the 403 body", func(t *testing.T) {
		inOrgTmpl := assignments.TemplateRef{Owner: "o", Repo: "hello-fork", Branch: "main"}
		restriction := "Although you appear to have the correct authorization credentials, the `upstream-org` organization has enabled OAuth App access restrictions, meaning that data access to third-parties is limited."
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/o/hello-fork/generate", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]string{"message": restriction})
		})
		// The follow-up fork read is blocked by the same restriction.
		mux.HandleFunc("/repos/o/hello-fork", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]string{"message": restriction})
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		client := newTestRESTClient(t, server)

		var out bytes.Buffer
		_, _, _, _, err := createTemplatedAssignmentRepoInOrg(client, ui.NewForced(&out, false), false, "alice", "cs-principles", "hello", "o", inOrgTmpl, nil, false, false)
		if err == nil || !strings.Contains(err.Error(), "`upstream-org`") || !strings.Contains(err.Error(), "fork") {
			t.Fatalf("err = %v, want a fork-upstream message naming `upstream-org`", err)
		}
	})

	// When the 403 body doesn't name an org, the fork probe recovers the parent.
	t.Run("403 on generate → names the parent via the fork probe fallback", func(t *testing.T) {
		inOrgTmpl := assignments.TemplateRef{Owner: "o", Repo: "hello-fork", Branch: "main"}
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/o/hello-fork/generate", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"Must have admin rights to Repository."}`))
		})
		mux.HandleFunc("/repos/o/hello-fork", func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"fork":   true,
				"parent": map[string]any{"full_name": "upstream-org/hello-fork"},
			})
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		client := newTestRESTClient(t, server)

		var out bytes.Buffer
		_, _, _, _, err := createTemplatedAssignmentRepoInOrg(client, ui.NewForced(&out, false), false, "alice", "cs-principles", "hello", "o", inOrgTmpl, nil, false, false)
		if err == nil || !strings.Contains(err.Error(), "`upstream-org`") {
			t.Fatalf("err = %v, want a fork-upstream message naming `upstream-org`", err)
		}
	})
}

func TestCreateEmptyPrivateAssignmentRepoInOrg(t *testing.T) {
	t.Run("success: POST orgs/{org}/repos with auto_init, returns default_branch", func(t *testing.T) {
		var created, patched bool
		var createBody map[string]any
		mux := http.NewServeMux()
		mux.HandleFunc("/orgs/o/repos", func(w http.ResponseWriter, r *http.Request) {
			created = true
			_ = json.NewDecoder(r.Body).Decode(&createBody)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"full_name":      "o/cs-principles-solo-alice",
				"html_url":       "https://github.com/o/cs-principles-solo-alice",
				"default_branch": "main",
			})
		})
		mux.HandleFunc("/repos/o/cs-principles-solo-alice", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPatch {
				patched = true
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"full_name":      "o/cs-principles-solo-alice",
				"html_url":       "https://github.com/o/cs-principles-solo-alice",
				"default_branch": "main",
			})
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		client := newTestRESTClient(t, server)

		var out bytes.Buffer
		// A forced feature so the PATCH still fires (a nil/all-default template-
		// less assignment now sends none — GitHub's create defaults stand).
		htmlURL, fullName, branch, already, err := createEmptyAssignmentRepoInOrg(client, ui.NewForced(&out, false), false, "alice", "cs-principles", "solo", "o", true, &assignments.RepoFeatures{Issues: boolPtr(true)}, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if already {
			t.Error("alreadyExisted = true, want false on a fresh create")
		}
		if !created || !patched {
			t.Errorf("created=%v patched=%v, want both true", created, patched)
		}
		if createBody["auto_init"] != true || createBody["private"] != true {
			t.Errorf("create body = %v, want auto_init:true private:true", createBody)
		}
		if branch != "main" {
			t.Errorf("default branch = %q, want main", branch)
		}
		if fullName != "o/cs-principles-solo-alice" || !strings.Contains(htmlURL, "cs-principles-solo-alice") {
			t.Errorf("got (%q, %q), want the created repo coordinates", htmlURL, fullName)
		}
	})

	t.Run("template-less nil features sends no repo-feature PATCH (GitHub defaults stand)", func(t *testing.T) {
		var created, patched bool
		mux := http.NewServeMux()
		mux.HandleFunc("/orgs/o/repos", func(w http.ResponseWriter, _ *http.Request) {
			created = true
			_ = json.NewEncoder(w).Encode(map[string]any{
				"full_name":      "o/cs-principles-solo-alice",
				"html_url":       "https://github.com/o/cs-principles-solo-alice",
				"default_branch": "main",
			})
		})
		mux.HandleFunc("/repos/o/cs-principles-solo-alice", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPatch {
				patched = true
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"full_name":      "o/cs-principles-solo-alice",
				"html_url":       "https://github.com/o/cs-principles-solo-alice",
				"default_branch": "main",
			})
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		var out bytes.Buffer
		_, _, branch, _, err := createEmptyAssignmentRepoInOrg(newTestRESTClient(t, server), ui.NewForced(&out, false), false, "alice", "cs-principles", "solo", "o", true, nil, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// The behavior this fix introduces: a template-less all-default assignment
		// leaves GitHub's create defaults in place, so accept sends no PATCH.
		if !created {
			t.Error("created = false, want the repo to be created")
		}
		if patched {
			t.Error("patched = true, want NO repo-feature PATCH for a template-less nil-features assignment")
		}
		if branch != "main" {
			t.Errorf("default branch = %q, want main", branch)
		}
	})

	t.Run("empty default_branch in response falls back to main", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/orgs/o/repos", func(w http.ResponseWriter, r *http.Request) {
			// Response omits default_branch entirely.
			_ = json.NewEncoder(w).Encode(map[string]any{
				"full_name": "o/cs-principles-solo-alice",
				"html_url":  "https://github.com/o/cs-principles-solo-alice",
			})
		})
		mux.HandleFunc("/repos/o/cs-principles-solo-alice", func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"full_name": "o/cs-principles-solo-alice",
				"html_url":  "https://github.com/o/cs-principles-solo-alice",
			})
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		client := newTestRESTClient(t, server)

		var out bytes.Buffer
		_, _, branch, _, err := createEmptyAssignmentRepoInOrg(client, ui.NewForced(&out, false), false, "alice", "cs-principles", "solo", "o", true, nil, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if branch != "main" {
			t.Errorf("default branch = %q, want fallback to main when the response omits it", branch)
		}
	})

	t.Run("422 already-exists short-circuits via follow-up GET, skips PATCH", func(t *testing.T) {
		var patchAttempted bool
		mux := http.NewServeMux()
		mux.HandleFunc("/orgs/o/repos", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"message":"Repository creation failed: name already exists on this account"}`))
		})
		mux.HandleFunc("/repos/o/cs-principles-solo-alice", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPatch {
				patchAttempted = true
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"full_name":      "o/cs-principles-solo-alice",
				"html_url":       "https://github.com/o/cs-principles-solo-alice",
				"default_branch": "main",
			})
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		client := newTestRESTClient(t, server)

		var out bytes.Buffer
		_, fullName, branch, already, err := createEmptyAssignmentRepoInOrg(client, ui.NewForced(&out, false), false, "alice", "cs-principles", "solo", "o", true, nil, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !already {
			t.Error("alreadyExisted = false, want true on a 422 already-exists")
		}
		if patchAttempted {
			t.Error("PATCH should be skipped on the already-exists path")
		}
		if branch != "main" {
			t.Errorf("default branch = %q, want main from the follow-up GET", branch)
		}
		if fullName != "o/cs-principles-solo-alice" {
			t.Errorf("fullName = %q, want the existing repo from the follow-up GET", fullName)
		}
	})

	// #691: an over-100-char composed repo name must surface a legible "too
	// long" error, not be mistaken for already-exists.
	t.Run("422 name-too-long returns an actionable error, no follow-up GET", func(t *testing.T) {
		var getAttempted bool
		mux := http.NewServeMux()
		mux.HandleFunc("/orgs/o/repos", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"message":"Repository creation failed:","errors":[{"resource":"Repository","field":"name","code":"custom","message":"name is too long (maximum is 100 characters)"}]}`))
		})
		mux.HandleFunc("/repos/o/cs-principles-solo-alice", func(w http.ResponseWriter, r *http.Request) {
			getAttempted = true
			http.NotFound(w, r)
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		client := newTestRESTClient(t, server)

		var out bytes.Buffer
		_, _, _, already, err := createEmptyAssignmentRepoInOrg(client, ui.NewForced(&out, false), false, "alice", "cs-principles", "solo", "o", true, nil, false)
		if err == nil || !strings.Contains(err.Error(), "too long") {
			t.Fatalf("err = %v, want a 'too long' error", err)
		}
		if already {
			t.Error("alreadyExisted = true, want false on a name-too-long 422")
		}
		if getAttempted {
			t.Error("no follow-up GET should run on the name-too-long path")
		}
	})
}

// repoFileExists underpins the self-healing branch (probe .classroom50.yaml on
// an already-existing repo) and the post-provision verification. 200 → true,
// 404 → false, other statuses → error.
func TestRepoFileExists(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		want    bool
		wantErr bool
	}{
		{"present (200)", http.StatusOK, true, false},
		{"missing (404)", http.StatusNotFound, false, false},
		{"transient (500) propagates", http.StatusInternalServerError, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/repos/o/r/contents/.classroom50.yaml", func(w http.ResponseWriter, _ *http.Request) {
				if tc.status == http.StatusOK {
					_ = json.NewEncoder(w).Encode(map[string]any{"type": "file", "name": ".classroom50.yaml"})
					return
				}
				w.WriteHeader(tc.status)
			})
			server := httptest.NewServer(mux)
			t.Cleanup(server.Close)
			client := newTestRESTClient(t, server)

			got, err := repoFileExists(client, "o", "r", ".classroom50.yaml")
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error for status %d, got nil", tc.status)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("repoFileExists = %v, want %v", got, tc.want)
			}
		})
	}
}

// verifyProvisioned passes when the accept marker (.classroom50.yaml) is
// readable. DropFiles lands it and the autograde workflow in one atomic Tree
// commit, so the marker's presence implies the workflow's. The read-back polls
// through the contents API's post-commit consistency lag: a marker missing on
// the first read but present on a retry succeeds; a persistently missing one
// fails with an actionable re-run hint.
func TestVerifyProvisioned(t *testing.T) {
	const repo = "cs-principles-hello-alice"

	// Shrink the backoff so the retry-path tests stay fast.
	origBackoff := verifyProvisionBackoff
	verifyProvisionBackoff = time.Millisecond
	t.Cleanup(func() { verifyProvisionBackoff = origBackoff })

	t.Run("marker present -> ok", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/o/"+repo+"/contents/.classroom50.yaml", func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{"type": "file"})
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		if err := verifyProvisioned(newTestRESTClient(t, server), "o", repo); err != nil {
			t.Fatalf("verifyProvisioned: unexpected error: %v", err)
		}
	})

	t.Run("marker 404 on first read then present -> ok (rides out contents lag)", func(t *testing.T) {
		var calls int
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/o/"+repo+"/contents/.classroom50.yaml", func(w http.ResponseWriter, _ *http.Request) {
			calls++
			if calls < 2 {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"type": "file"})
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		if err := verifyProvisioned(newTestRESTClient(t, server), "o", repo); err != nil {
			t.Fatalf("verifyProvisioned should retry past a transient 404, got: %v", err)
		}
		if calls < 2 {
			t.Errorf("expected a retry after the first 404, got %d call(s)", calls)
		}
	})

	t.Run("marker persistently missing -> error with re-run hint", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/o/"+repo+"/contents/.classroom50.yaml", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		err := verifyProvisioned(newTestRESTClient(t, server), "o", repo)
		if err == nil {
			t.Fatal("expected an error when the accept marker is persistently missing, got nil")
		}
		if !strings.Contains(err.Error(), "run `gh student accept") || !strings.Contains(err.Error(), "again") {
			t.Errorf("error should carry a re-run hint, got: %v", err)
		}
	})
}

// TestAcceptIntoRepo_SelfHealFork is the end-to-end test of accept's headline
// self-healing behavior. It drives acceptIntoRepo (the post-create tail of
// acceptAssignment, split out so it runs without the up-front Pages fetch)
// against an httptest GitHub server, asserting both branches: an
// already-provisioned repo is left untouched, and a half-provisioned one is
// repaired by re-running the idempotent provisioning.
func TestAcceptIntoRepo_SelfHealFork(t *testing.T) {
	const (
		org      = "o"
		repoName = "cs-principles-hello-alice"
	)
	markerPath := "/repos/" + org + "/" + repoName + "/contents/.classroom50.yaml"

	// Keep the verify-poll fast if the heal path reaches it.
	origBackoff := verifyProvisionBackoff
	verifyProvisionBackoff = time.Millisecond
	t.Cleanup(func() { verifyProvisionBackoff = origBackoff })

	baseParams := func() acceptRepoParams {
		var errBuf bytes.Buffer
		ownerID := int64(4242)
		return acceptRepoParams{
			org:            org,
			classroom:      "cs-principles",
			assignment:     "hello",
			username:       "alice",
			ownerID:        &ownerID,
			acceptedAt:     "2026-06-01T14:33:11Z",
			repoName:       repoName,
			branch:         "main",
			shim:           "shim-content",
			autograderName: "default",
			fullName:       org + "/" + repoName,
			htmlURL:        "https://github.com/" + org + "/" + repoName,
			alreadyExisted: true,
			// A buffer-backed spinner is non-active (non-TTY), matching a
			// piped/CI run; Start/Stop just emit plain lines.
			createSp:  ui.NewForced(&errBuf, false).Spinner("Creating"),
			createMsg: "Creating",
		}
	}

	t.Run("already accepted (marker present) -> reconciles founder role, no file re-provision", func(t *testing.T) {
		var collaboratorPerm string
		var collaboratorPut, treeWrite bool
		mux := http.NewServeMux()
		mux.HandleFunc(markerPath, func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{"type": "file"})
		})
		// The founder role is reconciled (idempotent PUT downgrades a repo
		// granted admin under an older release); capture the permission.
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice/permission", func(w http.ResponseWriter, _ *http.Request) {
			writePermissionReadback(w, collaboratorPerm)
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice", func(w http.ResponseWriter, r *http.Request) {
			collaboratorPut = true
			var body map[string]any
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &body)
			collaboratorPerm, _ = body["permission"].(string)
			w.WriteHeader(http.StatusNoContent)
		})
		// Any file re-provision (tree commit) here is a bug — the repo is done.
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/trees", func(w http.ResponseWriter, _ *http.Request) {
			treeWrite = true
			_ = json.NewEncoder(w).Encode(map[string]string{"sha": "t"})
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		var out bytes.Buffer
		err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, baseParams())
		if err != nil {
			t.Fatalf("acceptIntoRepo: unexpected error: %v", err)
		}
		if !collaboratorPut {
			t.Errorf("an already-provisioned repo must still reconcile the founder role (no collaborator PUT issued)")
		}
		// baseParams leaves mode empty (individual): reconcile downgrades to push.
		if collaboratorPerm != "push" {
			t.Errorf("reconciled individual founder permission = %q, want \"push\" (heals a stale admin grant down)", collaboratorPerm)
		}
		if treeWrite {
			t.Errorf("an already-provisioned repo must not re-provision files (unexpected tree write)")
		}
		if !strings.Contains(out.String(), "already accepted") {
			t.Errorf("expected an already-accepted report on stdout:\n%s", out.String())
		}
	})

	t.Run("already accepted group repo -> reconciles founder to admin", func(t *testing.T) {
		var collaboratorPerm string
		mux := http.NewServeMux()
		mux.HandleFunc(markerPath, func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{"type": "file"})
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice/permission", func(w http.ResponseWriter, _ *http.Request) {
			writePermissionReadback(w, collaboratorPerm)
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice", func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &body)
			collaboratorPerm, _ = body["permission"].(string)
			w.WriteHeader(http.StatusNoContent)
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		p := baseParams()
		p.mode = "group"
		var out bytes.Buffer
		if err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, p); err != nil {
			t.Fatalf("acceptIntoRepo (group already-accepted): unexpected error: %v", err)
		}
		// A group founder must stay admin on reconcile, else `gh student invite` breaks.
		if collaboratorPerm != "admin" {
			t.Errorf("reconciled group founder permission = %q, want \"admin\"", collaboratorPerm)
		}
	})

	t.Run("already accepted repo still reports success when the best-effort reconcile fails", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc(markerPath, func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{"type": "file"})
		})
		// Reconcile fails (e.g., transient 5xx / SSO 403 / departed founder): a
		// healthy already-accepted repo must NOT fail the re-run over it.
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		var out bytes.Buffer
		if err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, baseParams()); err != nil {
			t.Fatalf("a healthy already-accepted repo must not fail when the reconcile errs: %v", err)
		}
		if !strings.Contains(out.String(), "already accepted") {
			t.Errorf("expected an already-accepted report despite the reconcile failure:\n%s", out.String())
		}
	})

	t.Run("half-provisioned (marker missing) -> re-provisions and repairs", func(t *testing.T) {
		var (
			markerReads     int
			collaboratorPut bool
			treeWrite       bool
			refPatched      bool
			blobBodies      []string
		)
		mux := http.NewServeMux()
		// Marker: absent until the heal commit lands, present afterward.
		mux.HandleFunc(markerPath, func(w http.ResponseWriter, _ *http.Request) {
			markerReads++
			if refPatched {
				_ = json.NewEncoder(w).Encode(map[string]any{"type": "file"})
				return
			}
			w.WriteHeader(http.StatusNotFound)
		})
		// Provisioning: role grant (baseParams mode is empty -> push).
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice/permission", func(w http.ResponseWriter, _ *http.Request) {
			writePermissionReadback(w, "push")
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice", func(w http.ResponseWriter, _ *http.Request) {
			collaboratorPut = true
			w.WriteHeader(http.StatusNoContent)
		})
		// Provisioning: DropFiles -> WaitForStableBranch (stable SHA),
		// then the Tree-commit dance.
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/branches/main", func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{"commit": map[string]any{"sha": "stable"}})
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/ref/heads/main", func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{"object": map[string]string{"sha": "parent"}})
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/refs/heads/main", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPatch {
				refPatched = true
				w.WriteHeader(http.StatusOK)
			}
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/commits/parent", func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{"tree": map[string]string{"sha": "parent-tree"}})
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/blobs", func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			blobBodies = append(blobBodies, string(body))
			_ = json.NewEncoder(w).Encode(map[string]string{"sha": "blob"})
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/trees", func(w http.ResponseWriter, _ *http.Request) {
			treeWrite = true
			_ = json.NewEncoder(w).Encode(map[string]string{"sha": "tree"})
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/commits", func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]string{"sha": "commit"})
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		var out bytes.Buffer
		err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, baseParams())
		if err != nil {
			t.Fatalf("acceptIntoRepo (heal): unexpected error: %v", err)
		}
		if !collaboratorPut || !treeWrite || !refPatched {
			t.Errorf("heal path must re-provision (collaboratorPut=%v treeWrite=%v refPatched=%v)", collaboratorPut, treeWrite, refPatched)
		}
		// The marker is probed for the fork decision (1) and again by the
		// post-provision verifyProvisioned (>=1), so it must be read >1 time.
		if markerReads < 2 {
			t.Errorf("expected the marker to be re-read after provisioning, got %d read(s)", markerReads)
		}
		if !strings.Contains(out.String(), "already accepted") {
			t.Errorf("a healed already-existing repo still reports already-accepted:\n%s", out.String())
		}
		// The healed commit must carry the repo-config v1 identity shape;
		// one of the uploaded blobs is the rendered .classroom50.yaml.
		var sawV1Marker bool
		for _, raw := range blobBodies {
			var blob struct {
				Content string `json:"content"`
			}
			if json.Unmarshal([]byte(raw), &blob) != nil {
				continue
			}
			decoded, err := ghutil.DecodeContentsBase64(blob.Content)
			if err != nil {
				continue
			}
			body := string(decoded)
			if strings.Contains(body, classroomcfg.SchemaRepoConfigV1) &&
				strings.Contains(body, `username: "alice"`) &&
				strings.Contains(body, "\n  id: 4242\n") {
				sawV1Marker = true
			}
		}
		if !sawV1Marker {
			t.Errorf("healed .classroom50.yaml must carry the v1 schema sentinel + owner identity; blobs:\n%v", blobBodies)
		}
	})

	t.Run("template-less no_autograder -> commits nothing, no marker probe", func(t *testing.T) {
		var (
			collaboratorPut bool
			forbiddenCall   bool
		)
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice/permission", func(w http.ResponseWriter, _ *http.Request) {
			writePermissionReadback(w, "push")
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice", func(w http.ResponseWriter, _ *http.Request) {
			collaboratorPut = true
			w.WriteHeader(http.StatusNoContent)
		})
		// A no_autograder accept leaves the repo exactly as GitHub created it
		// (discussion #1045): every contents/git-data endpoint trips the flag.
		for _, path := range []string{
			markerPath,
			"/repos/" + org + "/" + repoName + "/git/trees",
			"/repos/" + org + "/" + repoName + "/git/blobs",
			"/repos/" + org + "/" + repoName + "/git/commits",
			"/repos/" + org + "/" + repoName + "/git/ref/heads/main",
			"/repos/" + org + "/" + repoName + "/git/refs/heads/main",
			"/repos/" + org + "/" + repoName + "/branches/main",
		} {
			mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
				forbiddenCall = true
				w.WriteHeader(http.StatusNotFound)
			})
		}
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		for _, alreadyExisted := range []bool{false, true} {
			collaboratorPut, forbiddenCall = false, false
			p := baseParams()
			p.shim = ""
			p.noAutograder = true
			p.alreadyExisted = alreadyExisted
			p.feedbackPRBody = feedbackBodySpec{autograded: false}
			var out bytes.Buffer
			if err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, p); err != nil {
				t.Fatalf("acceptIntoRepo (no_autograder, alreadyExisted=%v): unexpected error: %v", alreadyExisted, err)
			}
			if forbiddenCall {
				t.Errorf("alreadyExisted=%v: no_autograder accept must not probe, commit, or verify the marker", alreadyExisted)
			}
			if !collaboratorPut {
				t.Errorf("alreadyExisted=%v: the founder grant is the only provisioning left and must run", alreadyExisted)
			}
			want := "Assignment accepted"
			if alreadyExisted {
				want = "Assignment already accepted"
			}
			if !strings.Contains(out.String(), want) {
				t.Errorf("alreadyExisted=%v: expected %q on stdout:\n%s", alreadyExisted, want, out.String())
			}
			// Not the bare repo's "no starter files" guidance: this repo has them.
			if strings.Contains(out.String(), "empty repository") {
				t.Errorf("alreadyExisted=%v: no_autograder report must not describe an empty repository:\n%s", alreadyExisted, out.String())
			}
		}
	})

	t.Run("no_autograder with feedback_pr + pages -> waits once, enables Pages, freezes feedback at the root", func(t *testing.T) {
		var (
			branchReads, pagesPosts, collaboratorPuts int
			refBody                                   map[string]string
			order                                     []string
		)
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/branches/main", func(w http.ResponseWriter, _ *http.Request) {
			branchReads++
			order = append(order, "branch")
			_ = json.NewEncoder(w).Encode(map[string]any{"commit": map[string]any{"sha": "seed"}})
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/pages", func(w http.ResponseWriter, _ *http.Request) {
			pagesPosts++
			order = append(order, "pages")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"build_type": "legacy"})
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/commits", func(w http.ResponseWriter, r *http.Request) {
			// No marker commits (accept wrote none); the branch log's oldest
			// entry is the template seed.
			if r.URL.Query().Get("path") != "" {
				_ = json.NewEncoder(w).Encode([]map[string]any{})
				return
			}
			_ = json.NewEncoder(w).Encode([]map[string]any{{"sha": "seed"}})
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/pulls", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				_ = json.NewEncoder(w).Encode([]map[string]any{})
				return
			}
			order = append(order, "pull")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"number": 1})
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/refs", func(w http.ResponseWriter, r *http.Request) {
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &refBody)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"ref": "refs/heads/feedback"})
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/labels", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{}`)
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/issues/1/labels", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, `[]`)
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice/permission", func(w http.ResponseWriter, _ *http.Request) {
			writePermissionReadback(w, "push")
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice", func(w http.ResponseWriter, _ *http.Request) {
			collaboratorPuts++
			order = append(order, "grant")
			w.WriteHeader(http.StatusNoContent)
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		p := baseParams()
		p.shim = ""
		p.noAutograder = true
		p.alreadyExisted = false
		p.feedbackPR = true
		p.feedbackPRBody = feedbackBodySpec{autograded: false}
		p.pages = &assignments.Pages{Source: "branch", Branch: "main", Path: "/"}
		var out bytes.Buffer
		if err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, p); err != nil {
			t.Fatalf("acceptIntoRepo: unexpected error: %v", err)
		}
		// One stable-branch wait serves both Pages and the PR (two identical
		// reads is WaitForStableBranch's minimum), never one per step.
		if branchReads != 2 {
			t.Errorf("branch read %d times, want exactly 2 (one WaitForStableBranch)", branchReads)
		}
		if pagesPosts != 1 {
			t.Errorf("Pages enabled %d times, want 1", pagesPosts)
		}
		if refBody["sha"] != "seed" {
			t.Errorf("feedback base frozen at %q, want the root commit seed", refBody["sha"])
		}
		if collaboratorPuts != 1 {
			t.Errorf("founder granted %d times, want 1", collaboratorPuts)
		}
		// Grant is last: the PR and Pages land before the founder's role can
		// be narrowed.
		if got := strings.Join(order, ","); !strings.HasSuffix(got, "grant") || !strings.Contains(got, "pages") || !strings.Contains(got, "pull") {
			t.Errorf("step order = %s, want pages and pull before the final grant", got)
		}
		if !strings.Contains(out.String(), "Feedback pull request ready") {
			t.Errorf("expected the feedback step on stdout:\n%s", out.String())
		}
	})

	// Repos accepted before the accept-time PR existed get theirs by
	// re-accepting: the already-accepted no_autograder path opens it at the
	// root, or at a marker an older accept happened to write.
	t.Run("no_autograder already accepted + feedback_pr -> opens the PR at the resolved base", func(t *testing.T) {
		cases := []struct {
			name          string
			markerCommits []map[string]any
			wantBase      string
		}{
			{"no marker -> root commit", []map[string]any{}, "seed"},
			{"older marker wins", []map[string]any{{"sha": "accept", "commit": map[string]any{"message": "[Classroom 50] Accept"}}}, "accept"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var (
					pullPosts, branchReads int
					refBody                map[string]string
				)
				mux := http.NewServeMux()
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/branches/main", func(w http.ResponseWriter, _ *http.Request) {
					branchReads++
					_ = json.NewEncoder(w).Encode(map[string]any{"commit": map[string]any{"sha": "head"}})
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/commits", func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Query().Get("path") != "" {
						_ = json.NewEncoder(w).Encode(tc.markerCommits)
						return
					}
					_ = json.NewEncoder(w).Encode([]map[string]any{{"sha": "head"}, {"sha": "accept"}, {"sha": "seed"}})
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/pulls", func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodGet {
						_ = json.NewEncoder(w).Encode([]map[string]any{})
						return
					}
					pullPosts++
					w.WriteHeader(http.StatusCreated)
					_ = json.NewEncoder(w).Encode(map[string]any{"number": 1})
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/refs", func(w http.ResponseWriter, r *http.Request) {
					raw, _ := io.ReadAll(r.Body)
					_ = json.Unmarshal(raw, &refBody)
					w.WriteHeader(http.StatusCreated)
					_ = json.NewEncoder(w).Encode(map[string]any{"ref": "refs/heads/feedback"})
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/labels", func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(http.StatusCreated)
					_, _ = io.WriteString(w, `{}`)
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/issues/1/labels", func(w http.ResponseWriter, _ *http.Request) {
					_, _ = io.WriteString(w, `[]`)
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice/permission", func(w http.ResponseWriter, _ *http.Request) {
					writePermissionReadback(w, "push")
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice", func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(http.StatusNoContent)
				})
				server := httptest.NewServer(mux)
				t.Cleanup(server.Close)

				p := baseParams()
				p.shim = ""
				p.noAutograder = true
				p.alreadyExisted = true
				p.feedbackPR = true
				p.feedbackPRBody = feedbackBodySpec{autograded: false}
				var out bytes.Buffer
				if err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, p); err != nil {
					t.Fatalf("acceptIntoRepo: unexpected error: %v", err)
				}
				if pullPosts != 1 {
					t.Errorf("PR opened %d times, want 1", pullPosts)
				}
				if refBody["sha"] != tc.wantBase {
					t.Errorf("feedback base frozen at %q, want %q", refBody["sha"], tc.wantBase)
				}
				// The repo is settled; only a fresh create waits for the branch.
				if branchReads != 0 {
					t.Errorf("branch read %d times on an already-accepted repo, want 0", branchReads)
				}
				if !strings.Contains(out.String(), "Assignment already accepted") {
					t.Errorf("expected the already-accepted report on stdout:\n%s", out.String())
				}
			})
		}
	})

	t.Run("no_autograder branch never settles -> warns, skips Pages and PR, still grants", func(t *testing.T) {
		// Short-circuit the ~50s poll budget: the outcome under test is what
		// accept does AFTER the wait gives up.
		orig := waitForStableBranch
		waitForStableBranch = func(githubapi.Client, string, string, string) error {
			return errors.New("branch o/r:main did not stabilize")
		}
		t.Cleanup(func() { waitForStableBranch = orig })

		var collaboratorPuts, pagesPosts, pullPosts int
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/branches/main", func(w http.ResponseWriter, _ *http.Request) {
			t.Error("the stubbed wait must be the only branch reader")
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/pages", func(w http.ResponseWriter, _ *http.Request) {
			pagesPosts++
			w.WriteHeader(http.StatusCreated)
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/pulls", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				pullPosts++
			}
			_ = json.NewEncoder(w).Encode([]map[string]any{})
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice/permission", func(w http.ResponseWriter, _ *http.Request) {
			writePermissionReadback(w, "push")
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice", func(w http.ResponseWriter, _ *http.Request) {
			collaboratorPuts++
			w.WriteHeader(http.StatusNoContent)
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		p := baseParams()
		p.shim = ""
		p.noAutograder = true
		p.alreadyExisted = false
		p.feedbackPR = true
		p.feedbackPRBody = feedbackBodySpec{autograded: false}
		p.pages = &assignments.Pages{Source: "branch", Branch: "main", Path: "/"}
		var out bytes.Buffer
		if err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, p); err != nil {
			t.Fatalf("a failed branch wait must not fail the accept: %v", err)
		}
		if pagesPosts != 0 || pullPosts != 0 {
			t.Errorf("Pages posts %d / PR posts %d, want 0/0 when the branch never settled", pagesPosts, pullPosts)
		}
		if collaboratorPuts != 1 {
			t.Errorf("founder granted %d times, want 1: the grant must survive a failed wait", collaboratorPuts)
		}
		if !strings.Contains(out.String(), "run accept again to retry it") || !strings.Contains(out.String(), "submissions page") {
			t.Errorf("warning must name the re-accept for the PR and the teacher for Pages:\n%s", out.String())
		}
		if !strings.Contains(out.String(), "Assignment accepted") {
			t.Errorf("expected an accepted report on stdout:\n%s", out.String())
		}
	})

	t.Run("branch-unsettled warning names only the configured steps", func(t *testing.T) {
		pages := &assignments.Pages{Source: "branch", Branch: "main", Path: "/"}
		cases := []struct {
			name              string
			feedbackPR        bool
			pages             *assignments.Pages
			wantPR, wantPages bool
		}{
			{"both", true, pages, true, true},
			{"feedback only", true, nil, true, false},
			{"pages only", false, pages, false, true},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				p := baseParams()
				p.feedbackPR = tc.feedbackPR
				p.pages = tc.pages
				got := branchUnsettledRemedies(p)
				if hasPR := strings.Contains(got, "feedback pull request"); hasPR != tc.wantPR {
					t.Errorf("mentions the feedback PR = %v, want %v:\n%s", hasPR, tc.wantPR, got)
				}
				if hasPages := strings.Contains(got, "GitHub Pages"); hasPages != tc.wantPages {
					t.Errorf("mentions Pages = %v, want %v:\n%s", hasPages, tc.wantPages, got)
				}
			})
		}
	})

	t.Run("freshly created (not alreadyExisted) -> provisions with the mode's role", func(t *testing.T) {
		cases := []struct {
			name     string
			mode     string
			wantPerm string
		}{
			{"individual grants push", "", "push"},
			{"group grants admin", "group", "admin"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var (
					collaboratorPut  bool
					collaboratorPerm string
					treeWrite        bool
					refPatched       bool
				)
				mux := http.NewServeMux()
				// Fresh create skips the fork's marker probe; the marker is only
				// read by the post-provision verifyProvisioned, and must be
				// present (the commit just landed it).
				mux.HandleFunc(markerPath, func(w http.ResponseWriter, _ *http.Request) {
					_ = json.NewEncoder(w).Encode(map[string]any{"type": "file"})
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice/permission", func(w http.ResponseWriter, _ *http.Request) {
					writePermissionReadback(w, collaboratorPerm)
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice", func(w http.ResponseWriter, r *http.Request) {
					collaboratorPut = true
					var body map[string]any
					raw, _ := io.ReadAll(r.Body)
					_ = json.Unmarshal(raw, &body)
					collaboratorPerm, _ = body["permission"].(string)
					w.WriteHeader(http.StatusNoContent)
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/branches/main", func(w http.ResponseWriter, _ *http.Request) {
					_ = json.NewEncoder(w).Encode(map[string]any{"commit": map[string]any{"sha": "stable"}})
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/ref/heads/main", func(w http.ResponseWriter, _ *http.Request) {
					_ = json.NewEncoder(w).Encode(map[string]any{"object": map[string]string{"sha": "parent"}})
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/refs/heads/main", func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodPatch {
						refPatched = true
						w.WriteHeader(http.StatusOK)
					}
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/commits/parent", func(w http.ResponseWriter, _ *http.Request) {
					_ = json.NewEncoder(w).Encode(map[string]any{"tree": map[string]string{"sha": "parent-tree"}})
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/blobs", func(w http.ResponseWriter, _ *http.Request) {
					_ = json.NewEncoder(w).Encode(map[string]string{"sha": "blob"})
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/trees", func(w http.ResponseWriter, _ *http.Request) {
					treeWrite = true
					_ = json.NewEncoder(w).Encode(map[string]string{"sha": "tree"})
				})
				mux.HandleFunc("/repos/"+org+"/"+repoName+"/git/commits", func(w http.ResponseWriter, _ *http.Request) {
					_ = json.NewEncoder(w).Encode(map[string]string{"sha": "commit"})
				})
				server := httptest.NewServer(mux)
				t.Cleanup(server.Close)

				p := baseParams()
				p.alreadyExisted = false
				p.mode = tc.mode
				var out bytes.Buffer
				err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, p)
				if err != nil {
					t.Fatalf("acceptIntoRepo (fresh): unexpected error: %v", err)
				}
				if !collaboratorPut || !treeWrite || !refPatched {
					t.Errorf("fresh path must provision (collaboratorPut=%v treeWrite=%v refPatched=%v)", collaboratorPut, treeWrite, refPatched)
				}
				if collaboratorPerm != tc.wantPerm {
					t.Errorf("mode %q founder permission = %q, want %q", tc.mode, collaboratorPerm, tc.wantPerm)
				}
				// A first-time accept reports "Assignment accepted:", NOT the
				// "already accepted" wording the alreadyExisted branches use.
				if !strings.Contains(out.String(), "Assignment accepted:") {
					t.Errorf("a fresh accept should report 'Assignment accepted:':\n%s", out.String())
				}
				if strings.Contains(out.String(), "already accepted") {
					t.Errorf("a fresh accept must not use the already-accepted wording:\n%s", out.String())
				}
			})
		}
	})
}

// TestAcceptIntoBareRepo: the empty_repo path never touches git-data — the
// only provisioning is the founder grant (least-privilege `push` for an
// individual assignment) — and reports bare-specific guidance on a fresh
// create, already-accepted on an existing repo.
func TestAcceptIntoBareRepo(t *testing.T) {
	const (
		org      = "o"
		repoName = "cs-principles-actions-lab-alice"
	)

	bareParams := func(alreadyExisted bool) acceptRepoParams {
		var errBuf bytes.Buffer
		ownerID := int64(4242)
		return acceptRepoParams{
			org:            org,
			classroom:      "cs-principles",
			assignment:     "actions-lab",
			mode:           "individual",
			username:       "alice",
			ownerID:        &ownerID,
			acceptedAt:     "2026-07-01T14:33:11Z",
			repoName:       repoName,
			branch:         "main",
			shim:           "", // never resolved for empty_repo
			autograderName: "default",
			emptyRepo:      true,
			fullName:       org + "/" + repoName,
			htmlURL:        "https://github.com/" + org + "/" + repoName,
			alreadyExisted: alreadyExisted,
			createSp:       ui.NewForced(&errBuf, false).Spinner("Creating"),
			createMsg:      "Creating",
		}
	}

	// Handler set shared by both subtests: founder grant PUT + inviteFounder's
	// permission read-back OK; every git-data or contents endpoint trips the
	// flag — the bare path must never call them.
	newMux := func(collaboratorPut *bool, grantedPermission *string, forbiddenCall *bool) *http.ServeMux {
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice", func(w http.ResponseWriter, r *http.Request) {
			*collaboratorPut = true
			var body struct {
				Permission string `json:"permission"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			*grantedPermission = body.Permission
			w.WriteHeader(http.StatusNoContent)
		})
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice/permission", func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]string{
				"permission": *grantedPermission,
				"role_name":  *grantedPermission,
			})
		})
		for _, path := range []string{
			"/repos/" + org + "/" + repoName + "/contents/.classroom50.yaml",
			"/repos/" + org + "/" + repoName + "/git/trees",
			"/repos/" + org + "/" + repoName + "/git/blobs",
			"/repos/" + org + "/" + repoName + "/git/commits",
			"/repos/" + org + "/" + repoName + "/branches/main",
		} {
			mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
				*forbiddenCall = true
				w.WriteHeader(http.StatusNotFound)
			})
		}
		return mux
	}

	t.Run("fresh create -> push grant only, bare guidance", func(t *testing.T) {
		var (
			collaboratorPut, forbiddenCall bool
			grantedPermission              string
		)
		server := httptest.NewServer(newMux(&collaboratorPut, &grantedPermission, &forbiddenCall))
		t.Cleanup(server.Close)

		var out bytes.Buffer
		err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, bareParams(false))
		if err != nil {
			t.Fatalf("acceptIntoRepo(bare): unexpected error: %v", err)
		}
		if !collaboratorPut {
			t.Error("bare accept must still grant the founder their role")
		}
		if grantedPermission != "push" {
			t.Errorf("individual bare accept granted %q, want least-privilege push", grantedPermission)
		}
		if forbiddenCall {
			t.Error("bare accept must not touch contents/git-data endpoints (no marker probe, no commit, no verify)")
		}
		if !strings.Contains(out.String(), "Assignment accepted") {
			t.Errorf("expected an accepted report on stdout:\n%s", out.String())
		}
		if !strings.Contains(out.String(), "autograding is disabled") {
			t.Errorf("bare accept should tell the student autograding is off:\n%s", out.String())
		}
	})

	t.Run("already exists -> already accepted, grant re-run, no probe", func(t *testing.T) {
		var (
			collaboratorPut, forbiddenCall bool
			grantedPermission              string
		)
		server := httptest.NewServer(newMux(&collaboratorPut, &grantedPermission, &forbiddenCall))
		t.Cleanup(server.Close)

		var out bytes.Buffer
		err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, bareParams(true))
		if err != nil {
			t.Fatalf("acceptIntoRepo(bare, existing): unexpected error: %v", err)
		}
		if !collaboratorPut {
			t.Error("the idempotent founder grant should re-run to heal a create-then-die accept")
		}
		if forbiddenCall {
			t.Error("an existing bare repo must not be probed for the marker (it never has one)")
		}
		if !strings.Contains(out.String(), "already accepted") {
			t.Errorf("expected an already-accepted report on stdout:\n%s", out.String())
		}
	})

	// A healthy already-accepted bare repo must tolerate a transient grant
	// failure best-effort, exactly like the templated already-accepted path —
	// a re-accept that previously succeeded must not hard-fail on an SSO-403 /
	// left-org / 5xx blip. (Regression guard for the empty_repo re-accept fix.)
	t.Run("already exists -> best-effort grant, tolerates a transient founder-grant failure", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		var out bytes.Buffer
		err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, bareParams(true))
		if err != nil {
			t.Fatalf("already-accepted bare re-accept must not hard-fail on a transient grant error: %v", err)
		}
		if !strings.Contains(out.String(), "already accepted") {
			t.Errorf("expected an already-accepted report despite the grant blip:\n%s", out.String())
		}
	})

	// A fresh create hard-fails the grant (an un-granted new repo is a broken
	// accept) and first asserts mode/size coherence: a group-shaped-but-
	// individual entry must be rejected before any grant, matching the
	// templated fresh-create path.
	t.Run("fresh create -> hard-fails on grant error", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/repos/"+org+"/"+repoName+"/collaborators/alice", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		var out bytes.Buffer
		err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, bareParams(false))
		if err == nil {
			t.Error("a fresh bare create must hard-fail when the founder grant fails")
		}
	})

	t.Run("fresh create -> rejects incoherent group metadata before granting", func(t *testing.T) {
		var (
			collaboratorPut, forbiddenCall bool
			grantedPermission              string
		)
		server := httptest.NewServer(newMux(&collaboratorPut, &grantedPermission, &forbiddenCall))
		t.Cleanup(server.Close)

		p := bareParams(false)
		p.mode = "individual" // individual mode...
		p.maxGroupSize = 3    // ...but a group size -> inconsistent, must be rejected
		var out bytes.Buffer
		err := acceptIntoRepo(newTestRESTClient(t, server), ui.NewForced(&out, false), false, &out, p)
		if err == nil {
			t.Error("bare create with incoherent mode/size must be rejected")
		}
		if collaboratorPut {
			t.Error("the coherence check must run before the founder grant")
		}
	})
}

// TestCreateEmptyPrivateAssignmentRepoInOrg_Bare: autoInit=false posts
// auto_init:false — the empty_repo wire contract.
func TestCreateEmptyPrivateAssignmentRepoInOrg_Bare(t *testing.T) {
	var createBody map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/orgs/o/repos", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&createBody)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"full_name":      "o/cs-principles-solo-alice",
			"html_url":       "https://github.com/o/cs-principles-solo-alice",
			"default_branch": "main",
		})
	})
	mux.HandleFunc("/repos/o/cs-principles-solo-alice", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"full_name":      "o/cs-principles-solo-alice",
			"html_url":       "https://github.com/o/cs-principles-solo-alice",
			"default_branch": "main",
		})
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	var out bytes.Buffer
	_, _, _, already, err := createEmptyAssignmentRepoInOrg(newTestRESTClient(t, server), ui.NewForced(&out, false), false, "alice", "cs-principles", "solo", "o", false, nil, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if already {
		t.Error("alreadyExisted = true, want false on a fresh create")
	}
	if createBody["auto_init"] != false {
		t.Errorf("create body = %v, want auto_init:false for a bare repo", createBody)
	}
}

// Issue #413: the destination org refuses the create because it doesn't let its
// members create repositories, but both creation paths fell through to a bare
// `POST %s: %w` wrap — so a student saw GitHub's raw text with no remedy.
func TestOrgRepoCreationDenied(t *testing.T) {
	const orgDenied = "You need admin access to the organization before adding a repository to it."

	// go-gh populates HTTPError.Message only from a JSON body, so the stub must
	// set Content-Type and write the status before the body.
	forbid := func(message string, headers map[string]string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			for name, value := range headers {
				w.Header().Set(name, value)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = fmt.Fprintf(w, `{"message":%q}`, message)
		}
	}

	serve := func(t *testing.T, path string, handler http.HandlerFunc) githubapi.Client {
		t.Helper()
		mux := http.NewServeMux()
		mux.HandleFunc(path, handler)
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		return newTestRESTClient(t, server)
	}

	tmpl := assignments.TemplateRef{Owner: "cs50", Repo: "hello-template", Branch: "main"}

	templated := func(client githubapi.Client) error {
		var out bytes.Buffer
		_, _, _, _, err := createTemplatedAssignmentRepoInOrg(client, ui.NewForced(&out, false), false, "alice", "cs-principles", "hello", "o", tmpl, nil, false, false)
		return err
	}
	templateless := func(client githubapi.Client, autoInit bool) error {
		var out bytes.Buffer
		_, _, _, _, err := createEmptyAssignmentRepoInOrg(client, ui.NewForced(&out, false), false, "alice", "cs-principles", "solo", "o", autoInit, nil, false)
		return err
	}

	// The wording IS this change's deliverable (#413 is a wording defect), so
	// assert every load-bearing clause: the org name, the hedge, the cause, and
	// the one action the student can take. Deliberately NOT the fix instructions:
	// a student can't change an org setting, so those live in the wiki and the
	// teacher-facing web notice.
	assertRemedy := func(t *testing.T, err error) {
		t.Helper()
		if err == nil {
			t.Fatal("err = nil, want the org repo-creation message")
		}
		msg := err.Error()
		for _, want := range []string{
			"`o`",
			"may not allow",
			"private repositories",
			"Ask your teacher",
		} {
			if !strings.Contains(msg, want) {
				t.Errorf("err = %q, want it to contain %q", msg, want)
			}
		}
		// The remedy #413 reports as useless must never appear.
		if strings.Contains(msg, "assignment setup") {
			t.Errorf("err = %q, must not blame assignment setup", msg)
		}
	}

	t.Run("403 on generate names the org and the likely cause", func(t *testing.T) {
		assertRemedy(t, templated(serve(t, "/repos/cs50/hello-template/generate", forbid(orgDenied, nil))))
	})

	t.Run("403 in the Errors[] items also matches", func(t *testing.T) {
		client := serve(t, "/repos/cs50/hello-template/generate", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = fmt.Fprintf(w, `{"message":"Repository creation failed","errors":[{"message":%q}]}`, orgDenied)
		})
		assertRemedy(t, templated(client))
	})

	for _, tc := range []struct {
		name     string
		autoInit bool
	}{
		{"auto_init (template-less shim)", true},
		{"bare (empty_repo)", false},
	} {
		t.Run("403 on POST orgs/{org}/repos: "+tc.name, func(t *testing.T) {
			assertRemedy(t, templateless(serve(t, "/orgs/o/repos", forbid(orgDenied, nil)), tc.autoInit))
		})
	}

	// A throttled 403 must stay a rate limit; rendering it as "your org blocks
	// repo creation" is the exact mislabeling this change exists to remove.
	for _, tc := range []struct {
		name    string
		headers map[string]string
	}{
		{"x-ratelimit-remaining: 0", map[string]string{"X-RateLimit-Remaining": "0"}},
		{"Retry-After", map[string]string{"Retry-After": "60"}},
	} {
		t.Run("a rate-limited 403 is not the org-denied message ("+tc.name+")", func(t *testing.T) {
			for _, err := range []error{
				templated(serve(t, "/repos/cs50/hello-template/generate", forbid(orgDenied, tc.headers))),
				templateless(serve(t, "/orgs/o/repos", forbid(orgDenied, tc.headers)), true),
			} {
				if err == nil {
					t.Fatal("err = nil, want the raw failure")
				}
				if strings.Contains(err.Error(), "may not allow") {
					t.Errorf("err = %q, want a throttle to stay unclassified", err)
				}
			}
		})
	}

	t.Run("an unrelated 403 stays unclassified", func(t *testing.T) {
		err := templated(serve(t, "/repos/cs50/hello-template/generate", forbid("Resource protected by organization SAML enforcement.", nil)))
		if err == nil {
			t.Fatal("err = nil, want the raw failure")
		}
		if strings.Contains(err.Error(), "may not allow") {
			t.Errorf("err = %q, want an unrelated 403 to stay unclassified", err)
		}
	})
}

// repo_visibility (issue #766): a public assignment creates the repo with
// private:false on both creation paths, and the org-policy refusal of a
// member's public create is recognized so the caller can fall back to private.
func TestPublicRepoVisibility(t *testing.T) {
	tmpl := assignments.TemplateRef{Owner: "cs50", Repo: "hello-template", Branch: "main"}

	t.Run("generate body carries private per visibility", func(t *testing.T) {
		for _, public := range []bool{false, true} {
			var body map[string]any
			mux := http.NewServeMux()
			mux.HandleFunc("/repos/cs50/hello-template/generate", func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewDecoder(r.Body).Decode(&body)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"full_name":      "o/cs-principles-hello-alice",
					"html_url":       "https://github.com/o/cs-principles-hello-alice",
					"default_branch": "main",
				})
			})
			mux.HandleFunc("/repos/o/cs-principles-hello-alice", func(w http.ResponseWriter, _ *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]string{"default_branch": "main"})
			})
			mux.HandleFunc("/repos/o/cs-principles-hello-alice/branches", func(w http.ResponseWriter, _ *http.Request) {
				_ = json.NewEncoder(w).Encode([]map[string]string{{"name": "main"}})
			})
			server := httptest.NewServer(mux)
			t.Cleanup(server.Close)
			var out bytes.Buffer
			_, _, _, _, err := createTemplatedAssignmentRepoInOrg(newTestRESTClient(t, server), ui.NewForced(&out, false), false, "alice", "cs-principles", "hello", "o", tmpl, nil, false, public)
			if err != nil {
				t.Fatalf("public=%v: unexpected error: %v", public, err)
			}
			if body["private"] != !public {
				t.Errorf("public=%v: generate body = %v, want private:%v", public, body, !public)
			}
		}
	})

	t.Run("org-repos body carries private per visibility", func(t *testing.T) {
		for _, public := range []bool{false, true} {
			var body map[string]any
			mux := http.NewServeMux()
			mux.HandleFunc("/orgs/o/repos", func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewDecoder(r.Body).Decode(&body)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"full_name":      "o/cs-principles-solo-alice",
					"html_url":       "https://github.com/o/cs-principles-solo-alice",
					"default_branch": "main",
				})
			})
			server := httptest.NewServer(mux)
			t.Cleanup(server.Close)
			var out bytes.Buffer
			_, _, _, _, err := createEmptyAssignmentRepoInOrg(newTestRESTClient(t, server), ui.NewForced(&out, false), false, "alice", "cs-principles", "solo", "o", true, nil, public)
			if err != nil {
				t.Fatalf("public=%v: unexpected error: %v", public, err)
			}
			if body["private"] != !public {
				t.Errorf("public=%v: create body = %v, want private:%v", public, body, !public)
			}
		}
	})

	refuse := func(status int, message string) githubapi.Client {
		mux := http.NewServeMux()
		handler := func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = fmt.Fprintf(w, `{"message":%q}`, message)
		}
		mux.HandleFunc("/orgs/o/repos", handler)
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)
		return newTestRESTClient(t, server)
	}
	create := func(client githubapi.Client) error {
		var out bytes.Buffer
		_, _, _, _, err := createEmptyAssignmentRepoInOrg(client, ui.NewForced(&out, false), false, "alice", "cs-principles", "solo", "o", true, nil, true)
		return err
	}

	// GitHub words the refusal differently per endpoint/policy; the matcher
	// keys on "visibility" or "public repositor…" in either message slot.
	t.Run("visibility refusals are recognized for the private fallback", func(t *testing.T) {
		for _, tc := range []struct {
			status  int
			message string
		}{
			{http.StatusUnprocessableEntity, "Visibility level of public is not allowed for this organization."},
			{http.StatusForbidden, "Only organization owners can create public repositories."},
		} {
			err := create(refuse(tc.status, tc.message))
			if err == nil {
				t.Fatalf("%d %q: err = nil, want the refusal", tc.status, tc.message)
			}
			if !isPublicRepoCreationDenied(err) {
				t.Errorf("isPublicRepoCreationDenied(%d %q) = false, want true", tc.status, tc.message)
			}
		}
	})

	t.Run("unrelated failures never trigger the private fallback", func(t *testing.T) {
		for _, tc := range []struct {
			status  int
			message string
		}{
			{http.StatusForbidden, "Resource protected by organization SAML enforcement."},
			{http.StatusUnprocessableEntity, "name already exists on this account"},
			{http.StatusInternalServerError, "Server Error"},
		} {
			err := create(refuse(tc.status, tc.message))
			if err == nil {
				// The already-exists 422 recovers via GET and legitimately
				// returns nil; it must simply not be classified as a refusal.
				continue
			}
			if isPublicRepoCreationDenied(err) {
				t.Errorf("isPublicRepoCreationDenied(%d %q) = true, want false", tc.status, tc.message)
			}
		}
	})
}
