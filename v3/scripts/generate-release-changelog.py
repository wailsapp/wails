"""Generate release-local notes from PRs whose merge commits are in a Git range.

All GitHub operations are reads. No model, merge-time writer, or shared staging
file is involved. The receipt records the exact source, baseline and selection.
"""
import argparse
import hashlib
import html
import json
import os
from pathlib import Path
import re
import subprocess

SECTIONS = ('Added', 'Changed', 'Fixed', 'Deprecated', 'Removed', 'Security')
# Breaking changes come first, before every other section.
BREAKING = 'Breaking Changes'
BREAKING_LABEL = 'breaking-change'
INTERNAL = {'build', 'chore', 'ci', 'docs', 'style', 'test'}
CONVENTIONAL = re.compile(r'^([a-z]+)(?:\([^)]*\))?(!?):\s*(.+)$', re.I)
# A "## Breaking changes" section that only says there is none. A reason can
# follow after a full stop ("None. `WithOpacity` stays."). After a comma or a
# dash there is often an exception ("None, except ..."), so that is a note.
NOT_BREAKING = re.compile(r'(?:none|no(?: breaking changes?)?|n/?a|-)(?:[.!](?:\s|\Z)|\Z)', re.I)
# An HTML comment, a fenced block or a code span, whichever starts first: each can
# contain the others as plain text. The closing fence has at least as many marks as
# the opening; without one the block goes on to the end. A code span ends at the
# same number of backticks in its paragraph.
COMMENT_OR_CODE = re.compile(
    r'<!--.*?-->'
    r'|^[ \t]*(?:(`{3,})(?!`)[^`\n]*(?:\n(?:.*?\n)??[ \t]*\1`*[ \t]*$|\n.*\Z|\Z)'
    r'|(~{3,})(?!~)[^\n]*(?:\n(?:.*?\n)??[ \t]*\2~*[ \t]*$|\n.*\Z|\Z))'
    r'|\\[\\`]|(?P<span>(?P<ticks>`+)(?!`)(?:[^\n]|\n(?![ \t]*\n| {0,3}#{1,6}(?:[ \t\n]|\Z)))*?(?<!`)(?P=ticks)(?!`)|`+)', re.M | re.S)
# The @ of a GitHub login that SponsorKit would count as a credit; not a package scope.
GITHUB_NAME = r'(?<![A-Za-z0-9_./@])@(?=[A-Za-z0-9][A-Za-z0-9-]*(?![A-Za-z0-9_/-]))'
# The text of a note. First what stays as it is: an escaped backslash or backtick, a
# code span, other backticks. Then the middle of an inline link or image, HTML,
# and the @ of a GitHub login.
NOTE_TEXT = re.compile(
    r'(\\[\\`]|(`+)(?!`).*?(?<!`)\2(?!`)|`+)'
    r'|\]\(|[&<>]|' + GITHUB_NAME)
# A link that works in the PR can be broken in the release or on the website, and a
# broken link stops the website build. With a space in it, it is text.
NOTE_ESCAPES = {'](': '] (', '&': '&amp;', '<': '&lt;', '>': '&gt;', '@': '&#64;'}
# A backtick without a partner. Group 1 is what stays.
LONE_TICKS = re.compile(r'(\\[\\`]|(`+)(?!`).*?(?<!`)\2(?!`))|`+')
# Code with one of these would end a comment, an archive section or a credit in the
# tools that read the notes as text: release.go, sync_archive and SponsorKit.
TOOL_MARK = re.compile(r'<!--|-->|## \[Unreleased|\]\(https?://(?:www\.)?github\.com/|' + GITHUB_NAME)
# The address of a reference link such as [guide][g].
LINK_ADDRESS = re.compile(r'^ {0,3}\[([^\[\]\n]+)\]:[ \t]*\n?[ \t]*(\S+)', re.M)
# GitHub refuses a release text over 125,000 characters, and release.go adds a few
# lines. Stop here, before anything is tagged.
NOTES_LIMIT = 120_000
FENCE_LINE = re.compile(r'[ \t]*(?:`{3,}|~{3,})[^`]*')
HIDDEN = '\x00'
# The PR template's ticked "Breaking change" type.
TICKED = re.compile(r'^[ \t]*[-*] \[[xX]\] Breaking change\b', re.M)
# Keep release boundaries aligned with release.go's releaseTagShape.
VERSION = re.compile(r'v3\.\d+\.\d+(?:-(?:alpha\d*|beta|rc)\.\d+|-nightly\.\d{8}(?:\.\d+)?)?$')
ARCHIVE = 'docs/mpress/content/changelog.md'


def git(root, *args):
    return subprocess.check_output(['git', '-C', str(root), *args], text=True).strip()


def github_pages(endpoint):
    """gh follows every Link page; failures never become an empty changelog."""
    output = subprocess.check_output([
        'gh', 'api', '--method', 'GET', '--paginate', '--slurp', endpoint,
        '-H', 'Accept: application/vnd.github+json',
    ], text=True, timeout=120)
    pages = json.loads(output)
    if not isinstance(pages, list) or any(not isinstance(page, list) for page in pages):
        raise ValueError(f'Expected paginated lists from {endpoint}')
    return [item for page in pages for item in page]


def resolve(root, ref):
    return git(root, 'rev-parse', '--verify', '--end-of-options', f'{ref}^{{commit}}')


def baseline(root, target, stable):
    """Use the nearest reachable v3 tag; stable releases include all nightlies.

    A tag-only release tags its own bump commit, cut from the tested commit, and
    master gets a separate sync commit, so that tag is never reachable. The
    commit it was cut from is, and stands in for it.
    """
    tags = [tag for tag in git(root, 'tag', '--list', 'v3.*').splitlines()
            if VERSION.fullmatch(tag) and (not stable or '-' not in tag)]
    if not tags:
        raise ValueError('No eligible v3 release tag; use --since for an explicit bootstrap baseline')
    # Exact tag patterns avoid treating unrelated v3.* tags as release boundaries.
    candidates = [f'{tag}^' for tag in tags if cut_from(root, tag, target)]
    try:
        candidates.append(git(root, 'describe', '--tags', '--abbrev=0',
                              *[arg for tag in tags for arg in ('--match', tag)], target))
    except subprocess.CalledProcessError as error:
        if not candidates:
            raise ValueError('No reachable v3 release tag; use --since to bootstrap explicitly') from error
    # Every candidate is an ancestor of target: the nearest has the fewest commits since.
    return min(candidates, key=lambda ref: int(git(root, 'rev-list', '--count', f'{ref}..{target}')))


def cut_from(root, tag, target):
    """Whether tag is a release script's bump commit on a commit that target has."""
    def ancestor(ref):
        return subprocess.run(['git', '-C', str(root), 'merge-base', '--is-ancestor', ref, target],
                              capture_output=True).returncode == 0
    parents = git(root, 'rev-list', '--parents', '-n', '1', f'{tag}^{{commit}}').split()[1:]
    return (len(parents) == 1 and not ancestor(tag) and ancestor(parents[0])
            and git(root, 'log', '-1', '--format=%s', f'{tag}^{{commit}}') == f'chore(v3): bump to {tag} and update changelog')


def plain_body(body, fences=True):
    """A PR description with LF line ends and no HTML comments.

    A fenced block is an example or the content of a section, so a heading in
    it is hidden. Without fences, the blocks are left out.
    """
    def replace(found):
        if found[0][0] == '\\' or found['span']:
            return found[0]
        if found[0].startswith('<!--') or not fences:
            return ''
        return re.sub(r'^(?=[ \t]*#)', HIDDEN, found[0], flags=re.M)
    text = (body or '').replace('\r\n', '\n').replace('\r', '\n')
    # After the last end mark no comment starts. Without this, each start mark there
    # is compared with the complete rest of the text.
    closed, mark, rest = text.rpartition('-->')
    return COMMENT_OR_CODE.sub(replace, closed + mark + rest.replace('<!--', f'<!{HIDDEN}--'))


def description_section(body, heading):
    """The text of one "## heading" section of a PR description, comments removed."""
    # The section ends at the next heading of level 1 or 2 (the PR template uses both).
    found = re.search(rf'^ {{0,3}}##[ \t]+{heading}(?:[ \t]+#+)?[ \t]*\n(.*?)(?=^ {{0,3}}#{{1,2}}(?:[ \t]|$)|\Z)', plain_body(body), re.M | re.S | re.I)
    return found[1].replace(HIDDEN, '').strip() if found else ''


def note_text(found):
    """The replacement of one NOTE_TEXT match."""
    if not found[1]:
        return NOTE_ESCAPES[found[0]]
    if not found[2] or not TOOL_MARK.search(found[0]):
        return found[0]
    # The same code as an HTML element, where entities are shown as characters.
    code = found[0][len(found[2]):-len(found[2])]
    if code[0] == code[-1] == ' ' and code.strip():
        code = code[1:-1]
    return '<code>' + re.sub(r'[^A-Za-z0-9 ]', lambda mark: f'&#{ord(mark[0])};', code) + '</code>'


def one_line(text):
    """Join a Markdown paragraph or list into one line."""
    parts = [re.sub(r'^(?:(?:[-*+]|\d+[.)])\s+)+', '', line.strip()) for line in text.splitlines()
             if not FENCE_LINE.fullmatch(line)]
    return ' '.join(' '.join(parts).split())


def breaking_note(pr, bang):
    """Whether a PR breaks compatibility, and what its author says to do.

    A conventional "!" title, the breaking-change label, a "## Breaking
    changes" section or the PR template's ticked "Breaking change" box marks
    it. None means it does not break anything.
    """
    labels = {label['name'].lower() for label in pr.get('labels', [])}
    note = one_line(description_section(pr.get('body'), 'Breaking changes?'))
    visible = plain_body(pr.get('body'), fences=False)
    if NOT_BREAKING.match(note):
        note = ''
    # A reference link needs its address, which is often at the end of the description.
    for label, address in LINK_ADDRESS.findall(visible) if note else ():
        if f'[{label}]'.lower() in note.lower() and f'[{label}]:'.lower() not in note.lower():
            note += f' [{label}]: {address}'
    note = NOTE_TEXT.sub(note_text, note)
    if not (bang or BREAKING_LABEL in labels or note or TICKED.search(visible)):
        return None
    return note


def section_and_title(pr):
    """Explicit category labels override conventional title classification."""
    labels = {label['name'].lower() for label in pr.get('labels', [])}
    if 'skip-changelog' in labels:
        return None
    match = CONVENTIONAL.match(pr['title'].strip())
    kind, bang, title = (match[1].lower(), match[2] == '!', match[3]) if match else ('', False, pr['title'])
    explicit = [section for section in SECTIONS if f'changelog:{section.lower()}' in labels]
    if len(explicit) > 1:
        raise ValueError(f'PR #{pr["number"]} has conflicting changelog categories')
    breaking = breaking_note(pr, bang)
    # A breaking change is always user-visible, whatever its type.
    if not explicit and kind in INTERNAL and breaking is None:
        return None
    section = explicit[0] if explicit else {'feat': 'Added', 'fix': 'Fixed',
                'security': 'Security', 'deprecate': 'Deprecated', 'remove': 'Removed'}.get(kind, 'Changed')
    # A dedicated Release notes paragraph lets maintainers refine a generic title
    # without editing generated files. Other PR-template sections are ignored.
    summary = description_section(pr.get('body'), 'Release notes')
    if summary:
        title = summary.removeprefix('- ').removeprefix('* ')
    # Preserve inline Markdown but prevent raw HTML and line/heading injection.
    title = html.escape(' '.join(title.split()), quote=False)
    if not title:
        raise ValueError(f'PR #{pr["number"]} has no release-note title')
    return section, title, breaking


def collect(root, repo, start, target, api=github_pages):
    """Require actual merge-commit membership, including squash/rebase merges.

    A closed PR may be unmerged, or merged later than the tested snapshot.
    Require merge-commit membership; never fetch or advance the tested target.
    """
    commits = git(root, 'rev-list', '--reverse', f'{start}..{target}').splitlines()
    included = set(commits)
    selected = {}
    # Listing PRs once avoids an API round trip for every commit in the range.
    for pr in api(f'repos/{repo}/pulls?state=closed&per_page=100'):
        if (not pr.get('merged_at') or pr.get('merge_commit_sha') not in included
                or pr['base']['repo']['full_name'].lower() != repo.lower()):
            continue
        selected[pr['number']] = pr
    entries = []
    skipped = []
    excluded = {number for number, pr in selected.items()
                if any(label['name'].lower() == 'skip-changelog' for label in pr.get('labels', []))}
    for number, pr in sorted(selected.items()):
        category = section_and_title(pr)
        if category is None:
            skipped.append(number)
            continue
        files = api(f'repos/{repo}/pulls/{number}/files?per_page=100')
        if not any(item.get(key, '').startswith(('v3/', 'docs/mpress/'))
                   for item in files for key in ('filename', 'previous_filename')):
            # GitHub caps this API at 3,000 files. A cut-off list can hide a v3 file,
            # never invent one, so only a list with none is undecided.
            if len(files) >= 3000:
                raise ValueError(f'PR #{number} reaches the GitHub changed-files limit')
            skipped.append(number)
            continue
        author = pr['user']['login']
        if not re.fullmatch(r'[A-Za-z0-9-]+(?:\[bot\])?', author):
            raise ValueError(f'Invalid author for PR #{number}')
        section, title, breaking = category
        entry = {'number': number, 'section': section, 'title': title,
                 'author': author, 'merge_commit': pr['merge_commit_sha']}
        if breaking is not None:
            entry['breaking'] = breaking
        entries.append(entry)
    return entries, skipped, commits, excluded


def migrate_pending(root, repo, commits, entries, excluded=()):
    """Retain approved pre-cutover prose only while its merge is in range.

    The skip-changelog label removes it too.
    """
    path = root / 'v3/tasks/release/changelog-migration.json'
    if not path.exists():
        return entries
    seed = json.loads(path.read_text())
    if seed['repository'] != repo:
        return entries
    pending = {entry['number']: entry for entry in seed['entries']
               if entry['merge_commit'] in commits and entry['number'] not in excluded}
    current = {entry['number']: entry for entry in entries}
    for number, entry in pending.items():
        # The prose of the entry stays; whether the PR breaks something is read live.
        if 'breaking' in current.get(number, {}):
            entry = {**entry, 'breaking': current[number]['breaking']}
        current[number] = entry
    return [entry for _, entry in sorted(current.items())]


def render(repo, entries):
    """A breaking PR is listed once, under Breaking Changes, with its note."""
    lines = ['# Unreleased Changes', '']
    for section in (BREAKING, *SECTIONS):
        if section == BREAKING:
            matching = [entry for entry in entries if 'breaking' in entry]
        else:
            matching = [entry for entry in entries if entry['section'] == section and 'breaking' not in entry]
        if not matching:
            continue
        lines.extend([f'## {section}', ''])
        for entry in matching:
            title = entry['title']
            if entry.get('breaking'):
                # Else it can form a code span with a backtick of the note, around the link.
                title = LONE_TICKS.sub(lambda found: found[1] or '&#96;' * len(found[0]), title)
            line = f'- {title} in [PR](https://github.com/{repo}/pull/{entry["number"]}) by @{entry["author"]}'
            # The note comes last: the first link of a line is its source.
            line = f'{line}. {entry["breaking"]}' if entry.get('breaking') else line
            # The release tools look for this heading in the archive, also inside a line.
            lines.append(line.replace('## [Unreleased]', '## &#91;Unreleased]'))
        lines.append('')
    return '\n'.join(lines) + '\n'


def generate(root, repo, target='HEAD', channel='nightly', version='', since=None, api=github_pages):
    # Invalidate outputs from any earlier invocation before doing fallible work.
    for name in ('release_changelog.md', 'release_changelog.json'):
        (root / 'v3' / name).unlink(missing_ok=True)
    if not re.fullmatch(r'[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+', repo):
        raise ValueError('Expected an explicit owner/repository')
    target = resolve(root, target)
    if target != resolve(root, 'HEAD'):
        raise ValueError('Target must equal the checked-out, tested HEAD')
    if version and not VERSION.fullmatch('v' + version.removeprefix('v')):
        raise ValueError('Expected a v3 release version')
    stable = '-' not in version if version else channel == 'fortnightly'
    start_ref = since or baseline(root, target, stable)
    start = resolve(root, start_ref)
    subprocess.run(['git', '-C', str(root), 'merge-base', '--is-ancestor', start, target], check=True)
    entries, skipped, commits, excluded = collect(root, repo, start, target, api)
    entries = migrate_pending(root, repo, set(commits), entries, excluded)
    notes = render(repo, entries)
    if len(notes) > NOTES_LIMIT:
        raise ValueError(f'The release notes have {len(notes)} characters; the limit is {NOTES_LIMIT}, see RELEASE_NOTES_CREATION.md')
    receipt = {'notes_sha256': hashlib.sha256(notes.encode()).hexdigest(), 'repository': repo, 'target': target, 'baseline': start, 'baseline_ref': start_ref,
               'entries': entries, 'skipped_prs': skipped, 'commit_count': len(commits)}
    # Only write after every API page and validation succeeds. Errors leave no
    # apparently successful empty release input in a fresh runner checkout.
    (root / 'v3/release_changelog.json').write_text(json.dumps(receipt, indent=2) + '\n')
    (root / 'v3/release_changelog.md').write_bytes(notes.encode('utf-8'))
    return receipt


def sync_archive(root, tag):
    """Insert only the tagged release section; preserve newer master history."""
    if not VERSION.fullmatch(tag):
        raise ValueError('Expected a v3 release tag')
    tagged = git(root, 'show', f'refs/tags/{tag}:{ARCHIVE}')
    pattern = rf'^## {re.escape(tag)} - [^\n]+\n.*?(?=^## v3\.\d+\.\d+|\Z)'
    match = re.search(pattern, tagged, re.M | re.S)
    if match is None:
        raise ValueError(f'Tag {tag} has no release changelog section')
    path = root / ARCHIVE
    current = path.read_text()
    existing = re.search(pattern, current, re.M | re.S)
    if existing:
        if existing[0].strip() != match[0].strip():
            raise ValueError(f'Existing changelog section for {tag} differs from the tag')
        return
    if current.count('## [Unreleased]\n') != 1:
        raise ValueError('Expected exactly one Unreleased heading')
    path.write_text(current.replace('## [Unreleased]\n', '## [Unreleased]\n\n' + match[0].rstrip() + '\n', 1))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest='command', required=True)
    gen = sub.add_parser('generate')
    gen.add_argument('--repo', default=os.environ.get('GITHUB_REPOSITORY'))
    gen.add_argument('--target', default='HEAD')
    gen.add_argument('--channel', choices=['nightly', 'fortnightly'], default='nightly')
    gen.add_argument('--version', default='')
    gen.add_argument('--since', help='Explicit ancestor baseline for bootstrapping')
    sync = sub.add_parser('sync')
    sync.add_argument('--tag', required=True)
    args = parser.parse_args()
    root = Path(git(Path.cwd(), 'rev-parse', '--show-toplevel'))
    if args.command == 'sync':
        sync_archive(root, args.tag)
    else:
        if not args.repo:
            parser.error('--repo or GITHUB_REPOSITORY is required; no public repository default')
        receipt = generate(root, args.repo, args.target, args.channel, args.version, args.since)
        print(f'Generated {len(receipt["entries"])} entries from {receipt["baseline_ref"]} to {receipt["target"]}')


if __name__ == '__main__':
    main()
