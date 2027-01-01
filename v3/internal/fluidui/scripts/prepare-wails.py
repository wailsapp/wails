#!/usr/bin/env python3
"""Generate the pinned Wails native-content experiment without editing a checkout.

Use --source PATH for an existing repository, or fetch the pinned upstream revision.
Only committed source at COMMIT is read; uncommitted changes are never copied.
The source archive preserves upstream licensing in native/wails/LICENSE.
"""
import argparse
import hashlib
import io
import json
from pathlib import Path
import shutil
import subprocess
import tarfile
import tempfile

from patch_source import replace_once

ROOT = Path(__file__).resolve().parent.parent
COMMIT = '25137cef7e8c3ee4781aa735d497d7b3438c0feb'
SOURCE_URL = 'https://github.com/wailsapp/wails.git'


def patch_files(source):
    files = {}
    path = 'v3/pkg/application/webview_window_options.go'
    files[path] = replace_once((source / path).read_text(), 'type WebviewWindowOptions struct {',
                              'type WebviewWindowOptions struct {\n\tNativeContent *NativeContentOptions')
    path = 'v3/pkg/application/webview_window_darwin.go'
    text = (source / path).read_text()
    first = '\t\tw.nsWindow = C.windowNew('
    start = text.index(first)
    end = text.index('\n\t\tif macOptions.DisableEscapeExitsFullscreen', start)
    original = text[start:end]
    text = text[:start] + '\t\tif options.NativeContent != nil {\n\t\t\tw.nsWindow = makeNativeContentWindow(w.parent.id, options)\n\t\t} else {\n' + original + '\n\t\t}\n' + text[end:]
    text = replace_once(text, '\t\tw.enableDevTools()', '\t\tif options.NativeContent == nil { w.enableDevTools() }')
    marker = '\t\tstartURL, err := assetserver.GetStartURL(options.URL)'
    text = replace_once(text, marker, '''		if native := options.NativeContent; native != nil {
            if native.Attach == nil { globalApplication.handleFatalError(fmt.Errorf("native content requires Attach")); return }
            if err := native.Attach(w.parent); err != nil { globalApplication.handleError(err); w.parent.Close(); return }
            if !options.Hidden { w.parent.Show() }
            w.setHasShadow(!options.Mac.DisableShadow)
            w.setAlwaysOnTop(options.AlwaysOnTop)
            return
        }
''' + marker)
    files[path] = text
    path = 'v3/pkg/application/application.go'
    text = (source / path).read_text()
    text = replace_once(text, '\t"sync"', '\t"sync"\n\t"sync/atomic"')
    text = replace_once(text, '\tperformingShutdown  bool', '\tperformingShutdown  bool\n\tnativeQuitPending atomic.Bool\n\tnativeQuitReady atomic.Bool')
    text = replace_once(text, "func (a *App) shouldQuit() bool {\n\tif a.options.ShouldQuit != nil {\n\t\treturn a.options.ShouldQuit()\n\t}\n\treturn true\n}", """func (a *App) shouldQuit() bool {
        if a.nativeQuitReady.Load() { return true }
        if a.options.ShouldQuit != nil && !a.options.ShouldQuit() { return false }
        var pending []*NativeContentOptions
        for _, window := range a.Window.GetAll() {
            if w, ok := window.(*WebviewWindow); ok && !w.isDestroyed() && w.options.NativeContent != nil && w.options.NativeContent.Close != nil {
                pending = append(pending, w.options.NativeContent)
            }
        }
        if len(pending)==0 { return true }
        if !a.nativeQuitPending.Swap(true) {
            // Keep the Cocoa event loop dispatching until native renderers join.
            go func() {
                var joined sync.WaitGroup
                joined.Add(len(pending))
                for _, native := range pending { native.Close(joined.Done) }
                joined.Wait()
                a.nativeQuitReady.Store(true)
                a.Quit()
            }()
        }
        return false
    }""")
    files[path] = text
    path = 'v3/pkg/application/webview_window.go'
    text = (source / path).read_text()
    text = replace_once(text, '\tunconditionallyClose uint32', '\tunconditionallyClose uint32\n\tnativeClosing atomic.Bool')
    old = '''		atomic.StoreUint32(&result.unconditionallyClose, 1)
		InvokeSync(result.markAsDestroyed)
		InvokeSync(result.impl.close)
		globalApplication.Window.Remove(result.id)'''
    text = replace_once(text, old, '''        finish := func() {
            atomic.StoreUint32(&result.unconditionallyClose, 1)
            InvokeSync(result.markAsDestroyed)
            InvokeSync(result.impl.close)
            globalApplication.Window.Remove(result.id)
        }
        if native := result.options.NativeContent; native != nil && native.Close != nil {
            if result.nativeClosing.Swap(true) { return }
            native.Close(finish)
            return
        }
        finish()''')
    marker = 'func (w *WebviewWindow) DispatchWailsEvent(event *CustomEvent) {'
    text = replace_once(text, marker, marker + '''
    if native := w.options.NativeContent; native != nil {
        if native.Event != nil { native.Event(event) }
        return
    }
''')
    files[path] = text
    for filename, template in [('native_content.go', 'wails-native-content.go.txt'),
                               ('native_content_darwin.go', 'wails-native-content-darwin.go.txt')]:
        files['v3/pkg/application/' + filename] = (ROOT / 'scripts' / template).read_text()
    return {name: subprocess.check_output(['gofmt'], input=text, text=True) for name, text in files.items()}


def archive(source):
    actual = subprocess.check_output(['git', '-C', str(source), 'rev-parse', COMMIT + '^{commit}'], text=True).strip()
    if actual != COMMIT:
        raise RuntimeError('Wails commit verification failed')
    return subprocess.check_output(['git', '-C', str(source), 'archive', COMMIT, 'v3', 'LICENSE'])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--source', type=Path)
    parser.add_argument('--refresh', action='store_true')
    args = parser.parse_args()
    destination = ROOT / 'native/wails'
    manifest = destination / '.fluidui-patch.json'
    with tempfile.TemporaryDirectory(prefix='fluidui-wails-') as temporary:
        temp = Path(temporary)
        source = args.source
        if source is None:
            source = temp / 'source'
            subprocess.run(['git', 'init', '--quiet', str(source)], check=True)
            subprocess.run(['git', '-C', str(source), 'remote', 'add', 'origin', SOURCE_URL], check=True)
            subprocess.run(['git', '-C', str(source), 'fetch', '--depth=1', 'origin', COMMIT], check=True)
        data = archive(source)
        extracted = temp / 'extracted'
        with tarfile.open(fileobj=io.BytesIO(data)) as tar:
            members = []
            for member in tar.getmembers():
                # This upstream development-only link points outside the repository.
                if member.name == 'v3/old' and member.issym():
                    continue
                target = (extracted / member.name).resolve()
                if extracted.resolve() not in target.parents or member.issym() or member.islnk():
                    raise RuntimeError(f'unsafe archive member: {member.name}')
                members.append(member)
            tar.extractall(extracted, members=members)
        files = patch_files(extracted)
        metadata = {'commit': COMMIT, 'archive_sha256': hashlib.sha256(data).hexdigest(),
                    'files': {name: hashlib.sha256(text.encode()).hexdigest() for name, text in files.items()}}
        if manifest.exists():
            previous = json.loads(manifest.read_text())
            if previous['commit'] != COMMIT:
                raise RuntimeError('source pin changed; move native/wails aside and rerun to prepare a clean tree')
            for name, digest in previous['files'].items():
                if hashlib.sha256((destination / name).read_bytes()).hexdigest() != digest:
                    raise RuntimeError(f'local changes in {name}; refusing to overwrite')
            for name in files.keys() - previous['files'].keys():
                target = destination / name
                original = extracted / name
                if target.exists() and (not original.exists() or target.read_bytes() != original.read_bytes()):
                    raise RuntimeError(f'local changes in {name}; refusing to overwrite')
            if metadata == previous:
                print('Pinned Wails native-content patch already prepared')
                return
            if not args.refresh:
                raise RuntimeError('patch changed; review and rerun with --refresh')
        elif destination.exists():
            raise RuntimeError('unrecognized native/wails directory; refusing to overwrite')
        if not destination.exists():
            shutil.copytree(extracted, destination)
        for name, text in files.items():
            path = destination / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(text)
        manifest.write_text(json.dumps(metadata, indent=2, sort_keys=True) + '\n')
    print(f'Prepared Wails {COMMIT} native-content patch in {destination}')


if __name__ == '__main__':
    main()
