# /// script
# requires-python = ">=3.11"
# dependencies = ["markdown-it-py==4.2.0"]
# ///
"""Check that local skills can be copied independently and that their callers still link to them."""

import argparse
import os
import subprocess
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import unquote, urlsplit

from markdown_it import MarkdownIt

SKILLS = Path(".agents/skills")
MARKDOWN = MarkdownIt().enable("table")
# Inspect even links the renderer would reject (e.g. file:).
MARKDOWN.validateLink = lambda _: True


class HTMLLinks(HTMLParser):
    def __init__(self):
        super().__init__()
        self.targets = []

    def handle_starttag(self, tag, attrs):
        self.targets.extend(value for key, value in attrs if key in {"href", "src"} and value)


def links(text):
    for block in MARKDOWN.parse(text):
        line = block.map[0] + 1 if block.map else 1
        for token in block.children or [block]:
            if token.type in {"link_open", "image"}:
                yield line, token.attrs["href" if token.type == "link_open" else "src"]
            elif token.type in {"html_inline", "html_block"}:
                html = HTMLLinks()
                html.feed(token.content)
                for target in html.targets:
                    yield line, target


def git(root, *args):
    return subprocess.check_output(["git", "-C", str(root), *args])


def repository(root):
    result = subprocess.run(
        ["git", "-C", str(root), "config", "--get", "remote.origin.url"],
        capture_output=True, text=True, check=False,
    )
    if result.returncode:
        return None
    origin = result.stdout.strip().removeprefix("git@github.com:")
    path = urlsplit(origin).path.strip("/").removesuffix(".git")
    parts = path.split("/")
    return tuple(part.lower() for part in parts) if len(parts) == 2 else None


def skill_for(path, skills):
    if path.is_relative_to(skills):
        parts = path.relative_to(skills).parts
        if len(parts) >= 2:
            return skills / parts[0]
    return None


def problem(root, source, href, skills, bundled, repo):
    skill = skill_for(source, skills)
    try:
        url = urlsplit(href)
    except ValueError:
        return "invalid link" if skill else None
    path = unquote(url.path)
    if url.scheme in {"http", "https"} or (url.netloc and not url.scheme):
        if not skill:
            return None
        if not url.hostname:
            return "use a relative skill link or an HTTP(S) source"
        if repo and url.hostname.lower() in {"github.com", "raw.githubusercontent.com"}:
            parts = path.lower().strip("/").split("/")
            if len(parts) >= 2 and (parts[0], parts[1].removesuffix(".git")) == repo:
                return "do not link to the hosting implementation repository from a portable skill"
        return None
    if url.scheme:
        return "use a relative skill link or an HTTP(S) source" if skill else None
    if not path:
        return None
    if "\\" in path or "\0" in path:
        return "use a portable relative path" if skill else None

    # A root-relative caller link is interpreted relative to Git's root.
    raw = Path(path)
    raw_target = root / path.lstrip("/") if raw.is_absolute() else root / source.parent / raw
    lexical = Path(os.path.normpath(raw_target))
    try:
        target = raw_target.resolve()
    except (OSError, RuntimeError, ValueError):
        return "unresolvable skill link" if skill or lexical.is_relative_to(root / skills) else None
    if skill:
        boundary = root / skill
        if raw.is_absolute() or not lexical.is_relative_to(boundary) or not target.is_relative_to(boundary):
            return "link to a relative file or directory inside this skill"
    elif not (lexical.is_relative_to(root / skills) or target.is_relative_to(root / skills)):
        return None
    if not (lexical.is_relative_to(root) and target.is_relative_to(root)):
        return "skill link escapes the repository"
    if not lexical.exists() or lexical.relative_to(root) not in bundled or target.relative_to(root) not in bundled:
        return "missing or unbundled skill link target; update the referring document"
    return None


def findings(root, skills=SKILLS, repo=None):
    if repo is None:
        repo = repository(root)
    if (root / skills).is_symlink():
        yield f"{skills}: skills directory must not be a symlink"
        return
    raw = git(root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
    listed = {Path(os.fsdecode(p)) for p in raw.split(b"\0") if p}
    files = {path for path in listed if (root / path).exists() or (root / path).is_symlink()}
    for path in sorted(files):
        if path.parent == skills and (root / path).is_symlink():
            yield f"{path}: skill package must not be a symlink"
    bundled = files | {parent for path in files for parent in path.parents}
    skill_dirs = {skill for path in files if (skill := skill_for(path, skills))}
    for skill in sorted(skill_dirs):
        entry = skill / "SKILL.md"
        if entry not in files or not (root / entry).is_file():
            yield f"{entry}: missing skill entry point"
    for source in sorted(files):
        if source.suffix.lower() != ".md" or not (root / source).is_file():
            continue
        if not (root / source).resolve().is_relative_to(root):
            if skill_for(source, skills):
                yield f"{source}: skill Markdown escapes the repository"
            continue
        if skill := skill_for(source, skills):
            if not (root / source).resolve().is_relative_to(root / skill):
                yield f"{source}: skill Markdown escapes its directory"
                continue
        for line, href in links((root / source).read_text(encoding="utf-8")):
            if message := problem(root, source, href, skills, bundled, repo):
                yield f"{source}:{line}: {message}: {href}"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--skills-dir", type=Path, default=SKILLS)
    parser.add_argument("--repository", help="Hosting GitHub owner/repo; defaults to origin")
    args = parser.parse_args()
    if args.skills_dir.is_absolute() or ".." in args.skills_dir.parts:
        parser.error("--skills-dir must be a repository-relative path")
    repo = tuple(args.repository.lower().split("/")) if args.repository else None
    if repo and (len(repo) != 2 or not all(repo)):
        parser.error("--repository must be owner/repo")
    root = Path(os.fsdecode(git(Path.cwd(), "rev-parse", "--show-toplevel").rstrip())).resolve()
    errors = list(findings(root, args.skills_dir, repo))
    if errors:
        raise SystemExit("\n".join(errors))


if __name__ == "__main__":
    main()
