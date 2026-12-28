# Unicode 17.0.0 editing data

These files are byte-for-byte upstream inputs for `scripts/generate-text-unicode.py`:

- [emoji-data.txt](https://www.unicode.org/Public/17.0.0/ucd/emoji/emoji-data.txt)
- [DerivedCombiningClass.txt](https://www.unicode.org/Public/17.0.0/ucd/extracted/DerivedCombiningClass.txt)

Their SHA-256 hashes are pinned in the generator. Run `python3 scripts/generate-text-unicode.py --check` from the repository root to verify the source hashes and generated Go output without network access.

The repository attributes preserve original line endings and upstream trailing spaces so a Windows checkout does not invalidate the hashes. Do not reformat these sources. Unicode's redistribution notice is retained in `assets/Unicode-LICENSE.txt`.
