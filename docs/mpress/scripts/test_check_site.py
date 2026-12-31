"""Regression tests for failures a successful static build can miss."""

from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

from check_site import check_redirects, check_rss_feed, command


class SiteChecks(unittest.TestCase):
    def setUp(self):
        self.temp = TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.site = Path(self.temp.name).resolve()

    def test_rss_must_include_every_published_english_post(self):
        post = self.site / "blog/release/index.html"
        post.parent.mkdir(parents=True)
        post.write_text('<html lang="en">'
                        '<link rel="canonical" href="https://wails.io/blog/release/">')
        feed = self.site / "blog/rss.xml"
        feed.write_text('<rss><channel><title>Wails</title></channel></rss>')
        errors = []
        check_rss_feed(self.site, errors)
        self.assertIn("RSS items do not match published English blog posts", errors)
        feed.write_text('<rss><channel><title>Wails</title><item><title>Release</title>'
                        '<link>https://wails.io/blog/release/</link>'
                        '<guid>https://wails.io/blog/release/</guid>'
                        '<description>Released</description>'
                        '<pubDate>Mon, 26 Oct 2026 00:00:00 +0000</pubDate>'
                        '</item></channel></rss>')
        errors = []
        check_rss_feed(self.site, errors)
        self.assertEqual(errors, [])

    def test_legacy_redirects_must_be_published(self):
        errors = []
        check_redirects(self.site, errors)
        self.assertEqual(errors, ["Missing generated asset: _redirects"])
        (self.site / "_redirects").write_text("/old/ /new/ 301\n")
        errors = []
        check_redirects(self.site, errors)
        self.assertEqual(errors, [])

    def test_missing_feed_is_rejected(self):
        errors = []
        check_rss_feed(self.site, errors)
        self.assertIn("Invalid blog RSS feed", errors[0])

    def test_mpress_checks_the_pages_contract_and_the_old_domain(self):
        args = command("mpress", self.site)
        self.assertIn("--cloudflare-pages", args)
        self.assertEqual(args[args.index("--alias-host") + 1], "v3.wails.io")


if __name__ == "__main__":
    unittest.main()
