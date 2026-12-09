"""Parity of the cross-tool contract literals the embedded scripts hand-mirror.

The scripts are standalone (each is copied into a classroom repo and run by a
workflow), so they cannot import cli/shared or the web. Every constant they
share with Go and TypeScript is spelled by hand, and this module reads the
other sides' source to pin each spelling. The Go legs live in
init_skeleton_test.go (TestStaffRolesParity_GoVsPythonVsWeb and
TestStaffTeamSlugParity_GoVsPython); this is the Python leg plus the guidance
text the three surfaces each phrase themselves.
"""

from __future__ import annotations

import base64
import json
import math
import pathlib
import re

import pytest

from conftest import FakeResponse, _load_module, _SCRIPTS_DIR
from conftest import collect_scores as cs
from conftest import materialize_tests as mt
from conftest import probe_token as pt
from conftest import regrade_repos as rr

runner = _load_module("runner", _SCRIPTS_DIR / "runner.py")

_REPO_ROOT = _SCRIPTS_DIR.parents[4]
_CONTRACT_GO = _REPO_ROOT / "cli" / "shared" / "contract" / "contract.go"
_SERVICETOKEN_GO = (
    _REPO_ROOT / "cli" / "gh-teacher" / "internal" / "servicetoken" / "servicetoken.go"
)
_TEST_CMD_GO = (
    _REPO_ROOT / "cli" / "gh-teacher" / "internal" / "assignmentcmd" / "test_cmd.go"
)
_WEB_CLASSROOM_TS = _REPO_ROOT / "web" / "src" / "types" / "classroom.ts"
_WEB_RELEASE_READS_TS = (
    _REPO_ROOT / "web" / "src" / "github-core" / "queries" / "releaseRunReads.ts"
)
_DOWNLOAD_GO = (
    _REPO_ROOT / "cli" / "gh-teacher" / "internal" / "download" / "download.go"
)
_FIXTURES = _REPO_ROOT / "cli" / "shared" / "testdata"
_WEB_CLIENT_TS = _REPO_ROOT / "web" / "src" / "github-core" / "client.ts"
_E2E_HARNESS_GO = _REPO_ROOT / "test" / "e2e" / "harness_test.go"


def _go_staff_roles() -> list[str]:
    """contract.StaffRoles in declaration order, resolved through the Role*
    constants so the test reads wire strings, not Go identifiers."""
    src = _CONTRACT_GO.read_text()
    values = dict(re.findall(r'(Role\w+)\s+StaffRole\s*=\s*"([a-z]+)"', src))
    block = re.search(r"var StaffRoles = \[\]StaffRole\{([^}]*)\}", src)
    assert block, "contract.StaffRoles literal not found in contract.go"
    return [values[name] for name in re.findall(r"Role\w+", block.group(1))]


def _web_staff_roles() -> list[str]:
    src = _WEB_CLASSROOM_TS.read_text()
    block = re.search(
        r"export const STAFF_ROLES: readonly StaffRole\[\] = \[([^\]]*)\]", src
    )
    assert block, "web STAFF_ROLES literal not found in classroom.ts"
    return re.findall(r'"([a-z]+)"', block.group(1))


class TestStaffRoles:
    def test_scripts_match_go_in_value_and_order(self):
        go = _go_staff_roles()
        assert list(cs.STAFF_ROLES) == go
        assert list(pt.STAFF_ROLES) == go

    def test_web_matches_go_in_value_and_order(self):
        assert _web_staff_roles() == _go_staff_roles()


class TestAcceptMarkerPath:
    def test_scripts_match_contract_metadata_path(self):
        # The acceptance commit is "the one that added the accept marker" in
        # three scripts; each spells the path by hand, so pin all of them to the
        # Go source of truth.
        src = _CONTRACT_GO.read_text()
        go = re.search(r'MetadataPath\s*=\s*"([^"]+)"', src)
        assert go, "contract.MetadataPath not found in contract.go"
        for module in (runner, cs, rr):
            assert module.ACCEPT_MARKER_PATH == go.group(1), module.__name__


class TestAutogradeReleaseAuthor:
    def test_collector_matches_go_and_web(self):
        # Three hand spellings; a drift makes one reader disagree with the others.
        go = re.search(r'AutogradeReleaseAuthor\s*=\s*"([^"]+)"', _CONTRACT_GO.read_text())
        assert go, "contract.AutogradeReleaseAuthor not found in contract.go"
        web = re.search(
            r'export const AUTOGRADE_RELEASE_AUTHOR\s*=\s*"([^"]+)"',
            _WEB_RELEASE_READS_TS.read_text(),
        )
        assert web, "web AUTOGRADE_RELEASE_AUTHOR not found in releaseRunReads.ts"
        assert cs.AUTOGRADE_RELEASE_AUTHOR == go.group(1) == web.group(1)


def _sent_header(req, name: str) -> str | None:
    # urllib stores header names capitalize()d ("X-github-api-version"), so
    # get_header() with GitHub's spelling returns None.
    return {k.lower(): v for k, v in req.header_items()}.get(name.lower())


class TestGitHubAPIVersion:
    def test_every_surface_pins_the_same_version(self):
        # Each surface spells the version by hand with no compile-time link, so
        # nothing but this test stops one copy from moving to a new REST API
        # version alone.
        go = re.search(r'\bGitHubAPIVersion\s*=\s*"([^"]+)"', _CONTRACT_GO.read_text())
        assert go, "contract.GitHubAPIVersion not found in contract.go"
        web = re.search(
            r'export const GITHUB_API_VERSION\s*=\s*"([^"]+)"', _WEB_CLIENT_TS.read_text()
        )
        assert web, "web GITHUB_API_VERSION not found in client.ts"
        e2e = re.search(r'\bconst apiVersion\s*=\s*"([^"]+)"', _E2E_HARNESS_GO.read_text())
        assert e2e, "apiVersion constant not found in test/e2e/harness_test.go"
        versions = {
            "contract.go": go.group(1),
            "web client.ts": web.group(1),
            "collect_scores.py": cs.GITHUB_API_VERSION,
            "regrade_repos.py": rr.GITHUB_API_VERSION,
            "probe_token.py": pt.GITHUB_API_VERSION,
            "e2e harness_test.go": e2e.group(1),
        }
        assert len(set(versions.values())) == 1, f"REST API version drifted: {versions}"

    def test_collect_transport_sends_it(self, monkeypatch):
        sent = []
        monkeypatch.setattr(
            cs._OPENER, "open", lambda req, timeout=None: sent.append(req) or FakeResponse()
        )
        url, accept = "https://api.github.com/x", "application/vnd.github+json"
        cs._http_get_with_headers(url, "tok", accept=accept)
        cs._http_send("PUT", url, "tok", accept=accept, body=b"{}")
        assert [_sent_header(r, "X-GitHub-Api-Version") for r in sent] == [cs.GITHUB_API_VERSION] * 2

    def test_regrade_transport_sends_it(self, monkeypatch):
        sent = []
        monkeypatch.setattr(
            rr._OPENER, "open", lambda req, timeout=None: sent.append(req) or FakeResponse()
        )
        rr._http_send(
            "POST", "https://api.github.com/x", "tok", accept="application/vnd.github+json", body=b"{}"
        )
        assert [_sent_header(r, "X-GitHub-Api-Version") for r in sent] == [rr.GITHUB_API_VERSION]

    def test_probe_transport_sends_it(self, monkeypatch):
        sent = []
        monkeypatch.setattr(
            pt.urllib.request, "urlopen", lambda req, timeout=None: sent.append(req) or FakeResponse()
        )
        pt.http_get("https://api.github.com/x", "tok")
        assert [_sent_header(r, "X-GitHub-Api-Version") for r in sent] == [pt.GITHUB_API_VERSION]


class TestResultSniff:
    def test_sniff_ceiling_covers_every_reader(self):
        # The runner refuses a release_assets file shaped like a result only up
        # to RESULT_SNIFF_MAX_BYTES. A reader that accepted a larger result.json
        # would reopen the rename route for files between the two sizes.
        # Anchored to a full product of integer literals ending the line, so a
        # rewrite such as `10 << 20` or a named constant fails here instead of
        # matching a prefix and passing on a tiny number.
        go = re.search(
            r"^\s*maxResultBytes\s*=\s*(\d+(?:\s*\*\s*\d+)*)\s*$",
            _DOWNLOAD_GO.read_text(),
            re.M,
        )
        assert go, "maxResultBytes not found in download.go as a product of integer literals"
        go_bytes = math.prod(int(factor) for factor in go.group(1).split("*"))
        # download.go documents the two reader ceilings as aligned; pin that
        # rather than the weaker ordering, so a drift in either shows up.
        assert go_bytes == cs.MAX_RESULT_BYTES
        assert runner.RESULT_SNIFF_MAX_BYTES >= cs.MAX_RESULT_BYTES

    def test_sniff_prefix_matches_the_schema_the_readers_accept(self):
        assert cs.RESULT_SCHEMA_V1.startswith(runner.RESULT_SCHEMA_PREFIX)
        go = re.search(r'ResultSchemaV1\s*=\s*"([^"]+)"', _CONTRACT_GO.read_text())
        assert go, "contract.ResultSchemaV1 not found in contract.go"
        assert go.group(1) == cs.RESULT_SCHEMA_V1 == runner.RESULT_SCHEMA_V1


def _fixture_cases(name: str):
    doc = json.loads((_FIXTURES / name).read_text())
    return [pytest.param(c, id=c["name"]) for c in doc["cases"]]


_SNIFF_CASES = _fixture_cases("result_document_sniff_cases.json")
_PROVENANCE_CASES = _fixture_cases("release_provenance_cases.json")


class TestResultDocumentFixtures:
    """The same asset bytes through the runner's sniff and the collector's
    read; download_test.go runs the Go reader over the same file. A parser
    quirk one side has and another lacks (key case, invalid UTF-8) is the
    rename route reopening."""

    @pytest.mark.parametrize("case", _SNIFF_CASES)
    def test_fixture_is_self_consistent(self, case):
        # A file every reader takes as a result must never be one the runner
        # publishes under the bot identity.
        assert not (case["is_result_document"] and case["runner_attaches"]), case["name"]

    @pytest.mark.parametrize("case", _SNIFF_CASES)
    def test_runner_sniff(self, case, tmp_path):
        path = tmp_path / "asset.json"
        path.write_bytes(base64.b64decode(case["body_base64"]))
        try:
            refused = runner._looks_like_result_document(path)
        except ValueError:
            # The sniff raises for a file it can't parse (deep nesting, the
            # int digit limit); stage_release_assets skips it either way.
            refused = True
        assert refused is not case["runner_attaches"]

    @pytest.mark.parametrize("case", _SNIFF_CASES)
    def test_collector_read(self, case, monkeypatch):
        body = base64.b64decode(case["body_base64"])
        monkeypatch.setattr(cs, "_http_get", lambda *a, **k: body)
        release = {"tag_name": "submit/x", "assets": [{"name": "result.json", "url": "https://api.github.com/a/1"}]}
        try:
            payload = cs.download_result_asset("https://api.github.com", release, "token")
        except ValueError:
            # JSONDecodeError and UnicodeDecodeError both: the bytes never
            # became a payload, as collect_release_history skips them.
            is_result = False
        else:
            try:
                # Only the sentinel gate is under test; the fixture payloads
                # carry none of the identity fields, so anything past it raises too.
                cs.validate_result(payload, "c", "a", "u")
            except ValueError as exc:
                is_result = not str(exc).startswith(("schema = ", "top-level value"))
            else:
                is_result = True
        assert is_result is case["is_result_document"]


class TestReleaseProvenanceFixtures:
    @pytest.mark.parametrize("case", _PROVENANCE_CASES)
    def test_collector_verdict(self, case):
        want = case["problem"]["message"] if case["problem"] else None
        assert cs.release_provenance_problem(case["release"]) == want


class TestStaffTeamSlug:
    def test_both_scripts_derive_the_contract_shape(self):
        # contract.StaffTeamSlug: ConfigRepoName + "-" + short + "-" + role.
        src = _CONTRACT_GO.read_text()
        body = re.search(
            r"func StaffTeamSlug\(shortName string, role StaffRole\) string \{\n\s*return ([^\n]+)\n\}",
            src,
        )
        assert body and body.group(1).replace(" ", "") == (
            'ConfigRepoName+"-"+shortName+"-"+string(role)'
        ), "contract.StaffTeamSlug shape changed; update both scripts and this test"
        for role in cs.STAFF_ROLES:
            expected = f"classroom50-cs-{role}"
            assert cs.staff_team_slug("cs", role) == expected
            assert pt.resolve_staff_team_slugs({}, "cs")[role] == expected


# The settings a service token needs. The Go constant and the rotate help must
# name all of them; the collect grant hint names only the two a grant 401/403
# can mean (see the tests below).
TOKEN_PERMISSION_PHRASES = (
    "All repositories",
    "Contents: Read and write",
    "Actions: Read and write",
    "Workflows: Read and write",
    "Administration: Read and write",
    "Members: Read",
)


class TestTokenPermissionGuidance:
    def _go_constant(self) -> str:
        src = _SERVICETOKEN_GO.read_text()
        block = re.search(
            r"const RequiredTokenPermissions = ((?:\s*\"[^\"]*\"\s*\+?)+)", src
        )
        assert block, "RequiredTokenPermissions not found in servicetoken.go"
        return "".join(re.findall(r'"([^"]*)"', block.group(1)))

    def test_go_constant_names_every_setting(self):
        text = self._go_constant()
        for phrase in TOKEN_PERMISSION_PHRASES:
            assert phrase in text

    def test_probe_and_init_remediation_name_every_permission(self):
        # probe-token's failure remediation and `gh teacher init`'s help are the
        # two other places a teacher is told what to grant when creating the
        # token; a permission added to the Go constant must reach both. Each is
        # narrowed to the one literal a teacher reads, so a phrase living
        # elsewhere in the file (a docstring, an unrelated message) can't
        # satisfy the check for it.
        probe_src = pathlib.Path(pt.__file__).read_text()
        init_src = (_REPO_ROOT / "cli" / "gh-teacher" / "init.go").read_text()
        probe_block = re.search(
            r'emit_error\(\n((?:\s*f?"[^"]*"\n)+)\s*\)\n\s*return 1',
            probe_src[probe_src.index("service token probe FAILED") - 200 :],
        )
        assert probe_block, "probe_token.py FAILED remediation literal not found"
        probe_text = " ".join(re.findall(r'f?"([^"]*)"', probe_block.group(1)))
        assert "service token probe FAILED" in probe_text
        start = init_src.rfind("\n", 0, init_src.index("Create a fine-grained personal access token"))
        end = init_src.index("\n", init_src.index("init validates the token", start))
        init_text = " ".join(re.findall(r'"([^"]*)"', init_src[start:end])).replace("\\n", " ")
        for phrase in TOKEN_PERMISSION_PHRASES[1:]:  # "All repositories" is phrased differently
            assert phrase in " ".join(probe_text.split()), phrase
            assert phrase in " ".join(init_text.split()), phrase

    def test_web_prefill_url_requests_every_permission(self):
        # The web app prefills the PAT creation form from buildServiceTokenUrl;
        # a permission added to the Go constant must be requested there too, or
        # a teacher following the link creates a token the pipeline rejects.
        src = (_REPO_ROOT / "web" / "src" / "pages" / "OrgSettingsPage.tsx").read_text()
        fn = re.search(
            r"function buildServiceTokenUrl\(.*?new URLSearchParams\(\{(.*?)\}\)", src, re.S
        )
        assert fn, "buildServiceTokenUrl URLSearchParams literal not found"
        params = dict(re.findall(r'^\s*(\w+):\s*"(\w+)",', fn.group(1), re.M))
        expected = {}
        for phrase in TOKEN_PERMISSION_PHRASES[1:]:
            name, _, access = phrase.partition(": ")
            expected[name.lower()] = "write" if access == "Read and write" else "read"
        assert {k: params.get(k) for k in expected} == expected

    def test_collect_grant_hint_names_the_settings_it_can_fix(self, monkeypatch, capsys):
        # The grant-failure hint names what a 401/403 on the staff grant means:
        # the token cannot reach the student repos, or cannot administer them.
        # Reuses the Go constant's spellings so the two never disagree.
        src = pathlib.Path(cs.__file__).read_text()
        hint = re.search(r"grant_hint = \(\n((?:\s*f?\"[^\"]*\"\n)+)", src)
        assert hint, "grant_hint literal not found in collect_scores.py"
        text = "".join(re.findall(r'"([^"]*)"', hint.group(1)))
        for phrase in ("All repositories", "Administration: Read and write"):
            assert phrase in text
            assert phrase in self._go_constant()


class TestHandWrittenTestsGuidance:
    """runner.py, materialize_tests.py and `gh teacher assignment test` each
    tell a teacher not to commit tests.json by hand and where tests belong.
    Pin the shared facts so one surface cannot start pointing elsewhere."""

    def _texts(self) -> dict[str, str]:
        mt_src = pathlib.Path(mt.__file__).read_text()
        mt_warning = re.search(
            r'print\(f"::warning::\{target\}: replaced by the tests((?:[^)]|\n)*?)\)', mt_src
        )
        assert mt_warning, "materialize_tests.py hand-committed tests.json warning not found"
        return {
            "runner": runner.HAND_WRITTEN_TESTS_HINT,
            "materialize_tests": mt_warning.group(0),
            "test_cmd.go": _TEST_CMD_GO.read_text(),
        }

    def test_every_surface_says_tests_json_is_generated_and_where_tests_live(self):
        for name, text in self._texts().items():
            flat = " ".join(text.split())
            assert "tests.json" in flat, name
            assert "generate" in flat, name
            assert "gh teacher assignment test" in flat or "assignment test" in flat, name
