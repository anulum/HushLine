# SPDX-License-Identifier: AGPL-3.0-or-later
# Commercial license available
# © Concepts 1996–2026 Miroslav Šotek. All rights reserved.
# © Code 2020–2026 Miroslav Šotek. All rights reserved.
# ORCID: 0009-0009-3560-0851
# Contact: www.anulum.li | protoscience@anulum.li
# HUSHLINE — policy tests for SECURITY.md, CITATION.cff, CHANGELOG.md, and REUSE.toml

"""Verify security policy, citation, changelog, and REUSE metadata stay aligned."""

from __future__ import annotations

import re
import tomllib
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]


def test_security_policy_documents_reporting_sla_and_consumer_verification() -> None:
    """SECURITY.md states supported versions, private contact, SLA, and verification."""
    text = (ROOT / "SECURITY.md").read_text(encoding="utf-8")

    assert "## Supported versions" in text
    assert "## Reporting a vulnerability" in text
    report_section = text.split("## Reporting a vulnerability", 1)[1].split("## ", 1)[0]
    assert "protoscience@anulum.li" in report_section
    assert "https://github.com/anulum/HushLine/security/advisories" in report_section
    assert "72 hours" in report_section
    assert "## Consumer-side artefact verification" in text
    assert "sha256sum --check" in text
    assert "## Reproducible build scope" in text
    assert "-trimpath" in text


def test_citation_and_changelog_agree_on_tagged_releases() -> None:
    """CITATION.cff matches the latest tagged release and CHANGELOG.md carries every tag."""
    citation = (ROOT / "CITATION.cff").read_text(encoding="utf-8")
    changelog = (ROOT / "CHANGELOG.md").read_text(encoding="utf-8")

    version_match = re.search(r"^version:\s*(\S+)\s*$", citation, re.MULTILINE)
    date_match = re.search(r'^date-released:\s*"([^"]+)"\s*$', citation, re.MULTILINE)
    assert version_match is not None
    assert date_match is not None
    version = version_match.group(1)
    date_released = date_match.group(1)

    assert version == "0.1.7"
    assert date_released == "2026-06-20"
    assert f"## [{version}] - {date_released}" in changelog

    for tag_heading in (
        "## [0.1.7] - 2026-06-20",
        "## [0.1.6] - 2026-06-20",
        "## [0.1.5] - 2026-06-20",
        "## [0.1.0] - 2026-05-31",
    ):
        assert tag_heading in changelog, tag_heading


def test_reuse_toml_covers_python_requirements_files() -> None:
    """REUSE.toml annotates Python lock inputs and hash-locked requirements."""
    data = tomllib.loads((ROOT / "REUSE.toml").read_text(encoding="utf-8"))
    annotations = data.get("annotations", [])
    covered: set[str] = set()
    for entry in annotations:
        path = entry.get("path")
        if isinstance(path, str):
            covered.add(path)
        elif isinstance(path, list):
            covered.update(str(item) for item in path)

    assert "cores/core-python/requirements/*.in" in covered
    assert "cores/core-python/requirements/*.txt" in covered


def test_go_module_path_matches_canonical_repository() -> None:
    """go.mod declares the canonical github.com/anulum/HushLine module path."""
    go_mod = (ROOT / "go.mod").read_text(encoding="utf-8")
    citation = (ROOT / "CITATION.cff").read_text(encoding="utf-8")

    mod_match = re.search(r"^module\s+(\S+)\s*$", go_mod, re.MULTILINE)
    repo_match = re.search(r'^repository-code:\s*"https://([^"]+)"\s*$', citation, re.MULTILINE)
    assert mod_match is not None
    assert repo_match is not None
    assert mod_match.group(1) == "github.com/anulum/HushLine"
    assert mod_match.group(1) == repo_match.group(1)

    for go_file in sorted((ROOT / "cmd").rglob("*.go")) + sorted((ROOT / "pkg").rglob("*.go")):
        text = go_file.read_text(encoding="utf-8")
        assert "github.com/local/hushline" not in text, go_file


def test_node_tsconfig_and_dependabot_ready_for_typescript_7() -> None:
    """Node tsconfig uses nodenext resolution and Dependabot no longer ignores typescript majors."""
    raw_tsconfig = (ROOT / "cores" / "core-node" / "tsconfig.json").read_text(encoding="utf-8")
    # Strip single-line SPDX comments before parsing JSON.
    json_body = "\n".join(
        line for line in raw_tsconfig.splitlines() if not line.lstrip().startswith("//")
    )
    import json

    tsconfig = json.loads(json_body)
    compiler = tsconfig["compilerOptions"]
    assert compiler["module"] == "nodenext"
    assert compiler["moduleResolution"] == "nodenext"

    dependabot = (ROOT / ".github" / "dependabot.yml").read_text(encoding="utf-8")
    assert 'dependency-name: "@types/node"' in dependabot
    assert "dependency-name: typescript" not in dependabot


def test_python_pyproject_uses_pep639_spdx_license_and_readme_uses_no_isolation() -> None:
    """pyproject.toml uses PEP 639 SPDX license syntax and core-python README matches --no-isolation."""
    pyproject = tomllib.loads(
        (ROOT / "cores" / "core-python" / "pyproject.toml").read_text(encoding="utf-8")
    )
    project = pyproject["project"]
    assert project["license"] == "AGPL-3.0-or-later"
    classifiers = project.get("classifiers", [])
    assert not any(str(item).startswith("License ::") for item in classifiers)
    requires = pyproject["build-system"]["requires"]
    assert "setuptools>=77.0" in requires

    readme = (ROOT / "cores" / "core-python" / "README.md").read_text(encoding="utf-8")
    assert "python -m pip install --require-hashes -r requirements/dev.txt" in readme
    build_lines = [line.strip() for line in readme.splitlines() if "python -m build" in line]
    assert build_lines == ["python -m build --no-isolation"]
