"""What the reproducible native dependency patches share: checked literal anchors,
Go's verified module cache, and failing in a sentence rather than a traceback."""

import json
import shutil
import subprocess
import sys

GO_DOWNLOAD = 'https://go.dev/dl'


def require_go():
    for tool in ('go', 'gofmt'):
        if shutil.which(tool) is None:
            raise RuntimeError(f'{tool} is not on your PATH: install Go from {GO_DOWNLOAD} and open a new terminal')


def download_module(requirement, directory):
    """Fetch an exact version into Go's module cache, and say so plainly if it can't."""
    command = ['go', 'mod', 'download', '-json', requirement]
    problem = ''
    try:
        output = subprocess.check_output(command, cwd=directory, stderr=subprocess.PIPE)
    except subprocess.CalledProcessError as error:
        output, problem = error.output, error.stderr.decode(errors='replace').strip()
    try:
        module = json.loads(output)
    except ValueError:
        module = {}
    problem = module.get('Error') or problem
    if problem:
        raise RuntimeError(f'Go could not download {requirement}: {problem}')
    return module


def run_main(main):
    """Run a script, ending on one line that starts with "error: ", which wails3 passes on."""
    # Go's sources are UTF-8, which is not what Python assumes on Windows.
    if not sys.flags.utf8_mode:
        sys.exit(subprocess.call([sys.executable, '-X', 'utf8', *sys.argv]))
    try:
        main()
    except subprocess.CalledProcessError as error:
        # What failed has already said why, on the same stderr.
        sys.exit(error.returncode or 1)
    except KeyboardInterrupt:
        sys.exit(130)
    except Exception as error:
        print(f'error: {error}', file=sys.stderr)
        sys.exit(1)


def replace_once(text, old, new):
    if text.count(old) != 1:
        raise RuntimeError(f'native dependency source changed; expected one patch anchor: {old[:90]!r}')
    return text.replace(old, new, 1)
