#!/usr/bin/python3
import argparse, json, os, pathlib
import gi
gi.require_version('Gtk', '4.0')
gi.require_version('Gdk', '4.0')
from gi.repository import Gtk, Gdk, GLib
p = argparse.ArgumentParser()
p.add_argument('-state', required=True)
args = p.parse_args()
path = pathlib.Path(args.state)
s = {'PID': os.getpid(), 'Tab': {'X': 0, 'Y': 0, 'W': 500, 'H': 200}, 'NormalKeys': 0, 'Started': 0, 'Ended': 0, 'Detached': 0, 'Active': False, 'Cancelled': False, 'Accepted': False, 'LayoutPreserved': True, 'Text': 'Owned plain GTK drag source'}
app = Gtk.Application(application_id='ai.taliesin.fluidui.tabcancel.reference')

def activate(app):
    window = Gtk.ApplicationWindow(application=app, title='Owned plain GTK drag source')
    window.set_default_size(1000, 700)
    box = Gtk.Box(orientation=Gtk.Orientation.VERTICAL)
    label = Gtk.Label(label=s['Text'])
    label.set_size_request(500, 200)
    label.set_focusable(True)
    box.append(label)
    window.set_child(box)
    source = Gtk.DragSource()
    source.set_actions(Gdk.DragAction.MOVE)
    source.set_content(Gdk.ContentProvider.new_for_value('fluidui-owned-standard-reference'))

    def begin(*_):
        s['Started'] += 1
        s['Active'] = True
        print('GTK_DRAG_BEGIN', flush=True)

    def cancel(_source, _drag, reason):
        s['Cancelled'] = reason != Gdk.DragCancelReason.NO_TARGET
        print('GTK_CANCEL', reason, flush=True)
        return True

    def end(_source, _drag, accepted):
        s['Active'] = False
        s['Ended'] += 1
        s['Accepted'] = accepted
        print('GTK_END', s['Cancelled'], flush=True)
    source.connect('drag-begin', begin)
    source.connect('drag-cancel', cancel)
    source.connect('drag-end', end)
    label.add_controller(source)
    keys = Gtk.EventControllerKey()

    def key(_controller, keyval, *_):
        print('GTK_KEY', keyval, s['Active'], flush=True)
        if keyval == Gdk.KEY_Escape:
            s['NormalKeys'] += 1
            if s['Active']:
                source.drag_cancel()
        return False
    keys.connect('key-pressed', key)
    window.add_controller(keys)

    def save():
        s['Text'] = label.get_label()
        s['Tab']['W'] = label.get_width()
        s['Tab']['H'] = label.get_height()
        temporary = path.with_suffix('.tmp')
        temporary.write_text(json.dumps(s))
        temporary.replace(path)
        return True
    GLib.timeout_add(30, save)
    window.present()
    label.grab_focus()
app.connect('activate', activate)
app.run([])
