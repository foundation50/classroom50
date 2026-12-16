package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/cli/go-gh/v2/pkg/api"
	"go.yaml.in/yaml/v4"

	"github.com/foundation50/classroom50-cli-shared/contract"
	"github.com/foundation50/classroom50-cli-shared/ghutil"
	"github.com/foundation50/gh-teacher/internal/assignment"
	"github.com/foundation50/gh-teacher/internal/configrepo"
)

// TestSkeletonFiles_Manifest pins every path the init skeleton
// commits and the placeholder substitutions applied to each. A
// missing file or stale placeholder breaks grading silently —
// runtime errors only show up the first time a student submits.
func TestSkeletonFiles_Manifest(t *testing.T) {
	files, err := skeletonFiles("main")
	if err != nil {
		t.Fatalf("skeletonFiles: %v", err)
	}

	wantPaths := []string{
		".github/workflows/autograde-runner.yaml",
		".github/workflows/publish-pages.yaml",
		".github/workflows/collect-scores.yaml",
		".github/workflows/regrade.yaml",
		".github/workflows/probe-token.yaml",
		".github/scripts/runner.py",
		".github/scripts/collect_scores.py",
		".github/scripts/regrade_repos.py",
		".github/scripts/probe_token.py",
		".github/scripts/ensure_feedback_pr.py",
		"README.md",
	}
	for _, p := range wantPaths {
		if _, ok := files[p]; !ok {
			t.Errorf("skeleton missing %q (got files: %v)", p, keys(files))
		}
	}

	// No org-level autograder.py — the diagnostic stub now ships
	// inside gh-teacher (embed/autograder.py) and is written to
	// `<classroom>/autograder.py` only when teachers explicitly run
	// `gh teacher autograder set-default`. Org-level scaffolding
	// would silently re-introduce the old "default lives at the org
	// level" architecture.
	if _, ok := files[".github/scripts/autograder.py"]; ok {
		t.Errorf("init skeleton must not include .github/scripts/autograder.py — defaults are classroom-scoped now")
	}

	// {{DEFAULT_BRANCH}} substituted everywhere; a leak would 404
	// publish-pages's `on:` branch trigger.
	for path, body := range files {
		if strings.Contains(body, "{{DEFAULT_BRANCH}}") {
			t.Errorf("skeleton leaked {{DEFAULT_BRANCH}} placeholder in %s:\n%s", path, body)
		}
	}

	// __pycache__ isn't dot-prefixed, so //go:embed walks it; skeletonFiles
	// must filter the bytecode out.
	for path := range files {
		if strings.Contains(path, "__pycache__") || strings.HasSuffix(path, ".pyc") {
			t.Errorf("skeleton must not embed bytecode-cache path %q", path)
		}
	}

	// publish-pages must actually publish the org-level scripts the
	// autograde-runner fetches from Pages — runner.py and the Phase 2
	// ensure_feedback_pr.py. A missing copy line would 404 the runtime
	// fetch and silently disable grading / the Feedback PR.
	pubBody, ok := files[".github/workflows/publish-pages.yaml"]
	if !ok {
		t.Fatal("publish-pages.yaml missing from skeleton")
	}
	for _, script := range []string{"runner.py", "ensure_feedback_pr.py"} {
		if !strings.Contains(pubBody, "_site/"+script) {
			t.Errorf("publish-pages.yaml does not publish %s to the site root (autograde-runner fetches it from Pages)", script)
		}
	}

	// The classrooms index must publish the `active` archival flag so the
	// student accept page can refuse an archived classroom.
	if !strings.Contains(pubBody, `"active"`) {
		t.Error("publish-pages.yaml classrooms index must include the \"active\" key so the student accept page can refuse archived classrooms")
	}

	// Publishes queue rather than cancel each other; see the comment in the
	// workflow for why cancel-in-progress must stay false.
	var pubDoc any
	if err := yaml.Unmarshal([]byte(pubBody), &pubDoc); err != nil {
		t.Fatalf("publish-pages.yaml: %v", err)
	}
	if got, ok := nested(pubDoc, "concurrency", "queue"); !ok || got != "max" {
		t.Errorf("publish-pages.yaml concurrency.queue = %v, want \"max\"", got)
	}
	if got, ok := nested(pubDoc, "concurrency", "cancel-in-progress"); !ok || got != false {
		t.Errorf("publish-pages.yaml concurrency.cancel-in-progress = %v, want false", got)
	}
}

// TestSkeletonFiles_AutogradeRunner pins the runner workflow's
// shape: two-job structure with runtime dispatch in setup → grade,
// language toolchains, autograder fetch, post-grade publish. A
// regression here breaks grading for every student silently.
//
// Asserts on the parsed YAML structure where possible (more
// resilient to whitespace/indent changes); falls back to substring
// checks only for content embedded inside `run:` shell scripts and
// inline-Python blocks where YAML structure can't see the value.
func TestSkeletonFiles_AutogradeRunner(t *testing.T) {
	files, err := skeletonFiles("main")
	if err != nil {
		t.Fatalf("skeletonFiles: %v", err)
	}
	body, ok := files[".github/workflows/autograde-runner.yaml"]
	if !ok {
		t.Fatalf("autograde-runner.yaml missing from skeleton")
	}

	var doc map[string]any
	if err := yaml.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatalf("parse autograde-runner.yaml: %v", err)
	}

	// `on: workflow_call` — required for the student-repo shim's `uses:` to work.
	if _, hasCall := nested(doc, "on", "workflow_call"); !hasCall {
		t.Errorf("autograde-runner.yaml missing `on.workflow_call` (student shim's uses: would fail)")
	}

	// Workflow-level permissions: contents:write (publish release, push tag),
	// statuses:write (post commit status).
	for _, perm := range []string{"contents", "statuses"} {
		got, ok := nested(doc, "permissions", perm)
		if !ok || got != "write" {
			t.Errorf("autograde-runner.yaml workflow permissions[%q] = %v, want \"write\"", perm, got)
		}
	}

	jobsValue, _ := nested(doc, "jobs")
	jobs, ok := jobsValue.(map[string]any)
	if !ok {
		t.Fatal("jobs: not a map")
	}
	if got := sortedMapKeys(jobs); !reflect.DeepEqual(got, []string{"grade", "setup"}) {
		t.Errorf("autograde jobs = %v, want setup/grade only (every job bills a rounded-up minute, #1019)", got)
	}
	if got := workflowStepsByUsesPrefix(jobs["grade"], "actions/upload-artifact@"); len(got) != 0 {
		t.Errorf("grade upload-artifact steps = %d, want zero", len(got))
	}
	if got, ok := nested(doc, "jobs", "setup", "outputs", "release-assets"); !ok || got != "${{ steps.read.outputs.release-assets }}" {
		t.Errorf("setup release-assets output = %#v", got)
	}
	if got, ok := nested(doc, "jobs", "grade", "env", "RELEASE_ASSETS"); !ok || got != "${{ needs.setup.outputs.release-assets }}" {
		t.Errorf("grade RELEASE_ASSETS = %#v", got)
	}

	// Workflow-level concurrency: every push grades (no cancel).
	if got, ok := nested(doc, "concurrency", "cancel-in-progress"); !ok || got != false {
		t.Errorf("autograde-runner.yaml concurrency.cancel-in-progress = %v, want false", got)
	}

	// Cross-binary literal parity: the `feedback` base-branch name now
	// lives in ensure_feedback_pr.py (BASE_BRANCH), fetched from Pages by
	// the Feedback PR step. It must match contract.FeedbackBaseBranch, the
	// branch the org ruleset (internal/orgrules) targets — a drift would point
	// the runner and the ruleset at different branches, silently breaking the
	// frozen-base lock.
	// This is the enforced single-source the "keep in lockstep" comment asks
	// for (Phase 1; moved to the script in Phase 2).
	fbScript, ok := files[".github/scripts/ensure_feedback_pr.py"]
	if !ok {
		t.Fatal("ensure_feedback_pr.py missing from skeleton")
	}
	wantBaseBranch := "BASE_BRANCH = \"" + contract.FeedbackBaseBranch + "\""
	if !strings.Contains(fbScript, wantBaseBranch) {
		t.Errorf("ensure_feedback_pr.py does not pin %s (FeedbackBaseBranch drift vs the org ruleset)", wantBaseBranch)
	}

	// F1: the grade job must pass MODE through to runner.py so a group
	// autograder's multi-username result.json is validated (not rejected).
	if got, ok := nested(doc, "jobs", "grade", "env", "MODE"); !ok || got == "" {
		t.Errorf("autograde-runner.yaml grade.env.MODE = %v, want the setup `mode` output (F1 mode-aware validation)", got)
	}

	// === grade job ===
	if got, _ := nested(doc, "jobs", "grade", "runs-on"); got != "${{ fromJSON(needs.setup.outputs.runs-on) }}" {
		t.Errorf("grade.runs-on = %v, want fromJSON(needs.setup.outputs.runs-on) parameterization (runs-on is emitted as a JSON array to support multi-label custom runners)", got)
	}
	if got, _ := nested(doc, "jobs", "grade", "container"); got != "${{ fromJSON(needs.setup.outputs.container) }}" {
		t.Errorf("grade.container = %v, want fromJSON(needs.setup.outputs.container)", got)
	}
	if got, _ := nested(doc, "jobs", "grade", "needs"); got != "setup" {
		t.Errorf("grade.needs = %v, want \"setup\"", got)
	}
	// Pin shell: bash on the grade job — Actions falls back to `sh -e`
	// inside containers, and our run: blocks use bash idioms (`set -euo pipefail`).
	if got, _ := nested(doc, "jobs", "grade", "defaults", "run", "shell"); got != "bash" {
		t.Errorf("grade.defaults.run.shell = %v, want \"bash\" (steps fail in non-bash containers)", got)
	}

	gradeCheckouts := workflowStepsByUsesPrefix(jobs["grade"], "actions/checkout@")
	if len(gradeCheckouts) != 1 {
		t.Fatalf("grade checkout action count = %d, want exactly one", len(gradeCheckouts))
	}
	gradeCheckout := gradeCheckouts[0]
	wantGradeCheckoutInputs := map[string]any{
		"ref":                 "${{ github.sha }}",
		"fetch-depth":         0,
		"persist-credentials": false,
	}
	if got, _ := nested(gradeCheckout, "with"); !reflect.DeepEqual(got, wantGradeCheckoutInputs) {
		t.Errorf("grade checkout inputs = %#v, want %#v", got, wantGradeCheckoutInputs)
	}

	// === setup job: outputs the inline validator emits ===
	setupOutputs, _ := nested(doc, "jobs", "setup", "outputs")
	outputsMap, _ := setupOutputs.(map[string]any)
	for _, out := range []string{
		"submission-tag", "runs-on", "container",
		"python", "node", "java", "go", "rust", "apt", "apt-install-flags",
		"base-url", "classroom", "assignment",
		// is-acceptance gates the whole skip-the-acceptance-commit path;
		// a dropped output would make every gate below read empty and
		// re-grade the acceptance commit.
		"is-acceptance",
		// is-shim-update gates the skip for a teacher-side submission-mode
		// shim retrofit commit — the backstop behind the [skip ci] in the
		// retrofit commit message.
		"is-shim-update",
		// branch-push-suppressed gates the tag-mode stale-shim defense: a
		// branch-triggered run on a tag-mode assignment must not tag or
		// grade. A dropped output would read empty and grade every push,
		// defeating the cost lever the mode exists for. (The step-level
		// submission-mode emit stays for run-log debugging, but it is NOT a
		// job output — branch-push-suppressed is the only gate.)
		"branch-push-suppressed",
		// foreign-tag-suppressed gates the milestone-tags twin: a pushed tag
		// matching neither submit/* nor any configured submission_tags
		// pattern must not tag or grade.
		"foreign-tag-suppressed",
		// trigger-tag carries the milestone tag that triggered the run so
		// the Release title can note it ("via phase1").
		"trigger-tag",
		// no-autograder no longer skips the grade job (the submission is
		// still recorded via runner.py's vacuous pass); the output is retained
		// so the toolchain-setup steps can skip provisioning a toolchain the
		// recording path won't use. A dropped output would read empty and
		// re-provision toolchains on every no-autograder submission.
		"no-autograder",
	} {
		if _, ok := outputsMap[out]; !ok {
			t.Errorf("setup.outputs missing %q", out)
		}
	}

	// === acceptance-commit skip wiring ===
	// The acceptance commit (the one that introduced .classroom50.yaml,
	// student-authored, so it fires this workflow) has nothing to grade.
	// The setup `acceptance` step detects it via the Pages-fetched
	// runner.py and emits is-acceptance; the tag/read steps and the grade
	// job are gated off it. A silent revert of any of these would re-grade
	// every acceptance commit and republish the spurious 0/0 release —
	// exactly what this guard exists to prevent.
	//
	// grade is gated at the job level. The gate carries three skips: the acceptance commit, a
	// teacher-side shim-retrofit commit (is-shim-update, the [skip ci]
	// backstop), and a suppressed run (branch-push-suppressed /
	// foreign-tag-suppressed, the stale-shim defenses). The no-autograder
	// case still runs the grade job so the submission is recorded: runner.py
	// synthesizes a vacuous-pass (0/0 success) result and the Release step
	// publishes it, keeping the submission visible on the teacher dashboard
	// (which reads submit/* releases). Toolchain setup is separately gated
	// off no-autograder so the recording path spends no minutes provisioning
	// unused toolchains.
	wantGradeIf := "needs.setup.outputs.is-acceptance != 'true' && " +
		"needs.setup.outputs.is-shim-update != 'true' && " +
		"needs.setup.outputs.branch-push-suppressed != 'true' && " +
		"needs.setup.outputs.foreign-tag-suppressed != 'true'"
	if got, _ := nested(doc, "jobs", "grade", "if"); got != wantGradeIf {
		t.Errorf("grade.if = %v, want the acceptance + shim-update + suppressed-push + foreign-tag skip gate", got)
	}
	// The setup checkout must use full history: _baseline_scan walks back
	// to the commit that added .classroom50.yaml, and a shallow clone
	// hides it (the un-deepenable case fails open to grade, but a silent
	// regression here would make detection unreliable).
	if !strings.Contains(body, "fetch-depth: 0") {
		t.Errorf("autograde-runner.yaml setup checkout missing fetch-depth: 0 (acceptance scan needs full history)")
	}
	// The tag and read steps are step-gated off the same detection so the
	// acceptance commit produces no submit/* tag and no metadata read. Both
	// use folded (>-) multi-line ifs now, so assert on the parsed step
	// conditions rather than a raw substring. The tag step additionally
	// gates on branch-push-suppressed: it runs AFTER the read step so a
	// tag-mode branch push (stale every-push shim) never mints a tag for a
	// run that won't grade.
	setupSteps, _ := nested(doc, "jobs", "setup", "steps")
	stepIf := func(id string) string {
		steps, _ := setupSteps.([]any)
		for _, s := range steps {
			m, _ := s.(map[string]any)
			if m["id"] == id {
				cond, _ := m["if"].(string)
				return cond
			}
		}
		return ""
	}
	for _, id := range []string{"read", "tag"} {
		cond := stepIf(id)
		for _, gate := range []string{
			"steps.acceptance.outputs.is-acceptance != 'true'",
			"steps.acceptance.outputs.is-shim-update != 'true'",
		} {
			if !strings.Contains(cond, gate) {
				t.Errorf("autograde-runner.yaml %s step if = %q, missing gate %q", id, cond, gate)
			}
		}
	}
	if cond := stepIf("tag"); !strings.Contains(cond, "steps.read.outputs.branch-push-suppressed != 'true'") {
		t.Errorf("autograde-runner.yaml tag step if = %q, missing the branch-push-suppressed gate (a suppressed tag-mode push must not mint a tag)", cond)
	}
	if cond := stepIf("tag"); !strings.Contains(cond, "steps.read.outputs.foreign-tag-suppressed != 'true'") {
		t.Errorf("autograde-runner.yaml tag step if = %q, missing the foreign-tag-suppressed gate (a non-submission tag must not mint a canonical tag)", cond)
	}
	// The read step's suppression decision classifies branch vs tag runs from
	// $REF, so the env mapping is load-bearing: dropped, REF reads empty,
	// every run classifies as branch-triggered, and tag-mode submit/* TAG
	// pushes get suppressed — grading stops for tag mode entirely. The Python
	// tests inject REF themselves, so only this pin catches the mapping.
	stepEnv := func(id string) map[string]any {
		steps, _ := setupSteps.([]any)
		for _, s := range steps {
			m, _ := s.(map[string]any)
			if m["id"] == id {
				env, _ := m["env"].(map[string]any)
				return env
			}
		}
		return nil
	}
	if got := stepEnv("read")["REF"]; got != "${{ github.ref }}" {
		t.Errorf("read step env.REF = %v, want ${{ github.ref }} (suppression classifies branch vs tag runs from it)", got)
	}
	// submission-tag was rewired from the read step to the tag step (which
	// now runs after read); pin the expression VALUE, not just key presence —
	// a typo'd expression would silently feed an empty TAG to the release
	// step.
	if got := outputsMap["submission-tag"]; got != "${{ steps.tag.outputs.tag }}" {
		t.Errorf("setup.outputs.submission-tag = %v, want ${{ steps.tag.outputs.tag }}", got)
	}
	// Branch trigger only — a tag push is always a submission, so the
	// detection step must not run on tag pushes (its absence leaves
	// is-acceptance empty, which the != 'true' gates treat as grade).
	if !strings.Contains(body, "if: github.ref_type == 'branch'") {
		t.Errorf("autograde-runner.yaml acceptance step not restricted to branch pushes")
	}
	// Fail open: both the fetch-failure branch and the run-failure branch
	// of the detection step must write is-acceptance=false so an uncertain
	// detection grades rather than dropping a real submission.
	if !strings.Contains(body, `echo "is-acceptance=false" >> "$GITHUB_OUTPUT"`) {
		t.Errorf("autograde-runner.yaml acceptance step missing the fail-open is-acceptance=false fallback")
	}
	if !strings.Contains(body, "--detect-acceptance") {
		t.Errorf("autograde-runner.yaml acceptance step doesn't invoke runner.py --detect-acceptance")
	}

	// === substring checks for content embedded inside run: scripts ===
	// These check semantics that YAML structure can't see — shell-
	// script lines, inline-Python statements, regex literals.
	var pipSteps []map[string]any
	for _, step := range workflowSteps(jobs["setup"]) {
		run, _ := step["run"].(string)
		if strings.Contains(run, "python3 -m pip install") {
			pipSteps = append(pipSteps, step)
		}
	}
	if len(pipSteps) != 1 {
		t.Errorf("setup pip install step count = %d, want exactly one", len(pipSteps))
	} else if got := pipSteps[0]["working-directory"]; got != "${{ runner.temp }}" {
		t.Errorf("setup pip install working-directory = %#v, want runner.temp", got)
	}

	// Auto-tag step: short-SHA suffix prevents collisions; idempotency
	// reuses an existing submit/* tag for the same SHA. `--refs` filters
	// out annotated-tag `^{}` peeled-ref rows that would otherwise be
	// captured by the awk pattern.
	for _, want := range []string{
		`refs/tags/*`,
		`TAG="submit/$(date -u +%Y-%m-%dT%H-%M-%SZ)-$(echo "$SHA" | cut -c1-7)"`,
		`git push origin "refs/tags/$TAG"`,
		`git ls-remote --refs --tags origin`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("autograde-runner.yaml missing tag step line %q", want)
		}
	}

	// Inline-Python validator runs in setup. Its outputs are the
	// runtime-dispatch points the grade job reads.
	if !strings.Contains(body, `shell: python3 {0}`) {
		t.Errorf("autograde-runner.yaml setup step missing inline Python validator")
	}
	if !strings.Contains(body, `f"https://{owner}.github.io/classroom50"`) {
		t.Errorf("autograde-runner.yaml base_url not org-level")
	}

	// runtime.container.user → container.options translation must use
	// an explicit allow-list build (`emitted = {"image": image}` etc.)
	// rather than copying unknown keys through. Mirrors Go's
	// `assignment.ContainerSpec` + DisallowUnknownFields. Only `image`
	// and `user` are container keys — private registry auth is out of
	// scope for this model, so images must be publicly pullable.
	for _, want := range []string{
		`_RUNTIME_KEYS = {"runs-on", "container", "python", "node", "java", "go", "rust", "apt", "apt-recommends"}`,
		`_CONTAINER_KEYS = {"image", "user"}`,
		`emitted = {"image": image}`,
		`emitted["options"] = f"--user {user}"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("inline validator missing %q (allow-list / user→options translation)", want)
		}
	}

	// Toolchain steps gated on matching setup outputs, NOT the no-autograder
	// recording path, AND a hosted runner (`runner.environment !=
	// 'self-hosted'`); see the workflow comment / #369. The no-autograder
	// clause keeps the recording path from provisioning unused toolchains.
	for _, want := range []string{
		"if: needs.setup.outputs.python != '' && needs.setup.outputs.no-autograder != 'true' && runner.environment != 'self-hosted'",
		"actions/setup-python@v7",
		"if: needs.setup.outputs.node != '' && needs.setup.outputs.no-autograder != 'true' && runner.environment != 'self-hosted'",
		"actions/setup-node@v7",
		"if: needs.setup.outputs.java != '' && needs.setup.outputs.no-autograder != 'true' && runner.environment != 'self-hosted'",
		"actions/setup-java@v6",
		"if: needs.setup.outputs.go != '' && needs.setup.outputs.no-autograder != 'true' && runner.environment != 'self-hosted'",
		"actions/setup-go@v7",
		"if: needs.setup.outputs.rust != '' && needs.setup.outputs.no-autograder != 'true' && runner.environment != 'self-hosted'",
		"dtolnay/rust-toolchain@master",
		"if: needs.setup.outputs.apt != '' && needs.setup.outputs.no-autograder != 'true' && runner.os == 'Linux' && runner.environment != 'self-hosted'",
		// The install line takes its flags from the validator's fixed-choice
		// output; a hardcoded flag here would silently ignore apt-recommends.
		"sudo apt-get install -y ${{ needs.setup.outputs.apt-install-flags }} ${{ needs.setup.outputs.apt }}",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("autograde-runner.yaml missing toolchain dispatch %q", want)
		}
	}
	if strings.Contains(body, "apt-get install -y --no-install-recommends") {
		t.Errorf("autograde-runner.yaml hardcodes --no-install-recommends; the flag must come from needs.setup.outputs.apt-install-flags")
	}

	// runner.py is fetched at the org-level URL on every run, with
	// curl --retry so a transient Pages 5xx doesn't fail the whole run.
	if !strings.Contains(body, `${PAGES_BASE_URL}/runner.py`) {
		t.Errorf("autograde-runner.yaml doesn't fetch runner.py at the org-level URL")
	}
	if !strings.Contains(body, "--retry 3") || !strings.Contains(body, "--retry-all-errors") {
		t.Errorf("autograde-runner.yaml runner.py curl is missing retry flags (single point of failure on Pages 5xx)")
	}

	// The Feedback PR logic lives in ensure_feedback_pr.py, fetched from
	// Pages like runner.py (the reusable workflow has no config-repo
	// checkout). The step must be the thin fetch+exec shim, not inline bash.
	if !strings.Contains(body, `${PAGES_BASE_URL}/ensure_feedback_pr.py`) {
		t.Errorf("autograde-runner.yaml doesn't fetch ensure_feedback_pr.py at the org-level URL (Feedback PR logic should be Pages-fetched, not inline)")
	}

	// Commit status posted always; release publish skipped on error.
	if !strings.Contains(body, `context="classroom50/autograde"`) {
		t.Errorf("autograde-runner.yaml doesn't post the classroom50/autograde commit status")
	}
	// Suppressed runs (foreign tag, tag-mode branch push) report under a
	// DISTINCT context: the student's work exists but was NOT graded, and a
	// green classroom50/autograde would read as "graded successfully" to any
	// human or client checking that context. Exactly the two suppression
	// statuses use it; the nothing-to-grade skips (acceptance, shim-update,
	// no-autograder) stay on the main context.
	if got := strings.Count(body, `context="classroom50/autograde-skipped"`); got != 2 {
		t.Errorf("classroom50/autograde-skipped context count = %d, want 2 (foreign-tag + suppressed-push statuses)", got)
	}
	if !strings.Contains(body, "if: success() && steps.autograde.outputs.status != 'error'") {
		t.Errorf("release step not gated on success() && status != 'error'")
	}
	if _, ok := workflowStepByID(jobs["grade"], "autograde"); !ok {
		t.Error("grade autograde step is missing")
	}
	var releaseSteps []map[string]any
	for _, step := range workflowSteps(jobs["grade"]) {
		run, _ := step["run"].(string)
		if strings.Contains(run, `gh release create "$TAG" result.json`) {
			releaseSteps = append(releaseSteps, step)
		}
	}
	if len(releaseSteps) != 1 {
		t.Errorf("grade Release step count = %d, want exactly one", len(releaseSteps))
	} else {
		releaseStep := releaseSteps[0]
		if got, ok := nested(releaseStep, "env", "STAGED_RELEASE_BASENAMES"); !ok || got != "${{ steps.autograde.outputs.release-assets }}" {
			t.Errorf("Release step STAGED_RELEASE_BASENAMES = %#v", got)
		}
		if got, ok := nested(releaseStep, "env", "STAGED_RELEASE_DIR"); !ok || got != "${{ steps.autograde.outputs.release-assets-dir }}" {
			t.Errorf("Release step STAGED_RELEASE_DIR = %#v", got)
		}
		releaseRun, _ := releaseStep["run"].(string)
		for _, want := range []string{
			`ASSETS_DIR="${STAGED_RELEASE_DIR:-${RUNNER_TEMP:-/tmp}/classroom50-release-assets}"`,
			`if [[ -n "${STAGED_RELEASE_BASENAMES:-}" ]]; then`,
			`IFS=',' read -r -a ASSET_NAMES <<< "${STAGED_RELEASE_BASENAMES:-}"`,
			`[[ ! "$NAME" =~ ^[A-Za-z0-9._-]{1,255}$ || "$NAME" == .* || "$NAME" == *. || "$NAME" == *..* ]]`,
			`[[ ! -f "$ASSET" || -L "$ASSET" ]]`,
			`EXTRA_ASSETS+=("$ASSET")`,
			`gh release delete "$TAG" --repo "$GITHUB_REPOSITORY" --yes`,
			`gh release create "$TAG" result.json ${EXTRA_ASSETS[@]+"${EXTRA_ASSETS[@]}"}`,
			// Immutable-release tolerance (regrade failed live 2026-08-07): a
			// rejected delete re-checks existence; if the release survived,
			// warn and keep it instead of failing the grade job.
			`if ! DELETE_ERR="$(gh release delete "$TAG" --repo "$GITHUB_REPOSITORY" --yes 2>&1)"; then`,
			`the release at $TAG is immutable (org ruleset) and $KEPT_MSG`,
			`gradebook collection keeps reading the OLD release's result.json`,
		} {
			if !strings.Contains(releaseRun, want) {
				t.Errorf("Release shell is missing %q", want)
			}
		}
		// Immutable releases reject a post-create upload/edit, so assets must be
		// collected BEFORE the release is created (extras attached in the same
		// `gh release create`). Assert the collection loop precedes creation.
		collectAt := strings.Index(releaseRun, `EXTRA_ASSETS+=("$ASSET")`)
		createAt := strings.Index(releaseRun, `gh release create "$TAG" result.json ${EXTRA_ASSETS[@]+"${EXTRA_ASSETS[@]}"}`)
		if collectAt < 0 || createAt < 0 || collectAt >= createAt {
			t.Errorf("Release shell must collect extras before `gh release create` (collect=%d create=%d)", collectAt, createAt)
		}

		t.Run("ReleaseShellAllowsEmptyAssetList", func(t *testing.T) {
			tmp := t.TempDir()
			binDir := filepath.Join(tmp, "bin")
			if err := os.MkdirAll(binDir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(binDir, "gh"), []byte("#!/bin/sh\ncase \"$1\" in api) echo false ;; esac\nexit 0\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"result.json", "release-body.md"} {
				if err := os.WriteFile(filepath.Join(tmp, name), []byte("fixture"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			cmd := exec.Command("bash", "-c", releaseRun)
			cmd.Dir = tmp
			cmd.Env = append(os.Environ(),
				"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"GH_TOKEN=test-token",
				"GITHUB_REPOSITORY=example/classroom-assignment-student",
				"STAGED_RELEASE_BASENAMES=",
				"TAG=submit/test",
			)
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("Release shell with no extras: %v\n%s", err, output)
			}
		})

		t.Run("ReleaseShellFiltersInvalidAndCreatesWithExtras", func(t *testing.T) {
			tmp := t.TempDir()
			binDir := filepath.Join(tmp, "bin")
			if err := os.MkdirAll(binDir, 0o700); err != nil {
				t.Fatal(err)
			}
			ghLog := filepath.Join(tmp, "gh.log")
			// `release view` succeeds and the immutable probe answers false, so
			// the exists/delete-then-recreate path runs.
			fakeGH := []byte(`#!/bin/sh
printf '%s\n' "$*" >> "$GH_LOG"
case "$1" in
  api) echo false; exit 0 ;;
esac
`)
			if err := os.WriteFile(filepath.Join(binDir, "gh"), fakeGH, 0o700); err != nil {
				t.Fatal(err)
			}

			for _, name := range []string{"result.json", "release-body.md"} {
				if err := os.WriteFile(filepath.Join(tmp, name), []byte("fixture"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			runnerTemp := filepath.Join(tmp, "runner")
			assetsDir := filepath.Join(runnerTemp, "classroom50-release-assets")
			if err := os.MkdirAll(assetsDir, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"result..json", "first.pdf", "second.pdf"} {
				if err := os.WriteFile(filepath.Join(assetsDir, name), []byte("fixture"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			cmd := exec.Command("bash", "-c", releaseRun)
			cmd.Dir = tmp
			cmd.Env = append(os.Environ(),
				"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"GH_LOG="+ghLog,
				"GH_TOKEN=test-token",
				"GITHUB_REPOSITORY=example/classroom-assignment-student",
				"STAGED_RELEASE_BASENAMES=result..json,first.pdf,second.pdf",
				"STAGED_RELEASE_DIR="+assetsDir,
				"RUNNER_TEMP="+runnerTemp,
				"TAG=submit/test",
			)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("Release shell: %v\n%s", err, output)
			}

			log, err := os.ReadFile(ghLog)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(log), "result..json") {
				t.Errorf("invalid staged basename reached gh:\n%s", log)
			}
			// Immutable-safe: view -> immutable probe -> delete (exists, mutable)
			// -> create with result.json plus the two valid extras attached
			// atomically. No post-create upload.
			gotCalls := strings.Split(strings.TrimSpace(string(log)), "\n")
			wantCalls := []string{
				"release view submit/test --repo example/classroom-assignment-student",
				"api repos/example/classroom-assignment-student/releases/tags/submit/test --jq .immutable",
				"release delete submit/test --repo example/classroom-assignment-student --yes",
				"release create submit/test result.json " +
					filepath.Join(assetsDir, "first.pdf") + " " +
					filepath.Join(assetsDir, "second.pdf") +
					" --repo example/classroom-assignment-student --title Submission submit/test --notes-file release-body.md --latest=true",
			}
			if !reflect.DeepEqual(gotCalls, wantCalls) {
				t.Errorf("gh calls = %#v, want %#v", gotCalls, wantCalls)
			}
			if !strings.Contains(string(output), "::warning::release_assets: invalid staged basename (skipped)") {
				t.Errorf("Release shell output missing invalid-basename warning:\n%s", output)
			}
		})

		// Immutable release (the repo/org setting, regrade lost a release live
		// 2026-09-12): GitHub lets the delete through but then refuses the tag
		// name forever, so the step must not touch the release at all: no
		// delete, no create, warn, exit 0.
		t.Run("ReleaseShellKeepsImmutableRelease", func(t *testing.T) {
			tmp := t.TempDir()
			binDir := filepath.Join(tmp, "bin")
			if err := os.MkdirAll(binDir, 0o700); err != nil {
				t.Fatal(err)
			}
			ghLog := filepath.Join(tmp, "gh.log")
			fakeGH := []byte(`#!/bin/sh
printf '%s\n' "$*" >> "$GH_LOG"
case "$1 $2" in
  "api repos/example/classroom-assignment-student/releases/tags/submit/test")
    echo true
    ;;
esac
exit 0
`)
			if err := os.WriteFile(filepath.Join(binDir, "gh"), fakeGH, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"result.json", "release-body.md"} {
				if err := os.WriteFile(filepath.Join(tmp, name), []byte("fixture"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			cmd := exec.Command("bash", "-c", releaseRun)
			cmd.Dir = tmp
			cmd.Env = append(os.Environ(),
				"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"GH_LOG="+ghLog,
				"GH_TOKEN=test-token",
				"GITHUB_REPOSITORY=example/classroom-assignment-student",
				"STAGED_RELEASE_BASENAMES=",
				"TAG=submit/test",
			)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("Release shell must exit 0 for an immutable release: %v\n%s", err, output)
			}
			if !strings.Contains(string(output), "::warning::the release at submit/test is immutable and cannot be refreshed") {
				t.Errorf("Release shell output missing the immutable-release warning:\n%s", output)
			}
			log, err := os.ReadFile(ghLog)
			if err != nil {
				t.Fatal(err)
			}
			wantCalls := []string{
				"release view submit/test --repo example/classroom-assignment-student",
				"api repos/example/classroom-assignment-student/releases/tags/submit/test --jq .immutable",
			}
			if got := strings.Split(strings.TrimSpace(string(log)), "\n"); !reflect.DeepEqual(got, wantCalls) {
				t.Errorf("immutable release: gh calls = %#v, want %#v (no delete, no create: the tag name would be burned)", got, wantCalls)
			}
		})

		// A failed immutability probe must fail safe: guessing "mutable" and
		// deleting would burn the tag name if the guess is wrong.
		t.Run("ReleaseShellKeepsReleaseWhenProbeFails", func(t *testing.T) {
			tmp := t.TempDir()
			binDir := filepath.Join(tmp, "bin")
			if err := os.MkdirAll(binDir, 0o700); err != nil {
				t.Fatal(err)
			}
			ghLog := filepath.Join(tmp, "gh.log")
			fakeGH := []byte(`#!/bin/sh
printf '%s\n' "$*" >> "$GH_LOG"
case "$1" in
  api) echo "HTTP 502" >&2; exit 1 ;;
esac
exit 0
`)
			if err := os.WriteFile(filepath.Join(binDir, "gh"), fakeGH, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"result.json", "release-body.md"} {
				if err := os.WriteFile(filepath.Join(tmp, name), []byte("fixture"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			cmd := exec.Command("bash", "-c", releaseRun)
			cmd.Dir = tmp
			cmd.Env = append(os.Environ(),
				"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"GH_LOG="+ghLog,
				"GH_TOKEN=test-token",
				"GITHUB_REPOSITORY=example/classroom-assignment-student",
				"STAGED_RELEASE_BASENAMES=",
				"TAG=submit/test",
			)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("Release shell must exit 0 when the probe fails: %v\n%s", err, output)
			}
			if !strings.Contains(string(output), "could not be checked") {
				t.Errorf("Release shell output missing the unchecked-immutability warning:\n%s", output)
			}
			log, err := os.ReadFile(ghLog)
			if err != nil {
				t.Fatal(err)
			}
			for _, forbidden := range []string{"release delete", "release create"} {
				if strings.Contains(string(log), forbidden) {
					t.Errorf("failed probe must not reach `gh %s`:\n%s", forbidden, log)
				}
			}
		})

		// The probe's raw API path must carry the tag percent-encoded: a
		// student tag with `#` or `%` would otherwise truncate the URL, the
		// probe would miss the release `gh release view` just found, and the
		// fail-safe branch would keep that release forever.
		t.Run("ReleaseShellEncodesTagInImmutabilityProbe", func(t *testing.T) {
			tmp := t.TempDir()
			binDir := filepath.Join(tmp, "bin")
			if err := os.MkdirAll(binDir, 0o700); err != nil {
				t.Fatal(err)
			}
			ghLog := filepath.Join(tmp, "gh.log")
			fakeGH := []byte(`#!/bin/sh
printf '%s\n' "$*" >> "$GH_LOG"
case "$1 $2" in
  "api repos/example/classroom-assignment-student/releases/tags/submit/x%231%2525")
    echo false
    ;;
  "api "*)
    echo "HTTP 404" >&2; exit 1
    ;;
esac
exit 0
`)
			if err := os.WriteFile(filepath.Join(binDir, "gh"), fakeGH, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"result.json", "release-body.md"} {
				if err := os.WriteFile(filepath.Join(tmp, name), []byte("fixture"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			cmd := exec.Command("bash", "-c", releaseRun)
			cmd.Dir = tmp
			cmd.Env = append(os.Environ(),
				"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"GH_LOG="+ghLog,
				"GH_TOKEN=test-token",
				"GITHUB_REPOSITORY=example/classroom-assignment-student",
				"STAGED_RELEASE_BASENAMES=",
				"TAG=submit/x#1%25",
			)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("Release shell must exit 0 for a mutable release: %v\n%s", err, output)
			}
			if strings.Contains(string(output), "could not be checked") {
				t.Errorf("an encoded probe must answer, not fall to the unchecked branch:\n%s", output)
			}
			log, err := os.ReadFile(ghLog)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{
				"api repos/example/classroom-assignment-student/releases/tags/submit/x%231%2525 --jq .immutable",
				"release delete submit/x#1%25",
				"release create submit/x#1%25",
			} {
				if !strings.Contains(string(log), want) {
					t.Errorf("gh log missing %q:\n%s", want, log)
				}
			}
		})

		// A release object without an `immutable` field (GHES before immutable
		// releases) answers `null`: nothing can be burned there, so the step
		// refreshes as before rather than keeping the stale release.
		t.Run("ReleaseShellTreatsNullImmutableAsMutable", func(t *testing.T) {
			tmp := t.TempDir()
			binDir := filepath.Join(tmp, "bin")
			if err := os.MkdirAll(binDir, 0o700); err != nil {
				t.Fatal(err)
			}
			ghLog := filepath.Join(tmp, "gh.log")
			fakeGH := []byte(`#!/bin/sh
printf '%s\n' "$*" >> "$GH_LOG"
case "$1" in
  api) echo null ;;
esac
exit 0
`)
			if err := os.WriteFile(filepath.Join(binDir, "gh"), fakeGH, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"result.json", "release-body.md"} {
				if err := os.WriteFile(filepath.Join(tmp, name), []byte("fixture"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			cmd := exec.Command("bash", "-c", releaseRun)
			cmd.Dir = tmp
			cmd.Env = append(os.Environ(),
				"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"GH_LOG="+ghLog,
				"GH_TOKEN=test-token",
				"GITHUB_REPOSITORY=example/classroom-assignment-student",
				"STAGED_RELEASE_BASENAMES=",
				"TAG=submit/test",
			)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("Release shell must exit 0 when the probe answers null: %v\n%s", err, output)
			}
			if strings.Contains(string(output), "cannot be refreshed") || strings.Contains(string(output), "could not be checked") {
				t.Errorf("a null probe must refresh the release, not keep it:\n%s", output)
			}
			log, err := os.ReadFile(ghLog)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"release delete submit/test", "release create submit/test"} {
				if !strings.Contains(string(log), want) {
					t.Errorf("gh log missing %q:\n%s", want, log)
				}
			}
		})

		// Immutable-release tolerance (regrade failed live 2026-08-07): when the
		// delete is rejected AND the release still exists (immutable ruleset),
		// the step warns, skips the create, and exits 0 — grading already
		// posted its commit status, so record-keeping GitHub forbids must not
		// fail the job.
		t.Run("ReleaseShellToleratesImmutableRuleset", func(t *testing.T) {
			tmp := t.TempDir()
			binDir := filepath.Join(tmp, "bin")
			if err := os.MkdirAll(binDir, 0o700); err != nil {
				t.Fatal(err)
			}
			ghLog := filepath.Join(tmp, "gh.log")
			// view succeeds (release exists, before AND after), delete is
			// rejected the way an immutable-releases ruleset rejects it.
			fakeGH := []byte(`#!/bin/sh
printf '%s\n' "$*" >> "$GH_LOG"
case "$1 $2" in
  "release delete")
    echo "HTTP 422: Release is immutable (ruleset)" >&2
    exit 1
    ;;
esac
case "$1" in
  api) echo false; exit 0 ;;
esac
exit 0
`)
			if err := os.WriteFile(filepath.Join(binDir, "gh"), fakeGH, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"result.json", "release-body.md"} {
				if err := os.WriteFile(filepath.Join(tmp, name), []byte("fixture"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			cmd := exec.Command("bash", "-c", releaseRun)
			cmd.Dir = tmp
			cmd.Env = append(os.Environ(),
				"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"GH_LOG="+ghLog,
				"GH_TOKEN=test-token",
				"GITHUB_REPOSITORY=example/classroom-assignment-student",
				"STAGED_RELEASE_BASENAMES=",
				"TAG=submit/test",
			)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("Release shell must exit 0 when the delete is immutable-blocked: %v\n%s", err, output)
			}
			if !strings.Contains(string(output), "::warning::the release at $TAG is immutable") &&
				!strings.Contains(string(output), "::warning::the release at submit/test is immutable") {
				t.Errorf("Release shell output missing the immutable-release warning:\n%s", output)
			}
			log, err := os.ReadFile(ghLog)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(log), "release create") {
				t.Errorf("immutable-blocked path must skip `gh release create` (the old release stays):\n%s", log)
			}
		})

		// Race fallback: the delete fails but the release is GONE on re-check,
		// so the step proceeds to create instead of warning-and-skipping.
		t.Run("ReleaseShellCreatesWhenFailedDeleteLeftNoRelease", func(t *testing.T) {
			tmp := t.TempDir()
			binDir := filepath.Join(tmp, "bin")
			if err := os.MkdirAll(binDir, 0o700); err != nil {
				t.Fatal(err)
			}
			ghLog := filepath.Join(tmp, "gh.log")
			viewCount := filepath.Join(tmp, "view.count")
			// First view: exists. Delete: fails. Second view: gone (race).
			fakeGH := []byte(`#!/bin/sh
printf '%s\n' "$*" >> "$GH_LOG"
case "$1 $2" in
  "release view")
    if [ -f "$VIEW_COUNT" ]; then
      exit 1
    fi
    : > "$VIEW_COUNT"
    exit 0
    ;;
  "release delete")
    echo "HTTP 500: something transient" >&2
    exit 1
    ;;
esac
case "$1" in
  api) echo false; exit 0 ;;
esac
exit 0
`)
			if err := os.WriteFile(filepath.Join(binDir, "gh"), fakeGH, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"result.json", "release-body.md"} {
				if err := os.WriteFile(filepath.Join(tmp, name), []byte("fixture"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			cmd := exec.Command("bash", "-c", releaseRun)
			cmd.Dir = tmp
			cmd.Env = append(os.Environ(),
				"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"GH_LOG="+ghLog,
				"VIEW_COUNT="+viewCount,
				"GH_TOKEN=test-token",
				"GITHUB_REPOSITORY=example/classroom-assignment-student",
				"STAGED_RELEASE_BASENAMES=",
				"TAG=submit/test",
			)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("Release shell must create when the failed delete left no release: %v\n%s", err, output)
			}
			log, err := os.ReadFile(ghLog)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(log), "release create submit/test result.json") {
				t.Errorf("race path must fall through to `gh release create`:\n%s", log)
			}
		})
	}

	// Latest = most recent SUBMISSION EVENT (matching the collector and the
	// web views): every published submission claims the badge at creation.
	// A separate set-latest job used to flip the pointer after the fact and
	// billed a rounded-up runner-minute per submission for it (#1019); the
	// old commit-time comparator it once carried must stay gone too (it read
	// its own just-published release back as CURRENT, self-compared, and
	// never acted; dead code confirmed live on 2026-08-05).
	if strings.Contains(body, "--latest=false") {
		t.Errorf("release step must claim latest at creation, not defer it to a follow-up job")
	}
	if strings.Contains(body, "gh release edit") {
		t.Errorf("autograde-runner.yaml still edits the release after publishing (the set-latest job is gone)")
	}
	if strings.Contains(body, `commit.committer.date`) {
		t.Errorf("autograde-runner.yaml still carries the dead commit-time comparator (self-compares its own release; see 2026-08-05 finding)")
	}
}

// TestAutogradeRunnerSelfHostedSkipsToolchains pins the issue #369 fix (see
// the workflow's grade-step block comment for the why): every managed setup
// step must gate on `runner.environment != 'self-hosted'`, and the fragile
// label-string detection / `self-hosted` output must stay gone.
func TestAutogradeRunnerSelfHostedSkipsToolchains(t *testing.T) {
	files, err := skeletonFiles("main")
	if err != nil {
		t.Fatalf("skeletonFiles: %v", err)
	}
	body, ok := files[".github/workflows/autograde-runner.yaml"]
	if !ok {
		t.Fatal("autograde-runner.yaml missing from skeleton")
	}

	var doc map[string]any
	if err := yaml.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatalf("parse autograde-runner.yaml: %v", err)
	}

	// Detection must NOT be a setup-time label heuristic: a self-hosted
	// runner isn't guaranteed to carry the `self-hosted` label (registered
	// with --no-default-labels, or selected by a runner group / custom
	// label). Assert the fragile output and label-string detection are gone.
	if _, ok := nested(doc, "jobs", "setup", "outputs", "self-hosted"); ok {
		t.Error("setup.outputs.self-hosted must be removed: detection moved to runner.environment on the grade runner (issue #369)")
	}
	if strings.Contains(body, `"self-hosted" in runs_on_labels`) {
		t.Error("inline label-string self-hosted detection must be removed in favor of runner.environment (misses --no-default-labels / runner-group targeting)")
	}

	const guard = "runner.environment != 'self-hosted'"
	grade, ok := nested(doc, "jobs", "grade")
	if !ok {
		t.Fatal("grade job missing")
	}
	managed := 0
	for _, step := range workflowSteps(grade) {
		uses, _ := step["uses"].(string)
		run, _ := step["run"].(string)
		isSetupAction := strings.HasPrefix(uses, "actions/setup-") ||
			strings.HasPrefix(uses, "dtolnay/rust-toolchain")
		isApt := strings.Contains(run, "apt-get install")
		if !isSetupAction && !isApt {
			continue
		}
		managed++
		cond, _ := step["if"].(string)
		if !strings.Contains(cond, guard) {
			label := uses
			if label == "" {
				label = "apt-install"
			}
			t.Errorf("grade managed setup step %q if: %q is missing the self-hosted skip guard %q (issue #369)", label, cond, guard)
		}
	}
	// python/node/java/go/rust/apt — regression guard against a step that
	// stops being recognized (and thus silently skips the guard check).
	if managed != 6 {
		t.Errorf("recognized %d managed setup steps in grade, want 6 (python/node/java/go/rust/apt)", managed)
	}
}

// releaseShell returns the `run:` script of the step that publishes the
// submission release.
func releaseShell(t *testing.T) string {
	t.Helper()
	files, err := skeletonFiles("main")
	if err != nil {
		t.Fatalf("skeletonFiles: %v", err)
	}
	body, ok := files[".github/workflows/autograde-runner.yaml"]
	if !ok {
		t.Fatal("autograde-runner.yaml missing from skeleton")
	}

	var doc map[string]any
	if err := yaml.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatalf("parse autograde-runner.yaml: %v", err)
	}
	grade, ok := nested(doc, "jobs", "grade")
	if !ok {
		t.Fatal("autograde-runner.yaml grade job missing")
	}
	for _, step := range workflowSteps(grade) {
		run, _ := step["run"].(string)
		if strings.Contains(run, `gh release create "$TAG" result.json`) {
			return run
		}
	}
	t.Fatal("autograde-runner.yaml Release shell missing")
	return ""
}

// runReleaseShell runs the publish step under bash with one staged asset and
// a fake gh that logs its invocations.
func runReleaseShell(t *testing.T, releaseRun, name string, contents []byte) (output, ghLog, stagedPath string) {
	t.Helper()
	tmp := t.TempDir()
	binDir := filepath.Join(tmp, "bin")
	if err := os.MkdirAll(binDir, 0o700); err != nil {
		t.Fatal(err)
	}
	ghLogPath := filepath.Join(tmp, "gh.log")
	fakeGH := []byte("#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$GH_LOG\"\ncase \"$1\" in api) echo false ;; esac\n")
	if err := os.WriteFile(filepath.Join(binDir, "gh"), fakeGH, 0o700); err != nil {
		t.Fatal(err)
	}

	runnerTemp := filepath.Join(tmp, "runner")
	assetsDir := filepath.Join(runnerTemp, "classroom50-release-assets")
	if err := os.MkdirAll(assetsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	stagedPath = filepath.Join(assetsDir, name)
	if err := os.WriteFile(stagedPath, contents, 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", "-c", releaseRun)
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(),
		"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GH_LOG="+ghLogPath,
		"GITHUB_REPOSITORY=example/classroom-assignment-student",
		"STAGED_RELEASE_BASENAMES="+name,
		"STAGED_RELEASE_DIR="+assetsDir,
		"RUNNER_TEMP="+runnerTemp,
		"TAG=submit/test",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Release shell: %v\n%s", err, out)
	}
	log, err := os.ReadFile(ghLogPath)
	if err != nil {
		t.Fatal(err)
	}
	return string(out), string(log), stagedPath
}

func TestSkeletonFiles_AutogradeRunnerSkipsReservedReleaseAssetBasenamesCaseInsensitive(t *testing.T) {
	releaseRun := releaseShell(t)

	for _, name := range []string{
		"result.json", "RESULT.JSON", "ReSuLt.JsOn",
		"release-body.md", "RELEASE-BODY.MD", "Release-Body.Md",
	} {
		t.Run(name, func(t *testing.T) {
			output, log, stagedPath := runReleaseShell(t, releaseRun, name, []byte("tampered"))
			if strings.Contains(log, stagedPath) {
				t.Errorf("reserved staged asset reached gh release create:\n%s", log)
			}
			if !strings.Contains(log, "release create submit/test result.json") {
				t.Errorf("core result.json release create did not run:\n%s", log)
			}
			wantWarning := "::warning::release_assets: reserved staged basename " + name + " (skipped)"
			if !strings.Contains(output, wantWarning) {
				t.Errorf("Release shell output missing %q:\n%s", wantWarning, output)
			}
		})
	}
}

// An empty asset makes gh drop the whole release, result.json included (#1130).
func TestSkeletonFiles_AutogradeRunnerSkipsEmptyReleaseAssets(t *testing.T) {
	releaseRun := releaseShell(t)

	output, log, stagedPath := runReleaseShell(t, releaseRun, "test.txt", nil)
	if strings.Contains(log, stagedPath) {
		t.Errorf("empty staged asset reached gh release create:\n%s", log)
	}
	if !strings.Contains(log, "release create submit/test result.json") {
		t.Errorf("core result.json release create did not run:\n%s", log)
	}
	wantWarning := "::warning::release_assets: staged test.txt is empty (skipped)"
	if !strings.Contains(output, wantWarning) {
		t.Errorf("Release shell output missing %q:\n%s", wantWarning, output)
	}

	_, log, stagedPath = runReleaseShell(t, releaseRun, "test.txt", []byte("ok"))
	if !strings.Contains(log, stagedPath) {
		t.Errorf("non-empty staged asset did not reach gh release create:\n%s", log)
	}
}

// TestRegexParity_GoVsInlinePython enforces that the regex/allow-list
// constants duplicated between cli/gh-teacher/internal/assignment/runtime.go
// and the inline Python validator in autograde-runner.yaml stay in lockstep.
// Drift would let the CLI write a value the runtime workflow rejects
// (or vice versa), surfacing only on the next student submission.
func TestRegexParity_GoVsInlinePython(t *testing.T) {
	files, err := skeletonFiles("main")
	if err != nil {
		t.Fatalf("skeletonFiles: %v", err)
	}
	runner, ok := files[".github/workflows/autograde-runner.yaml"]
	if !ok {
		t.Fatalf("autograde-runner.yaml missing from skeleton")
	}

	// For each Go-side pattern, assert the inline-Python source
	// contains the same regex literal. The literal is the contract;
	// any reformat of the underlying validator that drops a regex
	// would fail this check.
	type pair struct {
		name      string
		goPattern string
	}
	pairs := []pair{
		{"assignment.LanguageVersionPattern", assignment.LanguageVersionPattern.String()},
		{"assignment.AptPackagePattern", assignment.AptPackagePattern.String()},
		{"assignment.ContainerImagePattern", assignment.ContainerImagePattern.String()},
		{"assignment.ContainerUserPattern", assignment.ContainerUserPattern.String()},
		{"assignment.RunsOnLabelPattern", assignment.RunsOnLabelPattern.String()},
	}
	for _, p := range pairs {
		if !strings.Contains(runner, p.goPattern) {
			t.Errorf("inline Python validator missing regex literal mirrored from %s: %q", p.name, p.goPattern)
		}
	}
}

// TestCollectScoresCommitPrefix pins the third leg of the [Classroom 50]
// commit-prefix mirror: the collect-scores workflow's `git commit -m`
// literal. The Go const (contract.CommitPrefix, pinned by contract_test.go)
// and the web COMMIT_PREFIX (pinned by web/src/util/commit.test.ts) are the
// other two; this file is an embedded YAML copy with no compile-time link,
// so a reworded prefix here would otherwise drift silently while CI stays
// green. Asserts the committed message starts with the shared prefix.
func TestCollectScoresCommitPrefix(t *testing.T) {
	files, err := skeletonFiles("main")
	if err != nil {
		t.Fatalf("skeletonFiles: %v", err)
	}
	body, ok := files[".github/workflows/collect-scores.yaml"]
	if !ok {
		t.Fatal("collect-scores.yaml missing from skeleton")
	}
	want := `commit -m "` + contract.CommitPrefix + " "
	if !strings.Contains(body, want) {
		t.Errorf("collect-scores.yaml commit message does not start with the shared prefix %q; the [Classroom 50] mirror has drifted from contract.CommitPrefix:\n%s", contract.CommitPrefix, body)
	}
}

// TestFeedbackPRParity_GoVsPython pins the Go<->Python halves of the
// accept-time Feedback PR contract (issue #228). Both `gh student accept` /
// the web GUI (creating the PR) and ensure_feedback_pr.py (adopting it and, on
// the fallback create path, authoring it) must produce the same title, mode
// labels, and body — the runner discovers the PR by base+head only and adopts
// it without editing, so a drifted body would show teachers two different
// bodies and drifted labels two label sets. No compile-time link exists; this
// test is the enforcement.
func TestFeedbackPRParity_GoVsPython(t *testing.T) {
	files, err := skeletonFiles("main")
	if err != nil {
		t.Fatalf("skeletonFiles: %v", err)
	}
	script, ok := files[".github/scripts/ensure_feedback_pr.py"]
	if !ok {
		t.Fatal("ensure_feedback_pr.py missing from skeleton")
	}

	// Title: python passes it as `"--title", "Feedback"`.
	wantTitle := fmt.Sprintf("%q", contract.FeedbackPRTitle)
	if !strings.Contains(script, wantTitle) {
		t.Errorf("ensure_feedback_pr.py does not carry the shared PR title %s (drift vs contract.FeedbackPRTitle)", wantTitle)
	}

	// Labels: python's _LABELS maps mode -> ("<label>", "<color>").
	for _, mode := range []string{contract.ModeIndividual, contract.ModeGroup} {
		name, color := contract.FeedbackLabelForMode(mode)
		want := fmt.Sprintf("(%q, %q)", name, color)
		if !strings.Contains(script, want) {
			t.Errorf("ensure_feedback_pr.py _LABELS is missing %s for mode %q (label/color drift vs contract.FeedbackLabelForMode)", want, mode)
		}
	}

	// Body: contract.FeedbackPRBody is asserted BYTE-for-byte against
	// testdata/feedback_pr_body.golden by its own package
	// (cli/shared/contract), and the same golden is asserted by python
	// (skeleton_tests/test_ensure_feedback_pr.py) and TypeScript
	// (web/src/domain/assignments/feedbackPr.test.ts). What only THIS test can
	// do is read the embedded python source, so it checks that the golden still
	// tracks that source — regenerating it from a drifted Go copy can't pass
	// silently. Python only renders the autograded body: the runner refuses
	// no_autograder assignments at setup.
	body := contract.FeedbackPRBody("HEAD_BRANCH", "RELEASE_URL", true)
	const opening = ":wave:! Classroom 50 opened this pull request as a place for your "
	if !strings.Contains(body, opening) {
		t.Fatalf("contract.FeedbackPRBody lost the opening sentence %q", opening)
	}
	if !strings.Contains(script, opening) {
		t.Errorf("ensure_feedback_pr.py pr_body is missing the opening sentence mirrored in contract.FeedbackPRBody — the PR body has drifted between Go and Python")
	}
	// The built-in body must embed the release-URL placeholder wherever Python
	// interpolates release_url, so the latest-submission link stays part of the
	// canonical body both accept clients render.
	if !strings.Contains(body, "RELEASE_URL") {
		t.Error("contract.FeedbackPRBody does not embed the release URL placeholder; the built-in Feedback PR body must carry the latest-submission link")
	}
}

// TestStaffPermsParity_GoVsInlinePython pins the Go->Python leg of the
// staff-team repo-permission mirror. configrepo.StaffTeamRepoPermissions (the
// student-assignment-repo axis) is the source of truth; collect_scores.py
// hand-mirrors it as STAFF_TEAM_PERMISSIONS with no compile-time link, so a
// role added on only one side would otherwise pass CI while the collector
// silently grants the wrong set. Head-TA and TA both map to `push`; the
// teacher role is absent (owners get repo access via ownership). Note this
// axis is SEPARATE from configrepo.ConfigRepoPermission (config-repo write),
// which the collector does not manage. Assert every Go entry appears verbatim
// as a Python dict literal in the embedded script.
func TestStaffPermsParity_GoVsInlinePython(t *testing.T) {
	files, err := skeletonFiles("main")
	if err != nil {
		t.Fatalf("skeletonFiles: %v", err)
	}
	script, ok := files[".github/scripts/collect_scores.py"]
	if !ok {
		t.Fatal("collect_scores.py missing from skeleton")
	}
	if len(configrepo.StaffTeamRepoPermissions) == 0 {
		t.Fatal("configrepo.StaffTeamRepoPermissions is empty; the parity check would be vacuous")
	}
	for role, perm := range configrepo.StaffTeamRepoPermissions {
		// The Python literal is `"ta": "push"` (double-quoted, per the mirror
		// in collect_scores.py). A Go-side role/perm change that isn't mirrored
		// drops its literal from the script and fails here.
		want := fmt.Sprintf("%q: %q", string(role), perm)
		if !strings.Contains(script, want) {
			t.Errorf("collect_scores.py STAFF_TEAM_PERMISSIONS is missing the entry mirrored from configrepo.StaffTeamRepoPermissions: %s — the Go<->Python permission map has drifted", want)
		}
	}
}

// nested walks doc by key path; returns (value, true) on hit and
// assert on parsed YAML structure without nesting type-assertions.
func nested(doc any, keys ...string) (any, bool) {
	cur := doc
	for _, k := range keys {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		v, present := m[k]
		if !present {
			return nil, false
		}
		cur = v
	}
	return cur, true
}

func sortedMapKeys(value any) []string {
	values, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func workflowSteps(job any) []map[string]any {
	jobMap, ok := job.(map[string]any)
	if !ok {
		return nil
	}
	rawSteps, ok := jobMap["steps"].([]any)
	if !ok {
		return nil
	}
	steps := make([]map[string]any, 0, len(rawSteps))
	for _, raw := range rawSteps {
		if step, ok := raw.(map[string]any); ok {
			steps = append(steps, step)
		}
	}
	return steps
}

func workflowStepByID(job any, id string) (map[string]any, bool) {
	for _, step := range workflowSteps(job) {
		if step["id"] == id {
			return step, true
		}
	}
	return nil, false
}

func workflowStepsByUsesPrefix(job any, prefix string) []map[string]any {
	var matches []map[string]any
	foldedPrefix := strings.ToLower(prefix)
	for _, step := range workflowSteps(job) {
		uses, _ := step["uses"].(string)
		if strings.HasPrefix(strings.ToLower(uses), foldedPrefix) {
			matches = append(matches, step)
		}
	}
	return matches
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// TestRateLimitMarkersParity_GoVsInlinePython pins the rate-limit body markers
// across the Go classifier and all three embedded Python scripts.
//
// ghutil.IsRateLimited is canonical; the scripts hand-mirror its marker set with
// no compile-time link, plus one deliberate extra ("rate limit exceeded", a
// fallback for a response whose headers a proxy stripped). Drift is silent and
// expensive in one direction: a marker matched in Go but missing in Python reads
// a throttle as an under-scoped token and tells the operator to rotate a healthy
// service token.
//
// Both sides are read from SOURCE and compared as exact sets, so the test fails
// whichever side moves — undocumented supersets included. Two guards keep that
// honest: the scrape is scoped to IsRateLimited's own body, and it fails closed
// when the function tests the message in a way the scrape cannot read (a named
// constant, another predicate, a regexp). Without them a widened Go classifier
// would slip through silently, which is the expensive direction.
func TestRateLimitMarkersParity_GoVsInlinePython(t *testing.T) {
	goWant := []string{"abuse", "secondary rate limit"}
	// The documented Python-only extra; see collect_scores.py.
	pythonWant := []string{"abuse", "rate limit exceeded", "secondary rate limit"}

	sortedSet := func(items []string) []string {
		return slices.Compact(slices.Sorted(slices.Values(items)))
	}

	// Go leg: the literals ghutil.IsRateLimited matches against the response
	// message, read from the function body so an unrelated `msg` elsewhere in
	// the file can't pollute the set.
	goSrc, err := os.ReadFile(filepath.Join("..", "shared", "ghutil", "ghutil.go"))
	if err != nil {
		t.Fatalf("read ghutil.go: %v", err)
	}
	bodyRE := regexp.MustCompile(`(?s)\nfunc IsRateLimited\(err error\) bool \{(.*?)\n\}`)
	bodyMatch := bodyRE.FindStringSubmatch(string(goSrc))
	if bodyMatch == nil {
		t.Fatalf("could not locate func IsRateLimited in ghutil.go — this test can no longer read the canonical marker set")
	}
	goBody := bodyMatch[1]

	goMarkerRE := regexp.MustCompile(`strings\.Contains\(msg, "([^"]+)"\)`)
	var goGot []string
	for _, m := range goMarkerRE.FindAllStringSubmatch(goBody, -1) {
		goGot = append(goGot, m[1])
	}
	if got := sortedSet(goGot); !reflect.DeepEqual(got, goWant) {
		t.Errorf("ghutil.IsRateLimited body markers = %q, want %q — the Go classifier changed; mirror the change into all three Python scripts' RATE_LIMIT_BODY_MARKERS and update this test's expected sets", got, goWant)
	}

	// Fail closed on a marker the scrape above CANNOT read. Counting every
	// message test in the body and requiring each to be a quoted literal is what
	// makes a new marker loud: expressed as a named constant, or matched with a
	// different predicate, it would otherwise widen Go's classification while
	// this test kept passing and Python silently kept reading that throttle as an
	// under-scoped token.
	msgTestRE := regexp.MustCompile(`strings\.(Contains|HasPrefix|HasSuffix|EqualFold|Index)\(msg,`)
	if n := len(msgTestRE.FindAllString(goBody, -1)); n != len(goGot) {
		t.Errorf("ghutil.IsRateLimited tests the response message %d time(s) but only %d are readable string literals — a marker added via a named constant or a non-Contains predicate is invisible to this parity check; express it as a literal, or teach this test to read it", n, len(goGot))
	}
	if regexp.MustCompile(`\bregexp\.|\bMatchString\(`).MatchString(goBody) {
		t.Error("ghutil.IsRateLimited now matches the message with a regexp — this parity check reads literals only and can no longer see the marker set")
	}

	// Behavioral leg: ask the real classifier, so the scraped literals are the
	// ones that actually decide the verdict.
	rateLimitErr := func(msg string) error {
		return &api.HTTPError{
			StatusCode: http.StatusForbidden,
			Headers:    http.Header{},
			Message:    msg,
		}
	}
	for _, marker := range goWant {
		// Embedded in a realistic body, and upper-cased: IsRateLimited lowercases
		// the message before matching, so this also pins that it stays
		// case-insensitive.
		body := "You have exceeded a " + strings.ToUpper(marker) + " for this endpoint"
		if !ghutil.IsRateLimited(rateLimitErr(body)) {
			t.Errorf("ghutil.IsRateLimited did not match %q in the response body, but the scraped literals still claim it does — the classifier and its markers have diverged", marker)
		}
	}
	// The negative case, so the assertion above can't pass by matching anything:
	// a plain permission denial must NOT read as a throttle.
	if ghutil.IsRateLimited(rateLimitErr("Resource not accessible by personal access token")) {
		t.Error("ghutil.IsRateLimited matched a permission-denial body; the marker set has widened to catch real 403s")
	}
	// A marker Python carries and Go deliberately does not. If Go ever starts
	// matching it, the documented divergence is gone and every script's comment
	// (plus pythonWant below) is stale.
	if ghutil.IsRateLimited(rateLimitErr("API rate limit exceeded for user")) {
		t.Error("ghutil.IsRateLimited now matches \"rate limit exceeded\" — that is no longer a Python-only extra; drop it from pythonWant and from the scripts' comments")
	}

	// Python leg: the RATE_LIMIT_BODY_MARKERS tuple in each embedded script,
	// compared exactly — a missing marker misreads a throttle as a scope
	// problem, and an undocumented extra widens classification silently.
	files, err := skeletonFiles("main")
	if err != nil {
		t.Fatalf("skeletonFiles: %v", err)
	}
	tupleRE := regexp.MustCompile(`(?s)RATE_LIMIT_BODY_MARKERS = \(([^)]*)\)`)
	quoteRE := regexp.MustCompile(`"([^"]+)"`)
	for _, name := range []string{"collect_scores.py", "regrade_repos.py", "probe_token.py"} {
		path := ".github/scripts/" + name
		script, ok := files[path]
		if !ok {
			t.Fatalf("%s missing from skeleton", path)
		}
		tuple := tupleRE.FindStringSubmatch(script)
		if tuple == nil {
			t.Errorf("%s no longer defines RATE_LIMIT_BODY_MARKERS — the Go<->Python rate-limit mirror has been dropped", name)
			continue
		}
		var pyGot []string
		for _, m := range quoteRE.FindAllStringSubmatch(tuple[1], -1) {
			pyGot = append(pyGot, m[1])
		}
		if got := sortedSet(pyGot); !reflect.DeepEqual(got, pythonWant) {
			t.Errorf("%s RATE_LIMIT_BODY_MARKERS = %q, want %q (ghutil.IsRateLimited's markers plus the documented \"rate limit exceeded\" extra) — a missing marker reports a throttled response as an under-scoped token; an undocumented extra must be justified here and in collect_scores.py's comment", name, got, pythonWant)
		}
	}
}

// TestStaffRolesParity_GoVsPythonVsWeb pins the STAFF_ROLES tuple the two
// embedded scripts hand-mirror, and the web's STAFF_ROLES literal, to
// contract.StaffRoles in value AND order. A role added to one side but not the
// others would leave that side's staff team unread by the grant pass or unshown
// on the roster, silently.
func TestStaffRolesParity_GoVsPythonVsWeb(t *testing.T) {
	var goRoles []string
	for _, role := range contract.StaffRoles {
		goRoles = append(goRoles, string(role))
	}

	quoteRE := regexp.MustCompile(`"([^"]+)"`)
	readRoles := func(src, name string, declRE *regexp.Regexp) []string {
		m := declRE.FindStringSubmatch(src)
		if m == nil {
			t.Fatalf("%s no longer declares STAFF_ROLES where this parity check reads it", name)
		}
		var got []string
		for _, q := range quoteRE.FindAllStringSubmatch(m[1], -1) {
			got = append(got, q[1])
		}
		return got
	}

	files, err := skeletonFiles("main")
	if err != nil {
		t.Fatalf("skeletonFiles: %v", err)
	}
	pyRE := regexp.MustCompile(`(?m)^STAFF_ROLES = \(([^)]*)\)`)
	for _, name := range []string{"collect_scores.py", "probe_token.py"} {
		script, ok := files[".github/scripts/"+name]
		if !ok {
			t.Fatalf("%s missing from skeleton", name)
		}
		if got := readRoles(script, name, pyRE); !reflect.DeepEqual(got, goRoles) {
			t.Errorf("%s STAFF_ROLES = %q, want contract.StaffRoles %q (value and order)", name, got, goRoles)
		}
	}

	webSrc, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "types", "classroom.ts"))
	if err != nil {
		t.Fatalf("read web classroom.ts: %v", err)
	}
	webRE := regexp.MustCompile(`export const STAFF_ROLES: readonly StaffRole\[\] = \[([^\]]*)\]`)
	if got := readRoles(string(webSrc), "web/src/types/classroom.ts", webRE); !reflect.DeepEqual(got, goRoles) {
		t.Errorf("web STAFF_ROLES = %q, want contract.StaffRoles %q (value and order)", got, goRoles)
	}
}

// TestStaffTeamSlugParity_GoVsPython pins the derived staff team slug shape
// `classroom50-<short>-<role>` in both scripts to contract.StaffTeamSlug. The
// scripts are standalone, so each spells the f-string itself; a drift here
// means the grant pass and the probe look up a team that does not exist and
// read "no TAs".
func TestStaffTeamSlugParity_GoVsPython(t *testing.T) {
	want := contract.StaffTeamSlug("cs", contract.RoleTA)
	if want != "classroom50-cs-ta" {
		t.Fatalf("contract.StaffTeamSlug shape changed to %q; update the Python scripts and this test together", want)
	}
	files, err := skeletonFiles("main")
	if err != nil {
		t.Fatalf("skeletonFiles: %v", err)
	}
	// Either spelling of the prefix, then `-{classroom_short}-{role}`.
	slugRE := regexp.MustCompile(`f"(?:classroom50|\{CONFIG_REPO\})-\{classroom_short\}-\{role\}"`)
	for _, name := range []string{"collect_scores.py", "probe_token.py"} {
		script, ok := files[".github/scripts/"+name]
		if !ok {
			t.Fatalf("%s missing from skeleton", name)
		}
		if !slugRE.MatchString(script) {
			t.Errorf("%s no longer derives the staff team slug as classroom50-<short>-<role>; keep it byte-equal to contract.StaffTeamSlug", name)
		}
	}
}
