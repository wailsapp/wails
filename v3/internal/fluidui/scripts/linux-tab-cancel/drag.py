import dbus, json, os, pathlib, select, subprocess, sys, time
from Xlib import X, XK, display
from Xlib.ext import xtest
name, binary, output, helper = sys.argv[1:5]
if name not in ('ei', 'xtest'):
    raise ValueError('method must be ei or xtest')
base = pathlib.Path(output).resolve()
base.mkdir(parents=True, exist_ok=True)
if not os.environ.get('XDG_RUNTIME_DIR', '').startswith('/tmp/fluidui-border-runtime.'):
    raise RuntimeError('owned private compositor required')
state = base / (name + '-state.json')
state.unlink(missing_ok=True)
env = os.environ.copy()
env['GDK_BACKEND'] = 'x11'
env.pop('WAYLAND_DISPLAY', None)
log = (base / (name + '.log')).open('w')
p = subprocess.Popen([binary, '-state', str(state)], env=env, stdout=log, stderr=subprocess.STDOUT)
pointer = None
pressed = False
d = None
report = {'method': name, 'pid': p.pid, 'passed': False}

def run(*args):
    return subprocess.check_output(args, text=True).strip()

def read():
    try:
        return json.loads(state.read_text())
    except (FileNotFoundError, json.JSONDecodeError):
        return {}

def wait(predicate, seconds=8):
    until = time.monotonic() + seconds
    while time.monotonic() < until:
        value = read()
        if predicate(value):
            return value
        if p.poll() is not None:
            raise RuntimeError('owned fixture exited')
        time.sleep(0.02)
    raise AssertionError(('state acknowledgement timed out', read()))

def reply(process):
    if not select.select([process.stdout], [], [], 5)[0]:
        raise TimeoutError('EI helper acknowledgement timed out')
    return process.stdout.readline().strip()

def stop(process):
    if process.poll() is None:
        process.terminate()
        try:
            process.wait(timeout=3)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait(timeout=3)

def command(line):
    pointer.stdin.write(line + '\n')
    pointer.stdin.flush()
    if reply(pointer) != 'OK':
        raise RuntimeError('private EI command failed')
try:
    first = wait(lambda s: s.get('Tab', {}).get('W', 0) > 0)
    win = run('xdotool', 'search', '--onlyvisible', '--pid', str(p.pid)).splitlines()[0]
    assert run('xdotool', 'getwindowpid', win) == str(p.pid)
    run('xdotool', 'windowmove', win, '300', '160')
    run('xdotool', 'windowactivate', '--sync', win)
    time.sleep(0.2)
    assert run('xdotool', 'getactivewindow') == win
    bus = dbus.SessionBus()
    remote = dbus.Interface(bus.get_object('org.kde.KWin', '/org/kde/KWin/EIS/RemoteDesktop'), 'org.kde.KWin.EIS.RemoteDesktop')
    fd, cookie = remote.connectToEIS(dbus.Int32(3))
    fd = fd.take()
    pointer = subprocess.Popen([helper, str(fd)], pass_fds=[fd], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
    os.close(fd)
    if reply(pointer) != 'READY':
        raise RuntimeError('private keyboard/pointer unavailable')
    command('K 1')
    time.sleep(0.08)
    command('K 0')
    report['normalKeyboardControl'] = wait(lambda s: s.get('NormalKeys') == 1)
    geo = dict((v.split('=', 1) for v in run('xdotool', 'getwindowgeometry', '--shell', win).splitlines()))
    first = read()
    tab = first['Tab']
    x = int(geo['X']) + int(tab['X'] + tab['W'] / 2)
    y = int(geo['Y']) + int(tab['Y'] + tab['H'] / 2)
    report['before'] = first
    report['tabScreen'] = [x, y]
    report['window'] = win
    command(f'M {x} {y}')
    time.sleep(0.1)
    command('B 1')
    pressed = True
    time.sleep(0.1)
    command(f'M {x + 40} {y + 35}')
    report['started'] = wait(lambda s: s.get('Active') and s.get('Started') == 1)
    time.sleep(0.3)
    d = display.Display()
    focus = d.get_input_focus().focus
    report['xFocusDuringDrag'] = getattr(focus, 'id', focus)
    if hasattr(focus, 'get_attributes'):
        attrs = focus.get_attributes()
        report['focusWindowClass'] = attrs.win_class
        geometry = focus.get_geometry()
        report['focusGeometry'] = {key: getattr(geometry, key) for key in ('x', 'y', 'width', 'height', 'depth')}
        focus.change_attributes(event_mask=X.KeyPressMask | X.KeyReleaseMask)
        d.sync()
    report['resourceIdBase'] = d.display.info.resource_id_base
    report['resourceIdMask'] = d.display.info.resource_id_mask
    report['sourceAndFocusSameClient'] = int(win) & ~d.display.info.resource_id_mask == int(report['xFocusDuringDrag']) & ~d.display.info.resource_id_mask
    if name.startswith('xtest'):
        code = d.keysym_to_keycode(XK.string_to_keysym('Escape'))
        xtest.fake_input(d, X.KeyPress, code)
        d.sync()
        time.sleep(0.08)
        xtest.fake_input(d, X.KeyRelease, code)
        d.sync()
    else:
        command('K 1')
        time.sleep(0.08)
        command('K 0')
    report['afterEscape'] = wait(lambda s: s.get('Ended') == 1, 3)
    end = report['afterEscape']
    assert not end['Active'] and end['Cancelled'] and (not end['Accepted']) and end['LayoutPreserved'] and (end['Detached'] == 0) and (end['Text'] == first['Text']), end
    report['passed'] = True
except Exception as error:
    report.update(error=str(error), lastState=read())
    raise
finally:
    try:
        if d is not None:
            events = []
            while d.pending_events():
                e = d.next_event()
                events.append({'type': e.type, 'keycode': getattr(e, 'detail', None)})
            report['focusedWindowEvents'] = events
        (base / (name + '-report.json')).write_text(json.dumps(report, indent=2) + '\n')
    finally:
        try:
            if pointer is not None:
                try:
                    if pointer.poll() is None:
                        if pressed:
                            command('B 0')
                        pointer.stdin.close()
                        pointer.wait(timeout=3)
                finally:
                    stop(pointer)
        finally:
            stop(p)
            log.close()
