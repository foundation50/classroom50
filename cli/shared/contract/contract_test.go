package contract

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// updateGolden regenerates testdata/feedback_pr_body.golden from the canonical
// feedbackPrBody.md when set (`go test ./contract -run TestFeedbackPRBody
// -update`). The golden is the .md rendered with the HEAD_BRANCH/RELEASE_URL
// tokens left literal and only BASE_BRANCH resolved, so the Go/TS/Python verify
// tests can each assert their render equals it.
var updateGolden = flag.Bool("update", false, "regenerate the feedback PR body golden from feedbackPrBody.md")

// TestContractLiterals is a change-detector pinning each cross-binary constant
// to its exact wire value. These must stay byte-identical to the Python scripts
// (runner.py, collect_scores.py, materialize_tests.py) and the JSON Schemas
// under schemas/, which assert their own copies. With no compile-time link
// across languages, an accidental edit here (a typo, a unilateral v1->v2 bump)
// would compile and pass every other Go test while silently breaking
// outcome-equivalence with the GUI, the Python autograde/collect pipeline, and
// already-bootstrapped repos. On a genuine change, update this test AND every
// cross-language copy in lockstep.
func TestContractLiterals(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"ConfigRepoName", ConfigRepoName, "classroom50"},
		{"AssignmentsSchemaV1", AssignmentsSchemaV1, "classroom50/assignments/v1"},
		{"TeamSchemaV1", TeamSchemaV1, "classroom50/team/v1"},
		// InviteTeamPrefix + InviteHashHexLen are mirrored, with NO compile-time
		// link, in the web writer (web/src/util/inviteTeam.ts
		// INVITE_TEAM_PREFIX / INVITE_HASH_HEX_LEN, pinned there by
		// inviteTeam.test.ts). Update every copy in lockstep on change.
		{"InviteTeamPrefix", InviteTeamPrefix, "invite-"},
		// InviteSchemaV1 is mirrored, with NO compile-time link, in
		// schemas/invite-v1.schema.json (`schema` const) and the web writer
		// (INVITE_DESCRIPTION_SCHEMA). Both the web and `gh teacher roster
		// invite` write records carrying this sentinel, and each reader rejects a
		// record whose sentinel differs — so a one-sided bump would make one
		// writer's invites invisible to the other's reconcile.
		{"InviteSchemaV1", InviteSchemaV1, "classroom50/invite/v1"},
		// InviteProvisionalDescription is mirrored, with NO compile-time link, in
		// the web writer (web/src/github-core/mutations/inviteTeams.ts
		// PROVISIONAL_DESCRIPTION).
		// Both tools create invite teams with it and each reconcile skips a team
		// carrying it, so a one-sided edit would make one tool's half-created
		// teams look like reapable junk to the other.
		{"InviteProvisionalDescription", InviteProvisionalDescription, "classroom50: preparing invite"},
		{"DefaultAutograderName", DefaultAutograderName, "default"},
		{"ModeIndividual", ModeIndividual, "individual"},
		{"ModeGroup", ModeGroup, "group"},
		// ModeTeam + TeamFormation values are mirrored, with NO compile-time
		// link, in the assignments-v1 schema enums, the web ASSIGNMENT_MODES /
		// TEAM_FORMATIONS, and the Python collector's accepted-mode set. Update
		// every copy in lockstep.
		{"ModeTeam", ModeTeam, "team"},
		{"TeamFormationTeacher", TeamFormationTeacher, "teacher"},
		{"TeamFormationStudent", TeamFormationStudent, "student"},
		// GroupTeamPrefix / GroupTeamPattern are mirrored, with NO compile-time
		// link, in web/src/util/teamSlug.ts and collect_scores.py. The prefix
		// must stay inside the `classroom50-` namespace — the web delete guard
		// (isDeletableClassroomTeamRef) trusts exactly that namespace.
		{"GroupTeamPrefix", GroupTeamPrefix, "classroom50-group-"},
		{"GroupTeamPattern", GroupTeamPattern, `^classroom50-group-[0-9a-f]{16}-[1-9][0-9]*$`},
		// GroupSchemaV1 is mirrored, with NO compile-time link, in
		// schemas/group-team-v1.schema.json and the web reader. The record is
		// what makes a group team attributable after assignments.json is gone,
		// so a one-sided bump would strand every existing team at cleanup.
		{"GroupSchemaV1", GroupSchemaV1, "classroom50/group/v1"},
		// TeamsSchemaV1 / TeamsFilename are mirrored, with NO compile-time
		// link, in schemas/teams-v1.schema.json and the web GUI.
		{"TeamsSchemaV1", TeamsSchemaV1, "classroom50/teams/v1"},
		{"TeamsFilename", TeamsFilename, "teams.json"},
		{"GroupRepoSegment", GroupRepoSegment, "group-"},
		// SubmissionMode values are mirrored, with NO compile-time link, in the
		// assignments-v1 schema enum (parity-pinned by
		// TestSubmissionModeEnumParity in gh-teacher), the web SUBMISSION_MODES,
		// and the runner's inline validator. Update every copy in lockstep.
		{"SubmissionModeEveryPush", SubmissionModeEveryPush, "every-push"},
		{"SubmissionModeTag", SubmissionModeTag, "tag"},
		// RepoVisibility values are mirrored, with NO compile-time link, in the
		// assignments-v1 schema enum (parity-pinned by
		// TestRepoVisibilityEnumParity in gh-teacher) and the web
		// REPO_VISIBILITIES. Update every copy in lockstep.
		{"RepoVisibilityPrivate", RepoVisibilityPrivate, "private"},
		{"RepoVisibilityPublic", RepoVisibilityPublic, "public"},
		// SubmitTagPrefix is mirrored, with NO compile-time link, in runner.py /
		// collect_scores.py / regrade_repos.py (SUBMIT_TAG_PREFIX), the
		// autograde-runner.yaml tag step, and the web SUBMISSION_TAG_PREFIX
		// (releaseRunReads.ts). Update every copy in lockstep on change.
		{"SubmitTagPrefix", SubmitTagPrefix, "submit/"},
		// AutogradeReleaseAuthor is GitHub's login for GITHUB_TOKEN, mirrored with
		// NO compile-time link in collect_scores.py and the web (releaseRunReads.ts).
		{"AutogradeReleaseAuthor", AutogradeReleaseAuthor, "github-actions[bot]"},
		{"ResultFilename", ResultFilename, "result.json"},
		{"ReleaseBodyFilename", ReleaseBodyFilename, "release-body.md"},
		// ResultSchemaV1 is mirrored, with NO compile-time link, in runner.py and
		// collect_scores.py (RESULT_SCHEMA_V1). Update every copy in lockstep.
		{"ResultSchemaV1", ResultSchemaV1, "classroom50/result/v1"},
		// RosterFilename is mirrored, with NO compile-time link, in the web GUI
		// (web/src/util/configRepoPaths.ts) and the Python collect-scores
		// script (collect_scores.py). Update every copy in lockstep on change.
		{"RosterFilename", RosterFilename, "roster.csv"},
		// The other per-classroom config-repo filenames, mirrored in the same
		// web module. Update every copy in lockstep on change.
		{"AssignmentsFilename", AssignmentsFilename, "assignments.json"},
		{"ClassroomFilename", ClassroomFilename, "classroom.json"},
		{"ScoresFilename", ScoresFilename, "scores.json"},
		// GroupMembershipNoteUnreadable is mirrored, with NO compile-time link,
		// in the web GUI (groupMembershipCsv.ts). Update both in lockstep.
		{"GroupMembershipNoteUnreadable", GroupMembershipNoteUnreadable, "membership could not be read"},
		// ServiceTokenSecretName / ServiceTokenExpiresAtVar / ServiceTokenNameVar
		// are mirrored, with NO compile-time link, in the collect-scores /
		// regrade workflow YAML, the gh-teacher servicetoken package
		// (SecretName), and the web GUI
		// (web/src/github-core/queries/releaseRunReads.ts). Update every copy in
		// lockstep on change.
		{"ServiceTokenSecretName", ServiceTokenSecretName, "CLASSROOM50_SERVICE_TOKEN"},
		{
			"ServiceTokenExpiresAtVar",
			ServiceTokenExpiresAtVar,
			"CLASSROOM50_SERVICE_TOKEN_EXPIRES_AT",
		},
		{
			"ServiceTokenNameVar",
			ServiceTokenNameVar,
			"CLASSROOM50_SERVICE_TOKEN_NAME",
		},
		// SecretPattern / SecretPatternDescription are mirrored, with NO
		// compile-time link, in: cli/gh-teacher/skeleton/dotgithub/scripts/runner.py
		// (re.fullmatch r"[a-z0-9]{4,64}"), autograde-runner.yaml (_SECRET),
		// publish-pages.yaml (dest_prefix, both steps' shared helper),
		// schemas/classroom-v1.schema.json, schemas/repo-config-v1.schema.json,
		// and the web GUI validator. Update every copy in lockstep on change.
		{"SecretPattern", SecretPattern, "^[a-z0-9]{4,64}$"},
		{"SecretPatternDescription", SecretPatternDescription, "4-64 lowercase letters or digits ([a-z0-9])"},
		// PagesBaseURLPattern / PagesBaseURLPatternDescription are mirrored,
		// with NO compile-time link, in schemas/classroom-v1.schema.json,
		// schemas/classroom-team-v1.schema.json, and the web GUI
		// (web/src/util/pagesBaseUrl.ts). Update every copy in lockstep on
		// change.
		{"PagesBaseURLPattern", PagesBaseURLPattern, `^https://[^\s?#]{1,110}$`},
		{"PagesBaseURLPatternDescription", PagesBaseURLPatternDescription, "an https:// base URL with no whitespace, query, or fragment (at most 118 chars)"},
		// CommitPrefix is mirrored, with NO compile-time link, in the web GUI
		// (web/src/util/commit.ts COMMIT_PREFIX) and
		// cli/gh-teacher/skeleton/dotgithub/workflows/collect-scores.yaml.
		// Update every copy in lockstep on change.
		{"CommitPrefix", CommitPrefix, "[Classroom 50]"},
		// FeedbackBaseBranch / FeedbackPRTitle are mirrored, with NO
		// compile-time link, in ensure_feedback_pr.py (BASE_BRANCH, --title) and
		// the web GUI (web/src/domain/assignments/feedbackPr.ts). The branch
		// name is also baked into already-deployed org rulesets
		// (classroom50-feedback-base-lock) — changing it strands them.
		{"FeedbackBaseBranch", FeedbackBaseBranch, "feedback"},
		{"FeedbackPRTitle", FeedbackPRTitle, "Feedback"},
		// MetadataPath is mirrored, with NO compile-time link, in runner.py
		// (ACCEPT_MARKER_PATH), the web GUI, and
		// schemas/repo-config-v1.schema.json. It anchors the Feedback-PR
		// baseline, so a drift silently breaks base-SHA resolution across
		// tools. Update every copy in lockstep on change.
		{"MetadataPath", MetadataPath, ".classroom50.yaml"},
		// GitHubAPIVersion is mirrored, with NO compile-time link, in the web
		// GUI (web/src/github-core/client.ts GITHUB_API_VERSION) and the
		// skeleton scripts. GitHub answers a version it does not support with
		// HTTP 400, so a typo here fails every request both CLIs make.
		{"GitHubAPIVersion", GitHubAPIVersion, "2026-03-10"},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s = %q, want %q (cross-binary contract drift — update every language copy in lockstep)", tc.name, tc.got, tc.want)
		}
	}
}

// TestInviteHashHexLen pins the numeric half of the invite-team slug shape (the
// string table above can't carry an int). Mirrored, with NO compile-time link,
// in web/src/util/inviteTeam.ts INVITE_HASH_HEX_LEN. Load-bearing for the CLI's
// teardown sweep: the full `invite-<16 hex>` shape is what keeps a human team
// named "Invite Only" (slug `invite-only`) from being swept.
func TestInviteHashHexLen(t *testing.T) {
	if InviteHashHexLen != 16 {
		t.Errorf("InviteHashHexLen = %d, want 16", InviteHashHexLen)
	}
}

// TestInviteTeamGCMinAge pins the age a member-less invite team must reach
// before either writer's reconcile may reap it. Mirrored, with NO compile-time
// link, in web/src/domain/students/inviteRecoveries.ts
// (INVITE_TEAM_GC_MIN_AGE_MS, pinned there too). Two independent reconcilers now
// share this gate, so a one-sided shortening would let one tool reap invites the
// other had just created.
func TestInviteTeamGCMinAge(t *testing.T) {
	if InviteTeamGCMinAge != 24*time.Hour {
		t.Errorf("InviteTeamGCMinAge = %v, want 24h", InviteTeamGCMinAge)
	}
	// The web mirror is expressed in milliseconds; pin the converted value so a
	// unit mix-up (seconds vs ms) can't pass.
	if got := InviteTeamGCMinAge.Milliseconds(); got != 24*60*60*1000 {
		t.Errorf("InviteTeamGCMinAge = %d ms, want %d (web INVITE_TEAM_GC_MIN_AGE_MS)", got, 24*60*60*1000)
	}
}

// TestClassroomTeamSlugs pins the team-slug formula and the full enrolled-set
// enumeration. These are byte-mirrored, with NO compile-time link, in the web
// GUI (web/src/util/teamSlug.ts classroomTeamSlug / classroomTeamSlugs) and
// gh-teacher (internal/configrepo/team.go classroomTeamName / StaffTeamSlug).
// The set is ordered student-first. Update every copy in lockstep on change.
func TestClassroomTeamSlugs(t *testing.T) {
	if got := ClassroomStudentTeamSlug("cs101"); got != "classroom50-cs101" {
		t.Errorf("ClassroomStudentTeamSlug = %q, want %q", got, "classroom50-cs101")
	}
	if got := StaffTeamSlug("cs101", RoleTeacher); got != "classroom50-cs101-teacher" {
		t.Errorf("StaffTeamSlug(teacher) = %q, want %q", got, "classroom50-cs101-teacher")
	}
	if got := StaffTeamSlug("cs101", RoleHeadTA); got != "classroom50-cs101-hta" {
		t.Errorf("StaffTeamSlug(hta) = %q, want %q", got, "classroom50-cs101-hta")
	}
	// A classroom short-name may contain hyphens; the slug must not mangle them.
	want := []string{
		"classroom50-cs-principles",
		"classroom50-cs-principles-teacher",
		"classroom50-cs-principles-hta",
		"classroom50-cs-principles-ta",
	}
	got := ClassroomTeamSlugs("cs-principles")
	if len(got) != len(want) {
		t.Fatalf("ClassroomTeamSlugs len = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("ClassroomTeamSlugs[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

// TestAssignmentRepoName pins the lowercasing of all three segments and the
// prefix/name relationship (owner is recoverable by stripping the prefix).
// Cross-language agreement with the Python mirrors is enforced separately by
// TestAssignmentRepoName_SharedFixtureParity.
func TestAssignmentRepoName(t *testing.T) {
	if got := AssignmentRepoPrefix("CS101", "HW1"); got != "cs101-hw1-" {
		t.Errorf("AssignmentRepoPrefix = %q, want %q", got, "cs101-hw1-")
	}
	if got := AssignmentRepoName("CS101", "HW1", "Alice"); got != "cs101-hw1-alice" {
		t.Errorf("AssignmentRepoName = %q, want %q", got, "cs101-hw1-alice")
	}
	// Name must be exactly Prefix + lowercased username, so a consumer that
	// strips the prefix recovers the owner.
	prefix := AssignmentRepoPrefix("cs101", "hw1")
	name := AssignmentRepoName("cs101", "hw1", "bob")
	if !strings.HasPrefix(name, prefix) {
		t.Errorf("AssignmentRepoName %q does not start with AssignmentRepoPrefix %q", name, prefix)
	}
	if owner := strings.TrimPrefix(name, prefix); owner != "bob" {
		t.Errorf("owner recovered from %q = %q, want %q", name, owner, "bob")
	}
}

// sharedRepoNameCasesPath locates the cross-language golden fixture, also
// consumed by the Python mirror tests (runner.py, collect_scores.py,
// regrade_repos.py), relative to this package.
const sharedRepoNameCasesPath = "../testdata/assignment_repo_name_cases.json"

// TestAssignmentRepoName_SharedFixtureParity runs the shared golden cases so the
// Go formula and the by-value Python mirrors can't drift: a one-sided edit fails
// on the other language's copy of these same cases.
func TestAssignmentRepoName_SharedFixtureParity(t *testing.T) {
	raw, err := os.ReadFile(filepath.Clean(sharedRepoNameCasesPath))
	if err != nil {
		t.Fatalf("read shared fixture: %v", err)
	}
	var doc struct {
		Cases []struct {
			Classroom  string `json:"classroom"`
			Assignment string `json:"assignment"`
			Username   string `json:"username"`
			Name       string `json:"name"`
			Owner      string `json:"owner"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse shared fixture: %v", err)
	}
	if len(doc.Cases) == 0 {
		t.Fatal("shared fixture has no cases")
	}
	for _, c := range doc.Cases {
		if got := AssignmentRepoName(c.Classroom, c.Assignment, c.Username); got != c.Name {
			t.Errorf("AssignmentRepoName(%q,%q,%q) = %q, want %q",
				c.Classroom, c.Assignment, c.Username, got, c.Name)
		}
		// owner is the tail the Python mirror recovers by stripping the prefix.
		prefix := AssignmentRepoPrefix(c.Classroom, c.Assignment)
		if owner := strings.TrimPrefix(c.Name, prefix); owner != c.Owner {
			t.Errorf("owner recovered from %q = %q, want %q", c.Name, owner, c.Owner)
		}
	}
}

// sharedBudgetCasesPath locates the cross-language repo-name-budget fixture,
// also consumed by the web mirror's vitest (repoNameBudget.test.ts).
const sharedBudgetCasesPath = "../testdata/repo_name_budget_cases.json"

// TestRepoNameBudget_SharedFixtureParity pins the budget constants and the
// composed-name math to the shared fixture so the Go source and the web mirror
// can't drift: a one-sided edit fails on the other language's copy.
func TestRepoNameBudget_SharedFixtureParity(t *testing.T) {
	raw, err := os.ReadFile(filepath.Clean(sharedBudgetCasesPath))
	if err != nil {
		t.Fatalf("read shared fixture: %v", err)
	}
	var doc struct {
		RepoNameMaxLen        int `json:"github_repo_name_max_len"`
		LoginMaxLen           int `json:"github_login_max_len"`
		SlugBudget            int `json:"repo_name_slug_budget"`
		ClassroomShortNameMax int `json:"classroom_short_name_max_len"`
		Cases                 []struct {
			Classroom string `json:"classroom"`
			Slug      string `json:"slug"`
			WorstCase int    `json:"worst_case"`
			Fits      bool   `json:"fits"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse shared fixture: %v", err)
	}
	if doc.RepoNameMaxLen != GitHubRepoNameMaxLen {
		t.Errorf("fixture github_repo_name_max_len = %d, want %d", doc.RepoNameMaxLen, GitHubRepoNameMaxLen)
	}
	if doc.LoginMaxLen != GitHubLoginMaxLen {
		t.Errorf("fixture github_login_max_len = %d, want %d", doc.LoginMaxLen, GitHubLoginMaxLen)
	}
	if doc.SlugBudget != RepoNameSlugBudget {
		t.Errorf("fixture repo_name_slug_budget = %d, want %d", doc.SlugBudget, RepoNameSlugBudget)
	}
	if doc.ClassroomShortNameMax != ClassroomShortNameMaxLen {
		t.Errorf("fixture classroom_short_name_max_len = %d, want %d", doc.ClassroomShortNameMax, ClassroomShortNameMaxLen)
	}
	if len(doc.Cases) == 0 {
		t.Fatal("shared fixture has no cases")
	}
	for _, c := range doc.Cases {
		worst, fits := ComposedRepoNameFits(c.Classroom, c.Slug)
		if worst != c.WorstCase || fits != c.Fits {
			t.Errorf("ComposedRepoNameFits(%q,%q) = (%d,%t), want (%d,%t)",
				c.Classroom, c.Slug, worst, fits, c.WorstCase, c.Fits)
		}
		// The two budget views must agree: a slug fits exactly when it spends
		// no more than the classroom's remaining budget.
		if budgetFits := len(c.Slug) <= AssignmentSlugBudget(c.Classroom); budgetFits != c.Fits {
			t.Errorf("AssignmentSlugBudget(%q) = %d disagrees with fits=%t for slug %q",
				c.Classroom, AssignmentSlugBudget(c.Classroom), c.Fits, c.Slug)
		}
	}
}

// TestRepoNameBudgetConstants pins the budget derivation so a constant edit
// that breaks the `<classroom>-<assignment>-<username>` arithmetic fails
// loudly, and the classroom cap keeps a workable slug budget.
func TestRepoNameBudgetConstants(t *testing.T) {
	if RepoNameSlugBudget != GitHubRepoNameMaxLen-GitHubLoginMaxLen-2 {
		t.Errorf("RepoNameSlugBudget = %d, want max-len minus worst-case login minus two hyphens (%d)",
			RepoNameSlugBudget, GitHubRepoNameMaxLen-GitHubLoginMaxLen-2)
	}
	if ClassroomShortNameMaxLen >= RepoNameSlugBudget {
		t.Errorf("ClassroomShortNameMaxLen = %d must leave slug room under the %d budget",
			ClassroomShortNameMaxLen, RepoNameSlugBudget)
	}
	// A cap-length classroom must keep room for a real slug.
	if got := AssignmentSlugBudget(strings.Repeat("a", ClassroomShortNameMaxLen)); got < 19 {
		t.Errorf("cap-length classroom leaves %d slug chars, want >= 19", got)
	}
}

// TestRequiredOAuthScopes pins the unified CLI scope set (issue #246): both
// binaries request exactly these, and delete_repo stays out (opt-in for
// teardown). This list is the behavior oracle for the login command and the
// teacher preflight; changes must move in lockstep with those and the wiki
// scope tables.
func TestRequiredOAuthScopes(t *testing.T) {
	want := []string{"admin:org", "read:org", "repo", "workflow"}
	got := RequiredOAuthScopes()
	if len(got) != len(want) {
		t.Fatalf("RequiredOAuthScopes() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("RequiredOAuthScopes()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	// delete_repo is intentionally opt-in (guards accidental org teardown).
	if strings.Contains(strings.Join(got, ","), "delete_repo") {
		t.Errorf("delete_repo must NOT be in the default scope set: %v", got)
	}
	// Fresh copy each call: mutating the result must not corrupt the shared set.
	RequiredOAuthScopes()[0] = "tampered"
	if RequiredOAuthScopes()[0] != "admin:org" {
		t.Error("RequiredOAuthScopes() must return a defensive copy")
	}
}

// TestBuildSubmitTag pins the submit/<UTC-timestamp>-<short-sha> format
// byte-identical with the runner's tag-minting step (autograde-runner.yaml)
// and regrade_repos.py's build_submit_tag — no compile-time link.
func TestBuildSubmitTag(t *testing.T) {
	at := time.Date(2026, 8, 3, 14, 30, 5, 0, time.UTC)
	got := BuildSubmitTag(at, "abcdef0123456789")
	want := "submit/2026-08-03T14-30-05Z-abcdef0"
	if got != want {
		t.Errorf("BuildSubmitTag = %q, want %q", got, want)
	}
	// Non-UTC input must normalize to UTC (the runner uses `date -u`).
	est := time.FixedZone("EST", -5*60*60)
	if got := BuildSubmitTag(at.In(est), "abcdef0123456789"); got != want {
		t.Errorf("BuildSubmitTag(non-UTC) = %q, want %q", got, want)
	}
	// A short SHA is used as-is rather than sliced out of range.
	if got := BuildSubmitTag(at, "abc"); got != "submit/2026-08-03T14-30-05Z-abc" {
		t.Errorf("BuildSubmitTag(short sha) = %q", got)
	}
}

// TestShimUpdateCommitMessage pins the retrofit commit message: the [skip ci]
// body line is load-bearing (a tag→every-push retrofit commit carries the
// restored push trigger and must not grade itself), and the web GUI mirrors
// the whole string with NO compile-time link.
func TestShimUpdateCommitMessage(t *testing.T) {
	got := ShimUpdateCommitMessage(SubmissionModeTag)
	want := "[Classroom 50] Update autograder trigger to tag (submission-mode)\n\n[skip ci]"
	if got != want {
		t.Errorf("ShimUpdateCommitMessage = %q, want %q", got, want)
	}
}

// TestPrefixCommit pins the canonical "[Classroom 50] <message>" shape so the
// separator (a single space) can't drift from the web GUI's prefixCommit.
func TestPrefixCommit(t *testing.T) {
	got := PrefixCommit("Add cs-principles classroom (gh teacher classroom add)")
	want := "[Classroom 50] Add cs-principles classroom (gh teacher classroom add)"
	if got != want {
		t.Errorf("PrefixCommit = %q, want %q", got, want)
	}
}

// TestFeedbackOpenCommitMessage pins the accept-time empty commit's message:
// the [skip ci] body line is load-bearing (it keeps the autograde shim from
// running on the diff-less commit), and the web GUI mirrors the whole string
// with NO compile-time link.
func TestFeedbackOpenCommitMessage(t *testing.T) {
	got := FeedbackOpenCommitMessage()
	want := "[Classroom 50] Open Feedback PR (gh student accept)\n\n[skip ci]"
	if got != want {
		t.Errorf("FeedbackOpenCommitMessage = %q, want %q", got, want)
	}
}

// TestFeedbackLabelForMode pins the mode labels/colors to
// ensure_feedback_pr.py's _LABELS (no compile-time link): the runner adopts
// the accept-time PR, so a drift would make teachers see two labels.
func TestFeedbackLabelForMode(t *testing.T) {
	cases := []struct {
		mode, name, color string
	}{
		{ModeGroup, "Group Assignment", "5319E7"},
		{"  GROUP ", "Group Assignment", "5319E7"},
		// Team mode is a shared-repo mode; it carries the same Group label so
		// teachers see one label per shared/solo axis, not one per mechanism.
		{ModeTeam, "Group Assignment", "5319E7"},
		{ModeIndividual, "Individual Assignment", "0E8A16"},
		{"", "Individual Assignment", "0E8A16"},     // unknown -> individual,
		{"solo", "Individual Assignment", "0E8A16"}, // like label_for_mode
	}
	for _, tc := range cases {
		name, color := FeedbackLabelForMode(tc.mode)
		if name != tc.name || color != tc.color {
			t.Errorf("FeedbackLabelForMode(%q) = (%q,%q), want (%q,%q)",
				tc.mode, name, color, tc.name, tc.color)
		}
	}
}

// TestFeedbackPRBody pins the built-in body against the cross-language golden.
// Note what this actually guards: Go (//go:embed) and TS (Vite ?raw) both RENDER
// from feedbackPrBody.md, so they cannot drift from it in prose — this test's
// render==golden check is an identity check for the Go side and, together with
// the web ?raw test, guards that both toolchains yield byte-identical bytes for
// the same .md (catching a trailing-newline / line-ending regression). The one
// copy that CAN drift in wording is the runner's hand-mirrored pr_body (Python),
// which its own skeleton test pins to this same golden. The .md is the single
// source of truth; regenerate the goldens via
// `go test ./contract -run TestFeedbackPRBody -update` after editing it.
func TestFeedbackPRBody(t *testing.T) {
	rendered := FeedbackPRBody("HEAD_BRANCH", "RELEASE_URL", true)
	renderedNoAutograder := FeedbackPRBody("HEAD_BRANCH", "RELEASE_URL", false)
	if *updateGolden {
		for path, content := range map[string]string{
			feedbackPRBodyGoldenPath:             rendered,
			feedbackPRBodyNoAutograderGoldenPath: renderedNoAutograder,
		} {
			if err := os.WriteFile(filepath.Clean(path), []byte(content), 0o644); err != nil {
				t.Fatalf("update golden: %v", err)
			}
			t.Logf("regenerated %s from feedbackPrBody.md", path)
		}
		return
	}

	body := FeedbackPRBody("main", "https://github.com/o/r/releases/latest", true)
	for _, want := range []string{
		"https://github.com/o/r/releases/latest",
		"`main`",
		"`" + FeedbackBaseBranch + "`",
		"**Don't close or merge this pull request**",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("FeedbackPRBody missing %q", want)
		}
	}
	if strings.Contains(body, "<!--") {
		t.Errorf("FeedbackPRBody leaked a marker line into the autograded body:\n%s", body)
	}

	golden, err := os.ReadFile(filepath.Clean(feedbackPRBodyGoldenPath))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if rendered != string(golden) {
		t.Errorf("FeedbackPRBody no longer matches %s; edit the canonical feedbackPrBody.md, then regenerate with `go test ./contract -run TestFeedbackPRBody -update` (the web and Python verify tests assert against the same golden)",
			feedbackPRBodyGoldenPath)
	}

	// no_autograder: nothing may point the student at autograding or releases.
	noAutograder := FeedbackPRBody("main", "https://github.com/o/r/releases/latest", false)
	for _, unwanted := range []string{"autograd", "Autograd", "releases/latest", "<!--"} {
		if strings.Contains(noAutograder, unwanted) {
			t.Errorf("FeedbackPRBody(autograded=false) still contains %q:\n%s", unwanted, noAutograder)
		}
	}
	for _, want := range []string{
		"unless your teacher tells you to.\n\nYour teacher can leave comments",
		"open one to see its changes.\n- This page is an overview",
	} {
		if !strings.Contains(noAutograder, want) {
			t.Errorf("FeedbackPRBody(autograded=false) did not collapse cleanly around %q:\n%s", want, noAutograder)
		}
	}
	goldenNoAutograder, err := os.ReadFile(filepath.Clean(feedbackPRBodyNoAutograderGoldenPath))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if renderedNoAutograder != string(goldenNoAutograder) {
		t.Errorf("FeedbackPRBody(autograded=false) no longer matches %s; regenerate with `go test ./contract -run TestFeedbackPRBody -update` (the web verify test asserts against the same golden)",
			feedbackPRBodyNoAutograderGoldenPath)
	}
}

// An unpaired or indented marker would silently drop (or leak) prose.
func TestFeedbackPRBodyMarkersBalanced(t *testing.T) {
	depth := 0
	for i, line := range strings.Split(feedbackPRBodyTemplate, "\n") {
		switch {
		case line == FeedbackPRAutogradeOpen:
			depth++
			if depth != 1 {
				t.Fatalf("line %d: nested %q", i+1, line)
			}
		case line == FeedbackPRAutogradeClose:
			depth--
			if depth != 0 {
				t.Fatalf("line %d: %q without a matching open", i+1, line)
			}
		case strings.Contains(line, "<!--"):
			t.Errorf("line %d: marker must be the whole line: %q", i+1, line)
		}
	}
	if depth != 0 {
		t.Errorf("unclosed %q in feedbackPrBody.md", FeedbackPRAutogradeOpen)
	}
}

// The goldens are also consumed by the TypeScript (web) mirror tests; Python
// (skeleton_tests) pins only the autograded one, since the runner never opens
// a PR for a no_autograder assignment.
const (
	feedbackPRBodyGoldenPath             = "testdata/feedback_pr_body.golden"
	feedbackPRBodyNoAutograderGoldenPath = "testdata/feedback_pr_body_no_autograder.golden"
)

// TestFeedbackTemplateContract pins the feedback_pr_template read contract that
// the two Go readers (gh-student, gh-teacher) share from here and that the web
// GUI (TEMPLATE_PR_BODY_PATHS / TEMPLATE_PR_BODY_MAX_BYTES) and the runner
// (_TEMPLATE_PR_BODY_PATHS / _TEMPLATE_PR_BODY_MAX_BYTES) hand-mirror. A change
// here must move those copies too — the paths and their order decide which
// pull_request_template.md wins, and the byte cap decides which file every
// creator accepts/rejects, so drift would make creators disagree on the body.
func TestFeedbackTemplateContract(t *testing.T) {
	wantPaths := []string{
		".github/pull_request_template.md",
		"pull_request_template.md",
		"docs/pull_request_template.md",
	}
	if len(FeedbackTemplatePaths) != len(wantPaths) {
		t.Fatalf("FeedbackTemplatePaths = %v, want %v", FeedbackTemplatePaths, wantPaths)
	}
	for i, want := range wantPaths {
		if FeedbackTemplatePaths[i] != want {
			t.Errorf("FeedbackTemplatePaths[%d] = %q, want %q (mirror web + runner if changed)", i, FeedbackTemplatePaths[i], want)
		}
	}
	if FeedbackTemplateMaxBytes != 60_000 {
		t.Errorf("FeedbackTemplateMaxBytes = %d, want 60000 (byte-based; mirror web TEMPLATE_PR_BODY_MAX_BYTES + runner)", FeedbackTemplateMaxBytes)
	}
}

// TestExtensionRepos pins the `gh extension upgrade` targets to the repos
// cli-release.yaml publishes.
func TestExtensionRepos(t *testing.T) {
	if TeacherExtensionRepo != "foundation50/gh-teacher" {
		t.Errorf("TeacherExtensionRepo = %q, want foundation50/gh-teacher", TeacherExtensionRepo)
	}
	if StudentExtensionRepo != "foundation50/gh-student" {
		t.Errorf("StudentExtensionRepo = %q, want foundation50/gh-student", StudentExtensionRepo)
	}
}

// TestScopesSatisfy pins the single OAuth scope-hierarchy source both CLIs
// share (the shared auto-login probe and gh-teacher's init preflight): a
// superset satisfies, and GitHub's org implications (admin:org ⊇ write:org ⊇
// read:org) are honored so a normalized grant isn't wrongly reported missing.
func TestScopesSatisfy(t *testing.T) {
	cases := []struct {
		name     string
		granted  []string
		required []string
		want     bool
	}{
		{"exact match", []string{"repo", "workflow"}, []string{"repo", "workflow"}, true},
		{"superset satisfies", []string{"repo", "workflow", "gist"}, []string{"repo"}, true},
		{"unified grant satisfies unified required", []string{"admin:org", "repo", "workflow"}, RequiredOAuthScopes(), true},
		{"admin:org implies read:org", []string{"admin:org"}, []string{"read:org"}, true},
		{"admin:org implies write:org", []string{"admin:org"}, []string{"write:org"}, true},
		{"write:org implies read:org", []string{"write:org"}, []string{"read:org"}, true},
		{"write:org does not imply admin:org", []string{"write:org"}, []string{"admin:org"}, false},
		{"read:org does not imply admin:org", []string{"read:org"}, []string{"admin:org"}, false},
		{"missing workflow", []string{"admin:org", "repo"}, []string{"admin:org", "repo", "workflow"}, false},
		{"empty required is satisfied", []string{"repo"}, nil, true},
		{"whitespace tolerated", []string{" repo ", "workflow"}, []string{"repo", "workflow"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ScopesSatisfy(tc.granted, tc.required); got != tc.want {
				t.Errorf("ScopesSatisfy(%v, %v) = %v, want %v", tc.granted, tc.required, got, tc.want)
			}
		})
	}
}

// TestParseScopeList pins the shared X-OAuth-Scopes parse: GitHub returns a
// comma-space-separated list, possibly empty, possibly with stray spaces.
func TestParseScopeList(t *testing.T) {
	cases := []struct {
		name string
		list string
		want []string
	}{
		{"empty", "", nil},
		{"single", "repo", []string{"repo"}},
		{"comma-space separated", "admin:org, read:org, repo, workflow", []string{"admin:org", "read:org", "repo", "workflow"}},
		{"stray spaces and empties", " repo ,, workflow ", []string{"repo", "workflow"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseScopeList(tc.list)
			if len(got) != len(tc.want) {
				t.Fatalf("ParseScopeList(%q) = %v, want %v", tc.list, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("ParseScopeList(%q) = %v, want %v", tc.list, got, tc.want)
				}
			}
		})
	}
}

// TestGroupHashHexLen pins the numeric half of the group-team name shape (the
// string table above can't carry an int). Mirrored, with NO compile-time link,
// in web/src/util/teamSlug.ts GROUP_HASH_HEX_LEN and collect_scores.py.
// Load-bearing for destructive sweeps: the full
// `classroom50-group-<16 hex>-<counter>` shape is part of the delete gate.
func TestGroupHashHexLen(t *testing.T) {
	if GroupHashHexLen != 16 {
		t.Errorf("GroupHashHexLen = %d, want 16", GroupHashHexLen)
	}
}

// sharedGroupVectorsPath locates the cross-language group-team name fixture,
// also consumed by the web mirror (teamSlug.test.ts) and the Python collector
// tests (skeleton_tests).
const sharedGroupVectorsPath = "../testdata/group_vectors.json"

// TestGroupTeamName_SharedFixtureParity runs the shared golden vectors so the
// Go formula and the TS/Python mirrors can't drift: a one-sided edit fails on
// the other language's copy of these same cases.
func TestGroupTeamName_SharedFixtureParity(t *testing.T) {
	raw, err := os.ReadFile(filepath.Clean(sharedGroupVectorsPath))
	if err != nil {
		t.Fatalf("read shared fixture: %v", err)
	}
	var doc struct {
		HashHexLen int    `json:"hash_hex_len"`
		Prefix     string `json:"prefix"`
		Cases      []struct {
			Classroom  string `json:"classroom"`
			Assignment string `json:"assignment"`
			Hash       string `json:"hash"`
			Team1      string `json:"team_1"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse shared fixture: %v", err)
	}
	if doc.HashHexLen != GroupHashHexLen {
		t.Errorf("fixture hash_hex_len = %d, want %d", doc.HashHexLen, GroupHashHexLen)
	}
	if doc.Prefix != GroupTeamPrefix {
		t.Errorf("fixture prefix = %q, want %q", doc.Prefix, GroupTeamPrefix)
	}
	if len(doc.Cases) == 0 {
		t.Fatal("shared fixture has no cases")
	}
	for _, c := range doc.Cases {
		if got := GroupTeamHash(c.Classroom, c.Assignment); got != c.Hash {
			t.Errorf("GroupTeamHash(%q,%q) = %q, want %q", c.Classroom, c.Assignment, got, c.Hash)
		}
		if got := GroupTeamName(c.Classroom, c.Assignment, 1); got != c.Team1 {
			t.Errorf("GroupTeamName(%q,%q,1) = %q, want %q", c.Classroom, c.Assignment, got, c.Team1)
		}
		if !IsGroupTeamSlug(c.Team1) {
			t.Errorf("IsGroupTeamSlug(%q) = false, want true", c.Team1)
		}
		if n, ok := ParseGroupTeamCounter(c.Team1, c.Classroom, c.Assignment); !ok || n != 1 {
			t.Errorf("ParseGroupTeamCounter(%q) = (%d,%t), want (1,true)", c.Team1, n, ok)
		}
	}
}

// TestIsGroupTeamSlug pins the FULL-shape gate destructive ops rely on: the
// prefix alone is a namespace a pathological classroom short-name could land
// in (a classroom literally named `group-...`), so the hex length and the
// no-leading-zero counter are load-bearing.
func TestIsGroupTeamSlug(t *testing.T) {
	hash := GroupTeamHash("cs50", "project")
	cases := []struct {
		slug string
		want bool
	}{
		{GroupTeamName("cs50", "project", 1), true},
		{GroupTeamName("cs50", "project", 42), true},
		{GroupTeamPrefix + hash + "-0", false},             // counters start at 1
		{GroupTeamPrefix + hash + "-01", false},            // no leading zeros
		{GroupTeamPrefix + hash + "-", false},              // no counter
		{GroupTeamPrefix + hash, false},                    // no counter segment
		{GroupTeamPrefix + "nothexnothexnot0-1", false},    // non-hex hash
		{GroupTeamPrefix + hash[:15] + "-1", false},        // short hash
		{"classroom50-group-theory", false},                // human team in the namespace
		{"classroom50-cs50", false},                        // classroom student team
		{"invite-" + hash, false},                          // invite team
		{"x" + GroupTeamName("cs50", "project", 1), false}, // anchored
	}
	for _, tc := range cases {
		if got := IsGroupTeamSlug(tc.slug); got != tc.want {
			t.Errorf("IsGroupTeamSlug(%q) = %t, want %t", tc.slug, got, tc.want)
		}
	}
}

// TestGroupRepoName pins the `<classroom>-<assignment>-group-<n>` team-repo
// formula and its mode-gated inverse. The counter is what maps a repo back to
// its team (GroupTeamName) by pure function; the parse must reject the shapes
// the name never produces (0, leading zeros, a bare `group-`), because
// `group-3` is a syntactically valid GitHub login and only the assignment's
// mode — never the shape — decides which parse applies.
func TestGroupRepoName(t *testing.T) {
	// The owner segment is the scores.json / export key as well as the repo
	// name's username slot, so its spelling is pinned on its own.
	if got := GroupOwnerSegment(3); got != "group-3" {
		t.Errorf("GroupOwnerSegment = %q, want %q", got, "group-3")
	}
	if got := GroupRepoName("CS101", "HW1", 3); got != "cs101-hw1-group-3" {
		t.Errorf("GroupRepoName = %q, want %q", got, "cs101-hw1-group-3")
	}
	if n, ok := ParseGroupRepoCounter("cs101-hw1-group-3", "cs101", "hw1"); !ok || n != 3 {
		t.Errorf("ParseGroupRepoCounter = (%d,%t), want (3,true)", n, ok)
	}
	// Case-insensitive like every repo-name consumer.
	if n, ok := ParseGroupRepoCounter("CS101-HW1-GROUP-3", "cs101", "hw1"); !ok || n != 3 {
		t.Errorf("ParseGroupRepoCounter(upper) = (%d,%t), want (3,true)", n, ok)
	}
	for _, bad := range []string{
		"cs101-hw1-group-0",
		"cs101-hw1-group-03",
		"cs101-hw1-group-",
		"cs101-hw1-group-x",
		"cs101-hw1-alice",
		"cs101-hw2-group-3", // other assignment
	} {
		if _, ok := ParseGroupRepoCounter(bad, "cs101", "hw1"); ok {
			t.Errorf("ParseGroupRepoCounter(%q) = ok, want reject", bad)
		}
	}
	// The team-repo suffix must stay under the worst-case login segment so the
	// existing repo-name budget (RepoNameSlugBudget) covers team repos too.
	if worst := len(GroupRepoSegment) + 10; worst > GitHubLoginMaxLen {
		t.Errorf("group repo segment worst case %d exceeds the login budget %d", worst, GitHubLoginMaxLen)
	}
}

// TestGroupTeamNameWithinNamespace pins that group teams live inside the
// `classroom50-` namespace the web delete guard (isDeletableClassroomTeamRef)
// trusts, and never collide with the classroom/staff team formulas (a staff
// role is a fixed word, never 16 hex).
func TestGroupTeamNameWithinNamespace(t *testing.T) {
	name := GroupTeamName("cs101", "hw1", 1)
	if !strings.HasPrefix(name, ConfigRepoName+"-") {
		t.Errorf("GroupTeamName %q must live in the %q- namespace", name, ConfigRepoName)
	}
	// A group team slug must never parse as a bare classroom or staff slug
	// collision in practice: the fixed `group-<16 hex>` middle is not a legal
	// staff role and is vanishingly unlikely as a real short-name, and the
	// full-pattern gate (IsGroupTeamSlug) is what destructive ops key on.
	if IsGroupTeamSlug(ClassroomStudentTeamSlug("cs101")) {
		t.Error("classroom student team slug must not match the group-team shape")
	}
	if IsGroupTeamSlug(StaffTeamSlug("cs101", RoleTeacher)) {
		t.Error("staff team slug must not match the group-team shape")
	}
}

// TestTeamFormations pins the allow-list mirrored by the assignments-v1 schema
// enum and the web TEAM_FORMATIONS.
func TestTeamFormations(t *testing.T) {
	want := []string{"teacher", "student"}
	if len(TeamFormations) != len(want) {
		t.Fatalf("TeamFormations = %v, want %v", TeamFormations, want)
	}
	for i := range want {
		if TeamFormations[i] != want[i] {
			t.Errorf("TeamFormations[%d] = %q, want %q", i, TeamFormations[i], want[i])
		}
	}
	for _, f := range want {
		if !IsValidTeamFormation(f) {
			t.Errorf("IsValidTeamFormation(%q) = false, want true", f)
		}
	}
	if IsValidTeamFormation("") || IsValidTeamFormation("Teacher") {
		t.Error("IsValidTeamFormation must reject empty and non-canonical case")
	}
}

// TestGroupMembershipCSVColumns pins the group-membership export header. The
// member block must stay exactly roster.csv's header (the file is meant to
// join against the roster with no renaming), and the whole row is mirrored by
// the web GUI's GROUP_MEMBERSHIP_CSV_COLUMNS with no compile-time link.
func TestGroupMembershipCSVColumns(t *testing.T) {
	const want = "group,group_name,team_slug,repo,username,first_name,last_name,email,section,github_id,role,in_roster,note"
	if got := strings.Join(GroupMembershipCSVColumns, ","); got != want {
		t.Fatalf("GroupMembershipCSVColumns = %q, want %q", got, want)
	}
	// The roster block is the gh-teacher RosterColumns (username..role) verbatim.
	const rosterHeader = "username,first_name,last_name,email,section,github_id,role"
	if got := strings.Join(GroupMembershipCSVColumns[4:11], ","); got != rosterHeader {
		t.Fatalf("roster block = %q, want %q", got, rosterHeader)
	}
}

// TestAssignmentModes pins the mode allow-list mirrored by the assignments-v1
// schema enum and the web ASSIGNMENT_MODES.
func TestAssignmentModes(t *testing.T) {
	want := []string{"individual", "group", "team"}
	if len(AssignmentModes) != len(want) {
		t.Fatalf("AssignmentModes = %v, want %v", AssignmentModes, want)
	}
	for i := range want {
		if AssignmentModes[i] != want[i] {
			t.Errorf("AssignmentModes[%d] = %q, want %q", i, AssignmentModes[i], want[i])
		}
	}
	if !IsValidAssignmentMode(ModeTeam) || IsValidAssignmentMode("solo") {
		t.Error("IsValidAssignmentMode allow-list drifted")
	}
}

// TestDefaultStudentPermission pins the accept-time defaults per mode: push
// for individual, admin only for the LEGACY group mode (its founder manages
// direct collaborators), and push again for team mode (access flows through
// the GitHub Team attachment — no student needs repo admin).
func TestDefaultStudentPermission(t *testing.T) {
	cases := []struct{ mode, want string }{
		{ModeIndividual, PermissionPush},
		{ModeGroup, PermissionAdmin},
		{ModeTeam, PermissionPush},
		{"", PermissionPush},
	}
	for _, tc := range cases {
		if got := DefaultStudentPermission(tc.mode); got != tc.want {
			t.Errorf("DefaultStudentPermission(%q) = %q, want %q", tc.mode, got, tc.want)
		}
	}
}
