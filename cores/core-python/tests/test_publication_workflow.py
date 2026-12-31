# SPDX-License-Identifier: AGPL-3.0-or-later
# Commercial license available
# © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
# © Code 2020–2026 Miroslav Šotek. All rights reserved.
# ORCID: 0009-0009-3560-0851
# Contact: www.anulum.li | protoscience@anulum.li
# HUSHLINE — the Python package is published by approval and without a stored token

"""Only the job behind the approval may publish, and only what the build job recorded.

The two scripts that decide about a release run here as they stand in the workflow.
"""

from __future__ import annotations

import re
import subprocess
import textwrap
import tomllib
from hashlib import sha256
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
WORKFLOWS = ROOT / ".github" / "workflows"
PUBLISH = (WORKFLOWS / "publish-python-core.yml").read_text(encoding="utf-8")


def _jobs(text: str) -> dict[str, str]:
    """Return the text of every job of a workflow by its name."""
    parts = re.split(r"^  ([\w-]+):\n", text.split("\njobs:\n", 1)[1], flags=re.MULTILINE)
    return dict(zip(parts[1::2], parts[2::2], strict=True))


def _script(name: str) -> str:
    """Return the shell script of one step of the publishing workflow."""
    step = PUBLISH.split(f"- name: {name}\n", 1)[1].split("\n      - name: ", 1)[0]
    return textwrap.dedent(step.split("run: |\n", 1)[1])


def _run(script: str, folder: Path, **env: str) -> int:
    """Run a step the way the hosted machine does, and return its exit status."""
    command = ["bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", script]
    env["PATH"] = "/usr/bin:/bin"
    done = subprocess.run(command, cwd=folder, env=env, capture_output=True, check=False)
    return done.returncode


def test_only_the_job_behind_the_approval_may_publish() -> None:
    jobs = _jobs(PUBLISH)
    assert list(jobs) == ["build", "publish"]
    assert "id-token" not in jobs["build"]
    assert "gh-action-pypi-publish" not in jobs["build"]
    assert "    needs: build\n" in jobs["publish"]
    assert "    environment: pypi\n" in jobs["publish"]
    assert "    permissions:\n      id-token: write\n    steps:\n" in jobs["publish"]


def test_no_token_is_stored_and_only_a_release_starts_the_workflow() -> None:
    assert "secrets." not in PUBLISH
    assert "password:" not in PUBLISH
    assert "skip-existing" not in PUBLISH
    assert "\non:\n  release:\n    types:\n      - published\n\npermissions:\n" in PUBLISH
    assert "startsWith(github.event.release.tag_name, 'python-core-v')" in PUBLISH


def test_the_tag_has_to_name_the_version_of_the_package() -> None:
    script = _script("Compare the tag with the version of the package")
    folder = ROOT / "cores" / "core-python"
    project = tomllib.loads((folder / "pyproject.toml").read_text(encoding="utf-8"))["project"]
    script = script.replace("$(python ", "$(python3 ")
    assert _run(script, folder, RELEASE_TAG=f"python-core-v{project['version']}") == 0
    assert _run(script, folder, RELEASE_TAG="python-core-v0.0.0") == 1
    assert _run(script, folder, RELEASE_TAG="") == 1


def test_a_changed_an_extra_and_a_missing_file_stop_the_publication(tmp_path: Path) -> None:
    script = _script("Verify every digest and that no other file came along")
    wheel, source = "hushline-1.0-py3-none-any.whl", "hushline-1.0.tar.gz"

    def received(case: str) -> Path:
        release = tmp_path / case / "release"
        release.mkdir(parents=True)
        lines = []
        for name in (wheel, source):
            (release / name).write_bytes(name.encode())
            lines.append(f"{sha256(name.encode()).hexdigest()}  {name}\n")
        (release / "SHA256SUMS").write_text("".join(lines), encoding="utf-8")
        return release

    good = received("good")
    assert _run(script, good) == 0
    assert sorted(path.name for path in (good.parent / "dist").iterdir()) == [wheel, source]

    changed = received("changed")
    (changed / wheel).write_bytes(b"other content")
    extra = received("extra")
    (extra / "hushline-1.0-py2-none-any.whl").write_bytes(b"nobody recorded this")
    missing = received("missing")
    (missing / source).unlink()
    for release in (changed, extra, missing):
        assert _run(script, release) != 0, release.parent.name
        assert not (release.parent / "dist").exists(), release.parent.name


def test_every_job_names_a_limit_against_hanging() -> None:
    seen = 0
    for path in sorted(WORKFLOWS.glob("*.yml")):
        for name, job in _jobs(path.read_text(encoding="utf-8")).items():
            limit = re.search(r"^    timeout-minutes: (\d+)$", job, flags=re.MULTILINE)
            assert limit is not None, f"{path.name}:{name} may hang for six hours"
            assert 5 <= int(limit[1]) < 360
            seen += 1
    assert seen >= 9
