#!/usr/bin/env python3
"""Create or compare a read-only SHA256 manifest for the D5 real library."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
from pathlib import Path
import sys
from datetime import datetime, timezone

CHUNK = 4 * 1024 * 1024
SCHEMA = 1


def utc_now() -> str:
    return datetime.now(timezone.utc).isoformat()


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        while block := stream.read(CHUNK):
            digest.update(block)
    return digest.hexdigest()


def hash_update(digest, value: str) -> None:
    raw = value.encode("utf-8", "surrogatepass")
    digest.update(len(raw).to_bytes(8, "little"))
    digest.update(raw)


def create_manifest(library: Path) -> dict:
    root = library.resolve(strict=True)
    if not root.is_dir():
        raise ValueError(f"library is not a directory: {root}")

    entries: list[dict] = []

    def visit(directory: Path) -> None:
        with os.scandir(directory) as children:
            ordered = sorted(children, key=lambda item: item.name.casefold())
        for child in ordered:
            path = Path(child.path)
            relative = path.relative_to(root).as_posix()
            if child.is_dir(follow_symlinks=False):
                visit(path)
                continue
            before = child.stat(follow_symlinks=False)
            if child.is_symlink():
                target = os.readlink(path)
                digest = hashlib.sha256(target.encode("utf-8", "surrogatepass")).hexdigest()
                kind = "symlink"
            elif child.is_file(follow_symlinks=False):
                digest = sha256_file(path)
                kind = "file"
            else:
                raise ValueError(f"unsupported library entry: {relative}")
            after = child.stat(follow_symlinks=False)
            if (before.st_size, before.st_mtime_ns) != (after.st_size, after.st_mtime_ns):
                raise RuntimeError(f"library entry changed while hashing: {relative}")
            entry = {
                "relative_path": relative,
                "kind": kind,
                "size": after.st_size,
                "mtime_ns": after.st_mtime_ns,
                "sha256": digest,
            }
            if kind == "symlink":
                entry["target"] = target
            entries.append(entry)

    visit(root)
    entries.sort(key=lambda entry: entry["relative_path"])
    file_set = hashlib.sha256()
    content = hashlib.sha256()
    for entry in entries:
        hash_update(file_set, entry["relative_path"])
        hash_update(content, entry["relative_path"])
        hash_update(content, entry["kind"])
        hash_update(content, str(entry["size"]))
        hash_update(content, str(entry["mtime_ns"]))
        hash_update(content, entry["sha256"])
        if "target" in entry:
            hash_update(content, entry["target"])
    regular_files = sum(entry["kind"] == "file" for entry in entries)
    return {
        "schema": SCHEMA,
        "created_utc": utc_now(),
        "library_root": str(root),
        "file_count": len(entries),
        "regular_file_count": regular_files,
        "total_bytes": sum(entry["size"] for entry in entries),
        "file_set_sha256": file_set.hexdigest(),
        "content_sha256": content.hexdigest(),
        "entries": entries,
    }


def write_json(path: Path, value: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_name(path.name + ".tmp")
    temporary.write_text(json.dumps(value, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    os.replace(temporary, path)


def compare_manifests(before: dict, after: dict) -> dict:
    if before.get("schema") != SCHEMA or after.get("schema") != SCHEMA:
        raise ValueError("unsupported manifest schema")
    if before.get("library_root") != after.get("library_root"):
        raise ValueError("manifest roots differ")
    old = {entry["relative_path"]: entry for entry in before["entries"]}
    new = {entry["relative_path"]: entry for entry in after["entries"]}
    old_paths, new_paths = set(old), set(new)
    added = sorted(new_paths - old_paths)
    removed = sorted(old_paths - new_paths)
    changed_hash: list[dict] = []
    changed_mtime: list[dict] = []
    changed_size: list[dict] = []
    changed_kind_or_target: list[dict] = []
    unchanged: list[str] = []
    for relative in sorted(old_paths & new_paths):
        left, right = old[relative], new[relative]
        if left.get("kind") != right.get("kind") or left.get("target") != right.get("target"):
            changed_kind_or_target.append({"path": relative, "before": left, "after": right})
        if left.get("sha256") != right.get("sha256"):
            changed_hash.append({"path": relative, "before": left.get("sha256"), "after": right.get("sha256")})
        if left.get("mtime_ns") != right.get("mtime_ns"):
            changed_mtime.append({"path": relative, "before": left.get("mtime_ns"), "after": right.get("mtime_ns")})
        if left.get("size") != right.get("size"):
            changed_size.append({"path": relative, "before": left.get("size"), "after": right.get("size")})
        if left == right:
            unchanged.append(relative)
    same_file_set = not added and not removed and before["file_set_sha256"] == after["file_set_sha256"]
    identical = same_file_set and not any((changed_hash, changed_mtime, changed_size, changed_kind_or_target))
    return {
        "schema": SCHEMA,
        "compared_utc": utc_now(),
        "library_root": before["library_root"],
        "before_created_utc": before["created_utc"],
        "after_created_utc": after["created_utc"],
        "before_file_count": before["file_count"],
        "after_file_count": after["file_count"],
        "before_total_bytes": before["total_bytes"],
        "after_total_bytes": after["total_bytes"],
        "same_file_set": same_file_set,
        "identical": identical,
        "verdict": "PASS" if identical else "FAIL",
        "unchanged_count": len(unchanged),
        "added": added,
        "removed": removed,
        "changed_hash": changed_hash,
        "changed_mtime_ns": changed_mtime,
        "changed_size": changed_size,
        "changed_kind_or_target": changed_kind_or_target,
        "before_file_set_sha256": before["file_set_sha256"],
        "after_file_set_sha256": after["file_set_sha256"],
        "before_content_sha256": before["content_sha256"],
        "after_content_sha256": after["content_sha256"],
    }


def write_report(path: Path, comparison: dict) -> None:
    lines = [
        "# D5 real-library comparison",
        "",
        f"Verdict: **{comparison['verdict']}**",
        "",
        f"- Root: `{comparison['library_root']}`",
        f"- Same file set: `{comparison['same_file_set']}`",
        f"- Files: {comparison['before_file_count']} before / {comparison['after_file_count']} after",
        f"- Bytes: {comparison['before_total_bytes']} before / {comparison['after_total_bytes']} after",
        f"- Added / removed: {len(comparison['added'])} / {len(comparison['removed'])}",
        f"- Hash / mtime / size changes: {len(comparison['changed_hash'])} / {len(comparison['changed_mtime_ns'])} / {len(comparison['changed_size'])}",
        f"- File-set SHA256: `{comparison['before_file_set_sha256']}` / `{comparison['after_file_set_sha256']}`",
        "",
        "Any addition, removal, hash, mtime, or size change is a failure, not noise.",
        "",
    ]
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text("\n".join(lines), encoding="utf-8")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    subparsers = parser.add_subparsers(dest="command", required=True)
    create = subparsers.add_parser("create", help="hash every library entry")
    create.add_argument("--library", type=Path, required=True)
    create.add_argument("--output", type=Path, required=True)
    compare = subparsers.add_parser("compare", help="compare two manifests")
    compare.add_argument("--before", type=Path, required=True)
    compare.add_argument("--after", type=Path, required=True)
    compare.add_argument("--output", type=Path, required=True)
    compare.add_argument("--report", type=Path)
    args = parser.parse_args()
    if args.command == "create":
        manifest = create_manifest(args.library)
        write_json(args.output, manifest)
        print(json.dumps({key: manifest[key] for key in ("library_root", "file_count", "total_bytes", "file_set_sha256", "content_sha256")}))
        return 0
    before = json.loads(args.before.read_text(encoding="utf-8"))
    after = json.loads(args.after.read_text(encoding="utf-8"))
    comparison = compare_manifests(before, after)
    write_json(args.output, comparison)
    report = args.report or args.output.with_suffix(".md")
    write_report(report, comparison)
    print(json.dumps({key: comparison[key] for key in ("verdict", "same_file_set", "identical", "before_file_count", "after_file_count")}))
    return 0 if comparison["identical"] else 1


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as error:
        print(f"library manifest failed: {error}", file=sys.stderr)
        raise SystemExit(2)
