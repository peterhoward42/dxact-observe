#!/usr/bin/env python3
"""Run PCH adoption phases in fresh Cursor agent sessions.

Examples:
  scripts/run_pch_adoption.py --preflight
  scripts/run_pch_adoption.py
  scripts/run_pch_adoption.py --start-phase 2 --end-phase 5

The runner is sequential and fail-fast. It never commits, pushes, or deploys.
Phases 6, 8, and 10 are manual checkpoints: the runner stops before an
unfinished checkpoint and can continue past one after its plan heading is
marked ``— DONE``.
"""

from __future__ import annotations

import argparse
import os
import shutil
import subprocess
import sys
import tempfile
from dataclasses import dataclass, field
from datetime import UTC, datetime
from pathlib import Path

SCRIPT_PATH = Path(__file__).resolve()
OBSERVE_ROOT = SCRIPT_PATH.parent.parent
WORKSPACE_ROOT = OBSERVE_ROOT.parent
DRAW_ROOT = WORKSPACE_ROOT / "dxact-draw"
WASM_ROOT = WORKSPACE_ROOT / "dxact-wasm"
PLAN_PATH = OBSERVE_ROOT / "docs/planning/pch-adoption/implementation-plan.md"
PROTECTED_LOG = WASM_ROOT / "docs/log.txt"
LOG_ROOT = (
    Path(tempfile.gettempdir()) / "dxact-observe-pch-adoption-phase-logs"
)
SENTINEL_PREFIX = "PCH_PHASE_RUNNER"


@dataclass(frozen=True)
class Phase:
    number: int
    name: str
    exit_gates: list[tuple[list[str], Path]] = field(default_factory=list)
    manual_checkpoint: bool = False


PHASES: dict[int, Phase] = {
    1: Phase(
        1,
        "Freeze the first query and event contract",
        [(["make", "test"], OBSERVE_ROOT), (["npm", "test"], DRAW_ROOT)],
    ),
    2: Phase(
        2,
        "Add storage reads and the public event API",
        [(["make", "test"], OBSERVE_ROOT)],
    ),
    3: Phase(
        3,
        "Complete the ingest HTTP contract",
        [(["make", "test"], OBSERVE_ROOT), (["make", "verify"], OBSERVE_ROOT)],
    ),
    4: Phase(
        4,
        "Build the Svelte analysis vertical slice",
        [(["make", "verify"], OBSERVE_ROOT)],
    ),
    5: Phase(
        5,
        "Complete the Cloud Run build and add GCS persistence",
        [
            (["make", "test"], OBSERVE_ROOT),
            (["make", "verify"], OBSERVE_ROOT),
            (["make", "cloud-build-check"], OBSERVE_ROOT),
            (["make", "smoke-preflight-local"], OBSERVE_ROOT),
        ],
    ),
    6: Phase(
        6,
        "Deploy and verify dxact-observe",
        manual_checkpoint=True,
    ),
    7: Phase(
        7,
        "Implement the DrawExact event client",
        [(["npm", "test"], DRAW_ROOT), (["npm", "run", "build"], DRAW_ROOT)],
    ),
    8: Phase(
        8,
        "Verify real DrawExact traffic",
        manual_checkpoint=True,
    ),
    9: Phase(
        9,
        "Remove superseded telemetry code",
        [
            (["make", "allnative"], WASM_ROOT),
            (["make", "exportwasm"], WASM_ROOT),
            (["npm", "test"], DRAW_ROOT),
            (["npm", "run", "build"], DRAW_ROOT),
            (["make", "verify"], OBSERVE_ROOT),
        ],
    ),
    10: Phase(
        10,
        "Production deployment and infrastructure handoff",
        manual_checkpoint=True,
    ),
}

REPOSITORIES = {
    "dxact-observe": (OBSERVE_ROOT, "main"),
    "dxact-draw": (DRAW_ROOT, "observe-pch"),
    "dxact-wasm": (WASM_ROOT, "observe-pch"),
}


@dataclass(frozen=True)
class ProtectedState:
    contents: bytes | None
    status: bytes
    unstaged_diff: bytes
    staged_diff: bytes


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description=(
            "Run PCH adoption plan phases with one fresh Cursor agent session "
            "per automated phase."
        ),
    )
    parser.add_argument(
        "--start-phase",
        type=int,
        default=min(PHASES),
        choices=sorted(PHASES),
        help="First phase to run (default: %(default)s).",
    )
    parser.add_argument(
        "--end-phase",
        type=int,
        default=max(PHASES),
        choices=sorted(PHASES),
        help="Last phase to run (default: %(default)s).",
    )
    parser.add_argument(
        "--agent-bin",
        default="agent",
        help="Cursor headless CLI binary (default: %(default)s).",
    )
    parser.add_argument(
        "--preflight",
        action="store_true",
        help=(
            "Verify the plan and all three repositories, then exit without "
            "starting an agent."
        ),
    )
    return parser.parse_args()


def git_output(root: Path, *args: str) -> bytes:
    result = subprocess.run(
        ["git", *args],
        cwd=root,
        capture_output=True,
    )
    if result.returncode != 0:
        detail = result.stderr.decode(errors="replace").strip()
        raise SystemExit(f"git {' '.join(args)} failed in {root}: {detail}")
    return result.stdout


def protected_state() -> ProtectedState:
    relative_path = str(PROTECTED_LOG.relative_to(WASM_ROOT))
    contents = PROTECTED_LOG.read_bytes() if PROTECTED_LOG.exists() else None
    return ProtectedState(
        contents=contents,
        status=git_output(
            WASM_ROOT, "status", "--porcelain=v1", "-z", "--", relative_path
        ),
        unstaged_diff=git_output(
            WASM_ROOT, "diff", "--binary", "--", relative_path
        ),
        staged_diff=git_output(
            WASM_ROOT, "diff", "--cached", "--binary", "--", relative_path
        ),
    )


def assert_protected_log_unchanged(expected: ProtectedState) -> None:
    if protected_state() != expected:
        raise SystemExit(
            f"Protected pre-existing change was altered: {PROTECTED_LOG}"
        )


def ensure_plan_exists() -> None:
    if not PLAN_PATH.is_file():
        raise SystemExit(f"Plan file not found: {PLAN_PATH}")


def preflight_repositories() -> ProtectedState:
    ensure_plan_exists()
    protected = protected_state()
    for name, (root, expected_branch) in REPOSITORIES.items():
        if not root.is_dir():
            raise SystemExit(f"Repository not found: {root}")
        branch = git_output(root, "branch", "--show-current").decode().strip()
        if branch != expected_branch:
            raise SystemExit(
                f"{name} is on {branch or 'detached HEAD'}, expected "
                f"{expected_branch}."
            )
        changes = git_output(root, "status", "--short").decode().splitlines()
        summary = ", ".join(changes) if changes else "clean"
        print(f"[pch-runner] {name}: {expected_branch}; {summary}")
    assert_protected_log_unchanged(protected)
    print(f"[pch-runner] protected change preserved: {PROTECTED_LOG}")
    print("[pch-runner] repository preflight passed")
    return protected


def run_checked(
    command: list[str],
    *,
    cwd: Path,
    log_path: Path,
    description: str,
) -> subprocess.CompletedProcess[str]:
    print(f"[pch-runner] {description}")
    result = subprocess.run(
        command,
        cwd=cwd,
        text=True,
        capture_output=True,
    )
    log_path.parent.mkdir(parents=True, exist_ok=True)
    log_path.write_text(
        "\n".join(
            [
                f"# description: {description}",
                f"# cwd: {cwd}",
                f"# command: {' '.join(command)}",
                f"# exit_code: {result.returncode}",
                "",
                "## stdout",
                result.stdout,
                "",
                "## stderr",
                result.stderr,
                "",
            ]
        ),
        encoding="utf-8",
    )
    if result.stdout:
        print(result.stdout, end="" if result.stdout.endswith("\n") else "\n")
    if result.stderr:
        print(
            result.stderr,
            file=sys.stderr,
            end="" if result.stderr.endswith("\n") else "\n",
        )
    return result


def preflight_agent(agent_bin: str, log_dir: Path) -> None:
    if shutil.which(agent_bin) is None:
        raise SystemExit(f"`{agent_bin}` is not on PATH.")
    result = run_checked(
        [
            agent_bin,
            "--print",
            "--trust",
            "--workspace",
            str(WORKSPACE_ROOT),
            "Reply exactly with AUTH_OK.",
        ],
        cwd=WORKSPACE_ROOT,
        log_path=log_dir / "preflight-agent.log",
        description="Verify Cursor headless authentication",
    )
    if result.returncode != 0 or "AUTH_OK" not in result.stdout:
        raise SystemExit(
            "Cursor headless authentication failed; see "
            f"{log_dir / 'preflight-agent.log'}."
        )


def build_phase_prompt(phase: Phase) -> str:
    return f"""Proceed with Phase {phase.number} of
`dxact-observe/docs/planning/pch-adoption/implementation-plan.md`.

Read the plan and its working brief first. Treat the plan as the source of
truth. Implement Phase {phase.number} completely and run every part of its exit
gate. Mark its heading `— DONE` only after the gate passes.

Do not begin another phase. Do not commit, push, or deploy. Preserve every
pre-existing change, especially `dxact-wasm/docs/log.txt`; do not stage or
modify that file. Work across the three sibling repositories only where this
phase requires it.

Final response requirements:
- Start with `{SENTINEL_PREFIX}: PHASE_{phase.number}_COMPLETE`.
- State what changed and every exit-gate check that passed.
"""


def phase_heading(phase_number: int) -> str:
    prefixes = (f"### {phase_number}.", f"## {phase_number}.")
    for line in PLAN_PATH.read_text(encoding="utf-8").splitlines():
        if line.startswith(prefixes):
            return line
    return ""


def phase_is_done(phase_number: int) -> bool:
    heading = phase_heading(phase_number)
    return "— DONE" in heading or "- DONE" in heading


def assert_phase_done(phase_number: int) -> None:
    heading = phase_heading(phase_number)
    if not heading:
        raise SystemExit(f"Phase {phase_number} heading not found in {PLAN_PATH}.")
    if not phase_is_done(phase_number):
        raise SystemExit(f"Phase {phase_number} is not marked `— DONE`.")


def run_phase(
    agent_bin: str,
    phase: Phase,
    log_dir: Path,
    protected: ProtectedState,
) -> None:
    log_path = log_dir / f"phase-{phase.number}.log"
    result = run_checked(
        [
            agent_bin,
            "--print",
            "--trust",
            "--force",
            "--workspace",
            str(WORKSPACE_ROOT),
            build_phase_prompt(phase),
        ],
        cwd=WORKSPACE_ROOT,
        log_path=log_path,
        description=f"Run phase {phase.number}: {phase.name}",
    )
    assert_protected_log_unchanged(protected)
    if result.returncode != 0:
        raise SystemExit(f"Phase {phase.number} failed; see {log_path}.")
    sentinel = f"{SENTINEL_PREFIX}: PHASE_{phase.number}_COMPLETE"
    if sentinel not in result.stdout:
        raise SystemExit(f"Phase {phase.number} output omitted `{sentinel}`.")
    assert_phase_done(phase.number)


def run_exit_gates(
    phase: Phase,
    log_dir: Path,
    protected: ProtectedState,
) -> None:
    for index, (command, cwd) in enumerate(phase.exit_gates, start=1):
        log_path = log_dir / f"phase-{phase.number}-gate-{index}.log"
        result = run_checked(
            command,
            cwd=cwd,
            log_path=log_path,
            description=(
                f"Phase {phase.number} exit gate {index}: {' '.join(command)}"
            ),
        )
        assert_protected_log_unchanged(protected)
        if result.returncode != 0:
            raise SystemExit(
                f"Phase {phase.number} exit gate {index} failed; see {log_path}."
            )


def new_log_dir() -> Path:
    stamp = datetime.now(UTC).strftime("%Y%m%dT%H%M%SZ")
    path = LOG_ROOT / f"{stamp}-{os.getpid()}"
    path.mkdir(parents=True, exist_ok=False)
    return path


def main() -> int:
    args = parse_args()
    if args.start_phase > args.end_phase:
        raise SystemExit("--start-phase must be less than or equal to --end-phase.")

    protected = preflight_repositories()
    if args.preflight:
        return 0

    log_dir = new_log_dir()
    print(f"[pch-runner] logs: {log_dir}")
    preflight_agent(args.agent_bin, log_dir)
    assert_protected_log_unchanged(protected)

    for number in range(args.start_phase, args.end_phase + 1):
        phase = PHASES[number]
        if phase.manual_checkpoint:
            if phase_is_done(number):
                print(f"[pch-runner] manual phase {number} is already DONE")
                continue
            raise SystemExit(
                f"Phase {number} is a manual checkpoint. Stopping before it; "
                "complete it with Pete's explicit authorisation, then mark its "
                "heading `— DONE` before resuming the runner."
            )
        run_phase(args.agent_bin, phase, log_dir, protected)
        run_exit_gates(phase, log_dir, protected)
        print(f"[pch-runner] phase {number} passed")

    print("[pch-runner] all selected phases passed")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
