import unittest
from unittest.mock import patch

from workflow_scope import changed_paths, classify


class WorkflowScopeTest(unittest.TestCase):
    def test_isolated_areas(self):
        cases = {
            "README.md": (False, False, True),
            "site/src/App.tsx": (False, False, False),
            "skills/catalog.lock.json": (False, False, False),
            "internal/skillbundle/catalog.go": (False, False, False),
            "docs/proposals/verify-contracts.ps1": (False, False, True),
            "cmd/arc/main.go": (True, False, False),
            "registry/rules/index.yaml": (True, False, False),
            "site/install.ps1": (True, True, False),
            "site/public/install.sh": (True, True, False),
            ".github/workflows/release.yml": (True, True, True),
            ".github/scripts/workflow_scope.py": (True, True, True),
            "new-go-input": (True, False, False),
        }
        for path, expected in cases.items():
            with self.subTest(path=path):
                scope = classify([path])
                self.assertEqual((scope["cli"], scope["installer"], scope["policies"]), expected)

    def test_mixed_pr_combines_targets(self):
        self.assertEqual(
            classify(["README.md", "site/src/App.tsx", "site/public/install.ps1"]),
            {"cli": True, "installer": True, "policies": True},
        )

    @patch("workflow_scope.subprocess.check_output")
    def test_pr_uses_merge_base_and_does_not_hide_renames(self, git):
        git.return_value = b"site/old.ps1\0cmd/arc/main.go\0"
        base, head = "a" * 40, "b" * 40
        event = {"pull_request": {"base": {"sha": base}, "head": {"sha": head}}}
        self.assertEqual(changed_paths("pull_request", event), ["site/old.ps1", "cmd/arc/main.go"])
        git.assert_called_once_with(
            ["git", "diff", "--name-only", "--no-renames", "-z", f"{base}...{head}", "--"]
        )

    @patch("workflow_scope.subprocess.check_output")
    def test_push_checks_the_whole_range(self, git):
        git.return_value = b"README.md\0"
        before, after = "c" * 40, "d" * 40
        self.assertEqual(changed_paths("push", {"before": before, "after": after}), ["README.md"])
        self.assertIn(f"{before}..{after}", git.call_args.args[0])

    def test_missing_base_falls_back_in_entrypoint(self):
        with self.assertRaises(ValueError):
            changed_paths("push", {"before": "0" * 40, "after": "c" * 40})


if __name__ == "__main__":
    unittest.main()
