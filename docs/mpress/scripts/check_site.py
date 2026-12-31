#!/usr/bin/env python3
"""Validate the rendered documentation and Cloudflare Pages upload contract.

M-Press checks links, anchors, translations, generated assets and the Pages
limits. This script adds the Wails requirements that the redirects for legacy
URLs are published and that the blog feed lists every published English post.
"""

import argparse
from html.parser import HTMLParser
from pathlib import Path
import subprocess
import sys
from xml.etree import ElementTree


class Page(HTMLParser):
    def __init__(self, path):
        super().__init__(convert_charrefs=True)
        self.lang = ""
        self.canonical = ""
        self.feed(path.read_text(encoding="utf-8"))

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == "html":
            self.lang = attrs.get("lang", "")
        if tag == "link" and attrs.get("rel") == "canonical":
            self.canonical = attrs.get("href", "")


def command(mpress, site):
    # v3.wails.io redirects to the same path after the move to wails.io, so
    # absolute links to it must resolve here too.
    return [mpress, "check", "site", "--cloudflare-pages",
            "--alias-host", "v3.wails.io", "--output", str(site)]


def check_redirects(site, errors):
    # M-Press reads a missing file as a site with no redirects.
    if not (site / "_redirects").is_file():
        errors.append("Missing generated asset: _redirects")


def check_rss_feed(site, errors):
    blog = site / "blog"
    posts = (Page(path) for path in blog.rglob("*.html") if path != blog / "index.html")
    expected = {page.canonical for page in posts if page.lang == "en"}
    try:
        channel = ElementTree.parse(blog / "rss.xml").getroot().find("channel")
        if channel is None or not channel.findtext("title", "").strip():
            raise ValueError("missing channel title")
        items = channel.findall("item")
        links = [item.findtext("link", "") for item in items]
        if set(links) != expected or len(links) != len(expected):
            errors.append("RSS items do not match published English blog posts")
        for item in items:
            for field in ["title", "link", "guid", "description", "pubDate"]:
                if not item.findtext(field, "").strip():
                    errors.append("RSS item is missing " + field)
    except (OSError, ElementTree.ParseError, ValueError) as exc:
        errors.append("Invalid blog RSS feed: " + str(exc))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("site", nargs="?", default="docs/mpress/site")
    parser.add_argument("--mpress", default="mpress", help="path to the M-Press CLI")
    args = parser.parse_args()
    site = Path(args.site).resolve()
    repository = Path(__file__).resolve().parents[3]
    status = subprocess.run(command(args.mpress, site), cwd=repository).returncode
    errors = []
    check_redirects(site, errors)
    check_rss_feed(site, errors)
    for error in errors:
        print(error)
    return 1 if status or errors else 0


if __name__ == "__main__":
    sys.exit(main())
