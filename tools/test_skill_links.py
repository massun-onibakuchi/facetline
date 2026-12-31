# /// script
# requires-python = ">=3.11"
# dependencies = ["markdown-it-py==4.2.0"]
# ///
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

sys.dont_write_bytecode = True

from check_skill_links import findings


class SkillLinksTest(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name).resolve()
        subprocess.run(["git", "init", "-q", str(self.root)], check=True)
        self.skill = ".agents/skills/portable"

    def write(self, path, content=""):
        file = self.root / path
        file.parent.mkdir(parents=True, exist_ok=True)
        file.write_text(content, encoding="utf-8")
        return file

    def errors(self):
        return list(findings(self.root, repo=("example", "project")))

    def test_portable_skill_supports_assets_scripts_references_and_external_sources(self):
        self.write(self.skill + "/SKILL.md", """
[reference][ref]
[ref]: references/guide%20one.md#section
[script](scripts/run.py)
![image](assets/figure.png)
<a href="references/guide%20one.md">guide</a>
[public](https://github.com/other/project)
[anchor](#section)
`[example](../../README.md)`
```md
[example](../../README.md)
```
""")
        self.write(self.skill + "/references/guide one.md")
        self.write(self.skill + "/scripts/run.py")
        self.write(self.skill + "/assets/figure.png")
        self.write("README.md", "[Skill](" + self.skill + "/SKILL.md)")
        self.assertEqual(self.errors(), [])

    def test_external_local_repository_and_sibling_links_fail(self):
        self.write(self.skill + "/SKILL.md", """
[implementation](../../../README.md)
[sibling](../other/SKILL.md)
[absolute](/.agents/skills/portable/SKILL.md)
[hosted](https://github.com/Example/Project/blob/main/README.md)
[raw](https://raw.githubusercontent.com/example/project/main/README.md)
[file](file:///tmp/foo)
[missing](references/missing.md)
""")
        self.write("README.md")
        self.write(".agents/skills/other/SKILL.md")
        self.assertEqual(len(self.errors()), 7)

    def test_unchanged_caller_is_checked_after_target_is_deleted(self):
        self.write(self.skill + "/SKILL.md")
        target = self.write(self.skill + "/reference.md")
        self.write("docs/guide.md", "[old](../" + self.skill + "/reference.md)")
        subprocess.run(["git", "add", "."], cwd=self.root, check=True)
        target.unlink()
        self.assertTrue(any("docs/guide.md:1" in error for error in self.errors()))
        self.write("docs/guide.md", "[other](missing.md)")
        self.assertEqual(self.errors(), [])

    def test_missing_entry_and_ignored_dependency(self):
        self.write(self.skill + "/other.md")
        self.assertTrue(any("missing skill entry point" in error for error in self.errors()))
        self.write(self.skill + "/SKILL.md", "[ignored](ignored.md)")
        self.write(self.skill + "/ignored.md")
        self.write(".gitignore", "ignored.md\n")
        self.assertTrue(any("unbundled" in error for error in self.errors()))

    def test_symlink_cannot_escape_skill(self):
        self.write(self.skill + "/SKILL.md", "[escape](escape.md)")
        outside = self.write("README.md")
        (self.root / self.skill / "escape.md").symlink_to(outside)
        self.assertTrue(any("inside this skill" in error for error in self.errors()))

    def test_skill_directory_cannot_be_a_symlink(self):
        outside = self.write("elsewhere/SKILL.md").parent
        package = self.root / self.skill
        package.parent.mkdir(parents=True)
        package.symlink_to(outside, target_is_directory=True)
        self.assertTrue(any("skill package must not be a symlink" in error for error in self.errors()))

    def test_reference_html_and_table_links_are_checked(self):
        self.write(self.skill + "/SKILL.md", """
[missing][ref]

[ref]: missing%20ref.md

| asset |
| --- |
| ![missing](missing.png) |

<img src="missing.svg">
""")
        self.assertEqual(len(self.errors()), 3)

    def test_host_repository_is_discovered_from_origin(self):
        subprocess.run(["git", "remote", "add", "origin", "git@github.com:Example/Project.git"],
                       cwd=self.root, check=True)
        self.write(self.skill + "/SKILL.md", "[hosted](https://github.com/example/project/blob/main/file)")
        self.assertEqual(len(list(findings(self.root))), 1)

    def test_empty_repository_and_unrelated_links(self):
        self.write("README.md", "[unrelated](missing.md)")
        self.assertEqual(self.errors(), [])


if __name__ == "__main__":
    unittest.main()
