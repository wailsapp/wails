import dbus, json, math, os, pathlib, secrets, subprocess, sys, time
from observation_ready import wait_ready
from Xlib import X, display, protocol
from Xlib.ext import xtest

base=pathlib.Path(sys.argv[3]).resolve()
name,binary=sys.argv[1:3]
nonce=secrets.token_hex(16)
env=os.environ.copy()
env.update(GDK_BACKEND='x11',LD_PRELOAD=str(base/'trace.so'),FLUIDUI_BORDER_TRACE=str(base/(name+'-native.jsonl')),FLUIDUI_PERF_RUN_NONCE=nonce)
env.pop('WAYLAND_DISPLAY',None)
log=(base/(name+'.log')).open('w')
extra=['-cpu',str(base/(name+'.cpu'))] if os.getenv('BORDER_CPU_PROFILE') else []
p=subprocess.Popen([binary,'-gallery','-demand','-external-drag','18s','-output',str(base/(name+'.json'))]+extra,env=env,stdout=log,stderr=subprocess.STDOUT)
def run(*args): return subprocess.check_output(args,text=True).strip()
def fields(text): return dict(line.split('=',1) for line in text.splitlines())
old=fields(run('xdotool','getmouselocation','--shell'))
bus=dbus.SessionBus()
remote=dbus.Interface(bus.get_object('org.kde.KWin','/org/kde/KWin/EIS/RemoteDesktop'),'org.kde.KWin.EIS.RemoteDesktop')
fd,cookie=remote.connectToEIS(dbus.Int32(2));fd=fd.take()
pointer=subprocess.Popen([str(base/'pointer_ei'),str(fd)],pass_fds=[fd],stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True)
os.close(fd)
if pointer.stdout.readline().strip()!='READY': raise RuntimeError('private compositor pointer unavailable')
def command(line):
 pointer.stdin.write(line+'\n');pointer.stdin.flush()
 if pointer.stdout.readline().strip()!='OK': raise RuntimeError('private compositor input failed')
def move(x,y): command(f'M {x} {y}')
def button(down): command(f'B {int(down)}')
def process_cpu():
 values=pathlib.Path(f'/proc/{p.pid}/stat').read_text().rsplit(')',1)[1].split()
 return (int(values[11])+int(values[12]))/os.sysconf('SC_CLK_TCK')
def cpu_sample():
 values=list(map(int,pathlib.Path('/proc/stat').read_text().splitlines()[0].split()[1:]))
 return sum(values),values[3]+values[4]
resizing=False
try:
 deadline=time.monotonic()+10
 win=None
 while time.monotonic()<deadline:
  if p.poll() is not None: raise RuntimeError('probe exited before window appeared')
  found=subprocess.run(['xdotool','search','--onlyvisible','--pid',str(p.pid)],text=True,capture_output=True)
  if found.returncode==0: win=found.stdout.splitlines()[0]; break
  time.sleep(.1)
 if win is None: raise RuntimeError('owned window not found')
 assert run('xdotool','getwindowpid',win)==str(p.pid)
 run('xdotool','windowmove',win,'900','100')
 run('xdotool','windowactivate','--sync',win)
 ready=wait_ready(p,base/(name+'.log'),nonce,timeout=10)
 time.sleep(2.5)
 def guard():
  active=run('xdotool','getactivewindow')
  if p.poll() is not None or active!=win: raise RuntimeError(f'owned probe lost foreground: active={active} owned={win} exited={p.poll()}')
 guard()
 geo=fields(run('xdotool','getwindowgeometry','--shell',win));x,y=int(geo['X']),int(geo['Y'])
 d=display.Display();root=d.screen().root
 prop=d.create_resource_object('window',int(win)).get_full_property(d.intern_atom('_NET_WM_SYNC_REQUEST_COUNTER'),X.AnyPropertyType)
 counters=list(map(int,prop.value)) if prop else []
 frame=d.create_resource_object('window',int(win)).get_full_property(d.intern_atom('_NET_FRAME_EXTENTS'),X.AnyPropertyType)
 extents=list(map(int,frame.value)) if frame else []
 move(x+int(geo['WIDTH'])+2,y+int(geo['HEIGHT'])+2)
 if root.query_pointer().mask & (X.Button1Mask|X.Button2Mask|X.Button3Mask): raise RuntimeError('a pointer button is already held')
 button(True);resizing=True
 time.sleep(.2)
 started=time.monotonic();start_ns=time.time_ns();moves=0;cpu_before=cpu_sample();process_before=process_cpu()
 positions=[]
 for step in range(480):
  guard()
  phase=step/60*math.pi
  w=1100+int(200*math.sin(phase));h=760+int(120*math.sin(phase))
  move(x+w+2,y+h+2);moves+=1
  positions.append([time.time_ns(),w,h])
  time.sleep(max(0,started+(step+1)/60-time.monotonic()))
 button(False);resizing=False
 end_ns=time.time_ns();cpu_after=cpu_sample();process_after=process_cpu()
 busy=1-(cpu_after[1]-cpu_before[1])/(cpu_after[0]-cpu_before[0])
 (base/(name+'-driver.json')).write_text(json.dumps({'observation_ready':ready,'process_cpu_seconds':process_after-process_before,'host_cpu_busy_percent':busy*100,'pid':p.pid,'window':int(win),'counter_ids':counters,'frame_extents':extents,'moves':moves,'positions':positions,'start_ns':start_ns,'end_ns':end_ns,'elapsed':time.monotonic()-started,'final':fields(run('xdotool','getwindowgeometry','--shell',win))},indent=2)+'\n')
 if p.wait(timeout=10)!=0: raise RuntimeError('probe failed; see log')
 result=json.loads((base/(name+'.json')).read_text())
 if result['External']['StartNS']!=ready['start_ns']: raise RuntimeError('readiness marker does not identify measured observation')
finally:
 if resizing: button(False)
 if pointer.poll() is None:
  move(int(old['X']),int(old['Y']));pointer.stdin.close();pointer.wait(timeout=3)
 if p.poll() is None: p.terminate();p.wait(timeout=5)
 log.close()
