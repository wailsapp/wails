"""The translation policy handed to M-Press, which does the checking."""

import unittest

from check_translations import command


class TranslationPolicy(unittest.TestCase):
    def test_findings_warn_unless_strict(self):
        self.assertIn("--warn", command("mpress", strict=False))
        self.assertNotIn("--warn", command("mpress", strict=True))

    def test_only_the_changelog_audit_is_excluded(self):
        args = command("mpress", strict=False)
        self.assertEqual(args[:3], ["mpress", "translate", "check"])
        self.assertEqual(args[args.index("--exclude-audit") + 1], "changelog.md")
        self.assertEqual(args.count("--exclude-audit"), 1)
        self.assertEqual(args[args.index("--exceptions") + 1],
                         "docs/mpress/translation/audit-exceptions.json")


if __name__ == "__main__":
    unittest.main()
