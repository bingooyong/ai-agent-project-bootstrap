"""Measure static declarations on four versioned, locally installed public project trees."""
import argparse
from collections import Counter
from datetime import datetime, timezone
from hashlib import sha256
import json
import os
from pathlib import Path
import platform
import subprocess
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parents[1]
OFFLINE = {"GOPROXY": "off", "GOSUMDB": "off", "GOTOOLCHAIN": "local", "GOWORK": "off"}
KINDS = {"language", "framework", "database", "test_tool"}
# Ground truth from independently reading the specified package manifests.
SAMPLES = [
    ("spf13/pflag v1.0.10", "mod_cache", "github.com/spf13/pflag@v1.0.10", "go.mod",
     "16c6dfc0eb58eb3c9113ce197d460c6725c647e4688ac26d31c8ed69f1ebbc68",
     ["language/go#module"]),
    ("nodejs/gyp-next 0.21.1", "npm_root", "npm/node_modules/node-gyp/gyp", "pyproject.toml",
     "cba46c0ef4d1f15691b7c20e187c9e4c4dab29f037f5b5bfe5414153849a694c",
     ["language/python#project/build-system", "test_tool/pytest#project.optional-dependencies.dev:line:31"]),
    ("mermaid-js/mermaid-cli 11.15.0", "npm_root", "@mermaid-js/mermaid-cli", "package.json",
     "a8b7fb3e80ca9ee44c85202963664dbdc34f7e85874bd69e2f2b5851bd7794ed",
     ["language/javascript#/", "language/typescript#/devDependencies/typescript", "test_tool/jest#/devDependencies/jest"]),
    ("dvajs/dva-cli 0.10.1 app template", "npm_root", "dva-cli/boilerplates/app", "package.json",
     "b90b56aa347ec714a57b828ca70088b90206428d8f02bcd8e95dd4212244bd1b",
     ["language/javascript#/", "framework/react#/dependencies/react", "framework/react#/dependencies/react-dom"]),
]


def digest(path):
    return sha256(path.read_bytes()).hexdigest()


def source_digest():
    tree = {}
    for base in ["cmd", "internal"]:
        for path in (ROOT / base).rglob("*"):
            if path.suffix in (".go", ".md") and path.is_file():
                tree[str(path.relative_to(ROOT))] = digest(path)
    for name in ["go.mod", "go.sum", "scripts/verify_real_projects.py"]:
        tree[name] = digest(ROOT / name)
    return sha256(json.dumps(tree, sort_keys=True).encode()).hexdigest()


def run(argv):
    return subprocess.run(argv, cwd=ROOT, env=os.environ | OFFLINE, text=True,
                          capture_output=True, timeout=120)


def sample(binary, base, spec):
    name, _, relative, manifest, pinned, truths = spec
    project = base / relative
    if digest(project / manifest) != pinned:
        raise ValueError(f"{name} manifest differs from the reviewed snapshot")
    proc = run([str(binary), "scan", str(project), "--format", "json"])
    report = json.loads(proc.stdout)
    profile = report["data"]
    expected = Counter(f"{manifest}:{truth}" for truth in truths)
    observed = Counter()
    bad_digests = []
    for fact in profile["facts"]:
        if fact["kind"] in KINDS:
            for source in fact["evidence"]:
                label = f"{source['path']}:{fact['kind']}/{fact['name']}#{source['pointer']}"
                observed[label] += 1
                if source["path"] != manifest or source["sha256"] != pinned or fact["status"] != "declared":
                    bad_digests.append(label)
    execution = report["command_execution"] == "NOT_RUN" and all(
        cmd["execution_status"] == "NOT_RUN" for cmd in profile["commands"])
    misses = sorted((expected - observed).elements())
    extras = sorted((observed - expected).elements())
    ok = (not misses and not extras and not bad_digests and execution
          and report["operation_status"] == profile["coverage"]["status"] == "complete"
          and proc.returncode == report["exit_code"] == 0 and profile["inputs"].get(manifest) == pinned
          and digest(project / manifest) == pinned)
    return {"package": name, "tree": relative, "manifest": manifest, "manifest_sha256": pinned,
            "command": ["ombp", "scan", str(project), "--format", "json"], "expected": sorted(expected.elements()),
            "observed": sorted(observed.elements()), "matched": sum((expected & observed).values()),
            "missing": misses, "extra": extras, "bad_source_or_status": bad_digests,
            "cli_exit": proc.returncode, "all_commands_not_run": execution,
            "coverage": profile["coverage"], "unknown_items": profile["unknown_items"],
            "findings": report["findings"], "inputs": profile["inputs"], "stderr": proc.stderr, "pass": ok}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--out", type=Path, required=True, help="fresh evidence directory")
    parser.add_argument("--mod-cache", type=Path, required=True)
    parser.add_argument("--npm-root", type=Path, required=True)
    args = parser.parse_args()
    args.out.mkdir(parents=True, exist_ok=False)
    results = {"status": "FAIL", "environment": OFFLINE, "platform": platform.platform(),
               "go_version": run(["go", "version"]).stdout.strip(),
               "started_at": datetime.now(timezone.utc).isoformat(),
               "source_before": source_digest(), "samples": [],
               "scope": "Exact language, framework, database and test-tool evidence occurrences in four selected local public distribution trees. Results apply only to these snapshots."}
    try:
        with TemporaryDirectory() as temp:
            binary = Path(temp) / "ombp"
            cmd = ["go", "build", "-trimpath", "-o", str(binary), "./cmd/ombp"]
            build = run(cmd)
            results["build"] = {"command": cmd, "exit_code": build.returncode, "stderr": build.stderr}
            build.check_returncode()
            results["binary_sha256"] = digest(binary)
            for spec in SAMPLES:
                results["samples"].append(sample(binary, getattr(args, spec[1]), spec))
        results["source_after"] = source_digest()
        results["source_stable"] = results["source_before"] == results["source_after"]
        if results["source_stable"] and all(s["pass"] for s in results["samples"]):
            results["status"] = "PASS"
    finally:
        (args.out / "results.json").write_text(json.dumps(results, indent=2) + "\n", encoding="utf-8")
    print(results["status"], [(s["package"], s["matched"]) for s in results["samples"]])
    return int(results["status"] != "PASS")


if __name__ == "__main__":
    raise SystemExit(main())
