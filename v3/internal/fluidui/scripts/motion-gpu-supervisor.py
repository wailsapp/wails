"""Monitor Linux GPU faults and retain verified hardware-rendering evidence."""
import argparse, datetime, json, os, pathlib, re, signal, subprocess, sys, time
parser=argparse.ArgumentParser()
parser.add_argument('--smoke',action='store_true')
parser.add_argument('--exercise',action='store_true')
parser.add_argument('--frames',type=int,default=0)
parser.add_argument('--shape',choices=['helix','orbit','wave','wails'],default='helix')
parser.add_argument('--demo',choices=['motion','catalog'],default='motion')
parser.add_argument('--component',default='chart')
parser.add_argument('--light',action='store_true')
parser.add_argument('--theme')
parser.add_argument('--radius',type=float)
args=parser.parse_args()
if sys.platform != 'linux':
    parser.error('this NVIDIA kernel-journal supervisor requires Linux; on macOS use scripts/check-macos.py or run artifacts/motion directly')
if args.demo == 'catalog' and args.exercise:
    parser.error('--exercise is available for the motion demo; use --smoke for the catalog')
if args.demo != 'catalog' and (args.theme is not None or args.radius is not None):
    parser.error('--theme and --radius apply to the catalog demo')
root=pathlib.Path(__file__).resolve().parent.parent
mode='exercise' if args.exercise else 'smoke' if args.smoke else 'live'
art=root/'artifacts'
art.mkdir(parents=True,exist_ok=True)
started=datetime.datetime.now().astimezone().isoformat(timespec='seconds')
errors=re.compile(r'NVRM: Xid|GPU is probably locked|GSP.*Timeout|dmaAllocMapping.*can.t alloc|nvAssert.*NO_MEMORY',re.I)
if args.demo == 'catalog':
    command=[str(art/'catalog'),'--component',args.component]
    if args.theme is not None: command+=['--theme',args.theme]
    if args.radius is not None: command+=['--radius',str(args.radius)]
    if not args.light: command+=['--dark']
    if args.smoke: command+=['--frames',str(args.frames or 180)]
else:
    command=[str(art/'motion'),'--hardware','--shape',args.shape]
    if args.light: command+=['--light']
    if args.exercise: command+=['--exercise','--diagnostics',str(art/'gpu-hardware-exercise-diagnostics.json')]
    elif args.smoke: command+=['--frames',str(args.frames or 180),'--diagnostics',str(art/'gpu-hardware-animation-diagnostics.json'),'--cpu-profile',str(art/'gpu-hardware-animation.pprof')]
# The application owns backend selection and rejects implicit software drivers.
# Preserve the caller's environment so conflicting settings fail explicitly.
env=os.environ.copy()
prefix='catalog' if args.demo == 'catalog' else 'forma'
log=(art/f'{prefix}-gpu-hardware-{mode}.log').open('w')
child=subprocess.Popen(command,cwd=root,env=env,stdout=log,stderr=subprocess.STDOUT,start_new_session=True)
metadata={'pid':child.pid,'started':started,'command':command,'mode':mode,
          'scope':'Verified hardware GPU rendering plus Linux kernel-fault monitoring; library mappings are supplementary evidence'}
meta=art/f'{prefix}-gpu-hardware-{mode}.json'
meta.write_text(json.dumps(metadata,indent=2)+'\n')
print(json.dumps(metadata),flush=True)
seen_driver=False
begin=time.monotonic()
last_check=begin-1
try:
    while child.poll() is None:
        now=time.monotonic()
        if not seen_driver:
            try:
                maps=pathlib.Path(f'/proc/{child.pid}/maps').read_text()
                libraries=sorted(set(line.split()[-1] for line in maps.splitlines() if re.search(r'lib(nvidia-glcore|GLX_nvidia|nvidia-eglcore)',line)))
                devices=[]
                for fd in pathlib.Path(f'/proc/{child.pid}/fd').iterdir():
                    try:
                        target=os.readlink(fd)
                    except FileNotFoundError:
                        continue
                    if target.startswith('/dev/nvidia') or target.startswith('/dev/dri'):
                        devices.append(target)
                if libraries and devices:
                    cpu_libraries=sorted(set(line.split()[-1] for line in maps.splitlines() if re.search(r'lib(skia|cairo|pango)',line)))
                    metadata.update(driverLibraries=libraries,graphicsDevices=sorted(set(devices)),cpuRasterLibraries=cpu_libraries)
                    meta.write_text(json.dumps(metadata,indent=2)+'\n')
                    print(json.dumps({'driverLibraries':libraries,'graphicsDevices':sorted(set(devices))}),flush=True)
                    seen_driver=True
            except FileNotFoundError:
                pass
        if now-last_check>=1:
            last_check=now
            journal=subprocess.run(['journalctl','-b','0','-k','--since',started,'--no-pager','-o','short-iso'],text=True,capture_output=True,timeout=3)
            if journal.returncode:
                raise RuntimeError('Cannot monitor kernel journal: '+journal.stderr.strip())
            faults=[line for line in journal.stdout.splitlines() if errors.search(line)]
            if faults:
                (art/f'{prefix}-gpu-hardware-{mode}-faults.log').write_text('\n'.join(faults)+'\n')
                raise RuntimeError('New GPU fault detected; stopping owned demo, no retry.')
        if (args.smoke or args.exercise) and now-begin>20:
            raise RuntimeError('Native smoke test exceeded 20 seconds; stopping owned demo.')
        time.sleep(.2)
    metadata.update(exitCode=child.returncode,elapsedSeconds=round(time.monotonic()-begin,3))
    if child.returncode == 0:
        report=json.loads(diagnostics.read_text())
        device=report.get('device',{})
        submissions=sum(frame.get('backend_draw_submissions',0) for frame in report.get('frames',[]))
        if (report.get('initialized') is not True or device.get('verified') is not True or
                device.get('graphics_library') != 'OpenGL' or device.get('api') != 'OpenGL' or
                not device.get('device') or device.get('software') is not False or
                device.get('test_only_software') is not False or submissions <= 0):
            raise RuntimeError('Application did not report verified hardware GPU initialization and drawing.')
        if args.exercise and len(report.get('completed_exercise_steps',[])) != 5:
            raise RuntimeError('GPU interaction exercise did not complete all five steps.')
        metadata.update(gpu=report,passed=True)
    meta.write_text(json.dumps(metadata,indent=2)+'\n')
    print(json.dumps(metadata),flush=True)
    if child.returncode: raise SystemExit(child.returncode)
except Exception as error:
    metadata.update(passed=False,error=str(error),elapsedSeconds=round(time.monotonic()-begin,3))
    meta.write_text(json.dumps(metadata,indent=2)+'\n')
    raise
finally:
    if child.poll() is None:
        os.killpg(child.pid,signal.SIGTERM)
        try: child.wait(timeout=2)
        except subprocess.TimeoutExpired:
            os.killpg(child.pid,signal.SIGKILL)
    log.close()
