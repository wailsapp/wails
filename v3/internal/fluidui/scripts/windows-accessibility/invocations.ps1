using namespace System.Windows.Automation
param([Parameter(Mandatory=$true)][string]$Fixture,[Parameter(Mandatory=$true)][string]$Directory)
$ErrorActionPreference='Stop'
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes,WindowsBase
Add-Type -ReferencedAssemblies UIAutomationClient,UIAutomationTypes,WindowsBase -TypeDefinition @'
using System;
using System.Collections.Concurrent;
using System.Runtime.InteropServices;
using System.Windows.Automation;
public static class InvocationClient {
 public static string StatePath;
 public static string ReadState() {
  using(var stream=new System.IO.FileStream(StatePath,System.IO.FileMode.Open,System.IO.FileAccess.Read,System.IO.FileShare.ReadWrite|System.IO.FileShare.Delete))
  using(var reader=new System.IO.StreamReader(stream)) return reader.ReadToEnd();
 }
 public static ConcurrentQueue<string> CompletedState = new ConcurrentQueue<string>();
 public static ConcurrentQueue<string> Events = new ConcurrentQueue<string>();
 public static ConcurrentQueue<string> RemovedEvents = new ConcurrentQueue<string>();
 public static ConcurrentQueue<string> RemovedStates = new ConcurrentQueue<string>();
 public static AutomationEventHandler RemovedHandler = (s,e) => {
  try { RemovedStates.Enqueue(ReadState()); RemovedEvents.Enqueue(((AutomationElement)s).Cached.Name); }
  catch(Exception ex) { RemovedEvents.Enqueue("ERROR:"+ex.GetType().Name); }
 };
 public static ConcurrentQueue<string> MenuEvents = new ConcurrentQueue<string>();
 public static ConcurrentQueue<string> MenuStates = new ConcurrentQueue<string>();
 public static AutomationEventHandler MenuHandler = (s,e) => {
  try { MenuStates.Enqueue(ReadState()); MenuEvents.Enqueue(((AutomationElement)s).Cached.Name); }
  catch(Exception ex) { MenuEvents.Enqueue("ERROR:"+ex.GetType().Name); }
 };
 public static AutomationEventHandler Handler = (s,e) => {
  var element=(AutomationElement)s;
  try { CompletedState.Enqueue(ReadState()); } catch(Exception ex) {CompletedState.Enqueue("ERROR:"+ex.GetType().Name);}
  try { Events.Enqueue(element.Cached.Name); }
  catch(Exception ex) { Events.Enqueue("ERROR:"+ex.GetType().Name); }
 };
 [StructLayout(LayoutKind.Sequential)] public struct Point {public int X,Y;}
 [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
 [DllImport("user32.dll")] static extern IntPtr WindowFromPoint(Point point);
 [DllImport("user32.dll")] static extern IntPtr GetAncestor(IntPtr window,uint flags);
 public static bool OwnsPoint(IntPtr window,int x,int y){return GetAncestor(WindowFromPoint(new Point{X=x,Y=y}),2)==window;}
 [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr window);
 [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y);
 [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint x,uint y,uint d,UIntPtr extra);
 [DllImport("user32.dll")] public static extern void keybd_event(byte key,byte scan,uint flags,UIntPtr extra);
}
'@
$state=Join-Path $Directory 'state.json'
$result=Join-Path $Directory 'result.json'
[InvocationClient]::StatePath=$state
Remove-Item $state,$result -ErrorAction SilentlyContinue
$process=$null
$checks=[System.Collections.Generic.List[string]]::new()
function Wait-For([scriptblock]$Check,[string]$Description) {
 $deadline=[DateTime]::UtcNow.AddSeconds(12)
 do { if (& $Check) { return }; Start-Sleep -Milliseconds 40 } while([DateTime]::UtcNow -lt $deadline)
 throw "Timeout: $Description"
}
function State { if(Test-Path $state){ [InvocationClient]::ReadState() | ConvertFrom-Json } }
function Count([string]$id) { $s=State; if($s){ return [int]$s.Counts.$id }; return 0 }
function Events { return [InvocationClient]::Events.ToArray() }
function Assert-Events([int]$number,[string]$description) {
 Wait-For { [InvocationClient]::Events.Count -ge $number } $description
 Start-Sleep -Milliseconds 300
 if([InvocationClient]::Events.Count -ne $number){ throw "$description duplicate/missing: $(Events | ConvertTo-Json -Compress)" }
 $checks.Add($description)
}
function Center($element) { $r=$element.Current.BoundingRectangle; @([int]($r.X+$r.Width/2),[int]($r.Y+$r.Height/2)) }
function Assert-InputOwner($point) {
 $hwnd=[IntPtr]$window.Current.NativeWindowHandle
 if([InvocationClient]::GetForegroundWindow() -ne $hwnd){throw 'Owned fixture lost foreground before input'}
 if(![InvocationClient]::OwnsPoint($hwnd,$point[0],$point[1])){throw 'Another native window covers the owned input target'}
}
function Mouse([uint32]$flag) { [InvocationClient]::mouse_event($flag,0,0,0,[UIntPtr]::Zero) }
try {
 $process=Start-Process -FilePath $Fixture -ArgumentList @('-state',$state,'-timeout','3m') -WorkingDirectory (Split-Path $Fixture) -PassThru -RedirectStandardOutput (Join-Path $Directory 'fixture.stdout') -RedirectStandardError (Join-Path $Directory 'fixture.stderr')
 Wait-For { $s=State; $s -and $s.PID -eq $process.Id } 'owned current process readiness'
 $script:window=$null
 Wait-For { $script:window=[AutomationElement]::RootElement.FindFirst([TreeScope]::Children,[PropertyCondition]::new([AutomationElement]::ProcessIdProperty,$process.Id)); $null -ne $script:window } 'native window'
 [void][InvocationClient]::SetForegroundWindow([IntPtr]$window.Current.NativeWindowHandle)
 Wait-For {[InvocationClient]::GetForegroundWindow() -eq [IntPtr]$window.Current.NativeWindowHandle} 'owned HWND foreground'
 function Find([string]$name) { $window.FindFirst([TreeScope]::Descendants,[AndCondition]::new([PropertyCondition]::new([AutomationElement]::NameProperty,$name),[PropertyCondition]::new([AutomationElement]::ControlTypeProperty,[ControlType]::Button))) }
 $script:run=$null
 Wait-For { $script:run=Find 'Run command'; $null -ne $script:run } 'command semantics'
 $remove=Find 'Remove command'; $disabled=Find 'Disabled command'; $reject=Find 'Reject command'
 if(!$remove -or !$disabled -or !$reject){throw 'Incomplete fixture'}
 $cache=[CacheRequest]::new(); $cache.Add([AutomationElement]::NameProperty)
 $scope=$cache.Activate()
 try { [Automation]::AddAutomationEventHandler([InvokePattern]::InvokedEvent,$window,[TreeScope]::Subtree,[InvocationClient]::Handler); [Automation]::AddAutomationEventHandler([InvokePattern]::InvokedEvent,$remove,[TreeScope]::Element,[InvocationClient]::RemovedHandler) } finally {$scope.Dispose()}
 $point=Center $run
 Assert-InputOwner $point
 [void][InvocationClient]::SetCursorPos($point[0],$point[1]); Start-Sleep -Milliseconds 200
 Mouse 2; Start-Sleep -Milliseconds 100
 $r=$window.Current.BoundingRectangle
 [void][InvocationClient]::SetCursorPos([int]($r.Right-8),[int]($r.Bottom-8)); Mouse 4
 Start-Sleep -Milliseconds 400
 if((Count 'run') -ne 0 -or [InvocationClient]::Events.Count -ne 0){throw 'Cancelled pointer emitted completion'}
 $checks.Add('hover and cancelled pointer produce no completion')
 Assert-InputOwner $point
 [void][InvocationClient]::SetCursorPos($point[0],$point[1]); Mouse 2; Start-Sleep -Milliseconds 100; Mouse 4
 Wait-For {(Count 'run') -eq 1} 'pointer callback'; Assert-Events 1 'pointer completion exactly once'
 $run.SetFocus(); Wait-For {(State).Focus -eq 'run'} 'keyboard focus acknowledged'
 [InvocationClient]::keybd_event(13,0,0,[UIntPtr]::Zero); Start-Sleep -Milliseconds 100; [InvocationClient]::keybd_event(13,0,2,[UIntPtr]::Zero)
 Wait-For {(Count 'run') -eq 2} 'keyboard callback'; Assert-Events 2 'keyboard completion exactly once'
 ([InvokePattern]$run.GetCurrentPattern([InvokePattern]::Pattern)).Invoke()
 Wait-For {(Count 'run') -eq 3} 'UIA callback'; Assert-Events 3 'UIA completion exactly once'
 try { ([InvokePattern]$disabled.GetCurrentPattern([InvokePattern]::Pattern)).Invoke() } catch {}
 ([InvokePattern]$reject.GetCurrentPattern([InvokePattern]::Pattern)).Invoke()
 Start-Sleep -Milliseconds 500
 if((Count 'disabled') -ne 0 -or [InvocationClient]::Events.Count -ne 3){throw 'Rejected or disabled command emitted completion'}
 $checks.Add('disabled and rejected commands produce no completion')
 $menu=Find 'Commands'
 for($pass=1;$pass -le 2;$pass++) {
  ([ExpandCollapsePattern]$menu.GetCurrentPattern([ExpandCollapsePattern]::Pattern)).Expand()
  $script:item=$null
  Wait-For { $script:item=$window.FindFirst([TreeScope]::Descendants,[AndCondition]::new([PropertyCondition]::new([AutomationElement]::NameProperty,'Menu command'),[PropertyCondition]::new([AutomationElement]::ControlTypeProperty,[ControlType]::MenuItem))); $null -ne $script:item } 'menu part exposure'
  $scope=$cache.Activate()
  try {[Automation]::AddAutomationEventHandler([InvokePattern]::InvokedEvent,$item,[TreeScope]::Element,[InvocationClient]::MenuHandler)} finally {$scope.Dispose()}
  if($pass -eq 1){$p=Center $item; Assert-InputOwner $p; [void][InvocationClient]::SetCursorPos($p[0],$p[1]); Mouse 2; Start-Sleep -Milliseconds 100; Mouse 4}
  else {([InvokePattern]$item.GetCurrentPattern([InvokePattern]::Pattern)).Invoke()}
  Wait-For {(Count 'menu') -eq $pass} 'menu callback'
  Wait-For {[InvocationClient]::MenuEvents.Count -ge $pass} 'menu completion'
  Start-Sleep -Milliseconds 300
  if([InvocationClient]::MenuEvents.Count -ne $pass){throw 'Menu part emitted duplicate completion'}
 }
 if(([InvocationClient]::MenuEvents.ToArray() -join '|') -ne 'Menu command|Menu command'){throw 'Menu event used trigger identity'}
 $checks.Add('dismissing menu pointer and UIA completion use part identity exactly once')
 $stale=[InvokePattern]$remove.GetCurrentPattern([InvokePattern]::Pattern)
 # An immediately removed source can leave its ancestor's subscription scope.
 # Subscribe directly and prefetch its cache, as required for disappearing UIA elements.
 $stale.Invoke(); Wait-For {(Count 'remove') -eq 1} 'self removal callback'
 Wait-For {[InvocationClient]::RemovedEvents.Count -ge 1} 'self-removing cached source event'
 Start-Sleep -Milliseconds 300
 if([InvocationClient]::RemovedEvents.Count -ne 1){throw 'Removed source completion duplicated'}
 $checks.Add('self-removing source completion retained')
 Wait-For {$null -eq (Find 'Remove command')} 'removed semantics'
 try {$stale.Invoke()} catch {}
 Start-Sleep -Milliseconds 400
 if([InvocationClient]::RemovedEvents.Count -ne 1){throw 'Stale command emitted duplicate'}
 $actual=Events
 if(@($actual | Where-Object {$_ -eq 'Run command'}).Count -ne 3 -or @($actual | Where-Object {$_ -eq 'Remove command'}).Count -gt 1 -or @($actual | Where-Object {$_ -ne 'Run command' -and $_ -ne 'Remove command' -and $_ -ne 'Menu command'}).Count -ne 0){throw "Wrong cached sources: $actual"}
 $removed=[InvocationClient]::RemovedEvents.ToArray()
 if(($removed -join '|') -ne 'Remove command'){throw 'Wrong removed source cache'}
 $checks.Add('stale source rejected without duplicate')
 $completionStates=@([InvocationClient]::CompletedState.ToArray() | ForEach-Object {$_ | ConvertFrom-Json})
 for($i=0;$i -lt 3;$i++){if([int]$completionStates[$i].Counts.run -ne $i+1){throw 'Event preceded application completion'}}
 if([int](([InvocationClient]::RemovedStates.ToArray()[0] | ConvertFrom-Json).Counts.remove) -ne 1){throw 'Removal event preceded callback'}
 $menuStates=@([InvocationClient]::MenuStates.ToArray() | ForEach-Object {$_ | ConvertFrom-Json})
 for($i=0;$i -lt 2;$i++){if([int]$menuStates[$i].Counts.menu -ne $i+1){throw 'Menu event preceded callback'}}
 $checks.Add('all subscriber callbacks observe completed application state')
 @{passed=$true;checks=$checks.ToArray();events=$actual;removedEvents=$removed;menuEvents=[InvocationClient]::MenuEvents.ToArray();state=(State)} | ConvertTo-Json -Depth 6 | Set-Content $result
} catch {
 @{passed=$false;error=$_.ToString();checks=$checks.ToArray();events=(Events);removedEvents=[InvocationClient]::RemovedEvents.ToArray();state=(State)} | ConvertTo-Json -Depth 6 | Set-Content $result
 throw
} finally {
 try { [Automation]::RemoveAllEventHandlers() } catch {}
 if($process -and !$process.HasExited){ [void]$process.CloseMainWindow(); if(!$process.WaitForExit(5000)){Stop-Process -Id $process.Id} }
}
