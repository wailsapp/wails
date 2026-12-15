param(
    [string]$OutputDirectory,
    [ValidateRange(600, 7200)][int]$Frames = 1800,
    [ValidateRange(30, 300)][int]$TimeoutSeconds = 120,
    [switch]$SkipGallery,
    [switch]$SkipMotion
)

# Capture and exercise only the two processes started by this script. Keyboard
# and button messages go directly to their HWNDs; clipboard data is never used.
$ErrorActionPreference = 'Stop'
if ($SkipGallery -and $SkipMotion) { throw 'Select at least one application to validate' }
$repo = Split-Path -Parent $PSScriptRoot
. "$PSScriptRoot\assert-gpu-report.ps1"
if (-not $OutputDirectory) {
    $OutputDirectory = Join-Path $repo ('artifacts/windows/desktop-' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
}
$OutputDirectory = [IO.Path]::GetFullPath($OutputDirectory)
[IO.Directory]::CreateDirectory($OutputDirectory) | Out-Null
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Windows.Forms
if (-not ('FluidUIDesktopProbe' -as [type])) {
    Add-Type -ReferencedAssemblies System.Drawing,System.Windows.Forms -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Drawing;
using System.Drawing.Imaging;
using System.Runtime.InteropServices;
using System.Text;

public static class FluidUIDesktopProbe {
    [StructLayout(LayoutKind.Sequential)] public struct Rect { public int Left, Top, Right, Bottom; }
    [StructLayout(LayoutKind.Sequential)] public struct Point { public int X, Y; }
    public class Frame {
        public string Path, Method;
        public int Width, Height, Colors;
        public double Mean, DominantFraction;
    }
    private delegate bool EnumProc(IntPtr hwnd, IntPtr parameter);
    [DllImport("user32.dll")] private static extern bool EnumWindows(EnumProc callback, IntPtr parameter);
    [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr hwnd);
    [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr hwnd, out uint process);
    [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr hwnd, out Rect rect);
    [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr hwnd, out Rect rect);
    [DllImport("user32.dll")] public static extern bool ClientToScreen(IntPtr hwnd, ref Point point);
    [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr hwnd, IntPtr after, int x, int y, int width, int height, uint flags);
    [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr hwnd, int command);
    [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hwnd);
    [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll")] public static extern bool GetCursorPos(out Point point);
    [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
    [DllImport("user32.dll")] private static extern IntPtr WindowFromPoint(Point point);
    [DllImport("user32.dll")] private static extern IntPtr GetAncestor(IntPtr hwnd, uint flags);
    [DllImport("user32.dll")] private static extern bool PrintWindow(IntPtr hwnd, IntPtr hdc, uint flags);
    [DllImport("user32.dll", CharSet=CharSet.Unicode)] private static extern int GetWindowText(IntPtr hwnd, StringBuilder text, int size);
    [DllImport("user32.dll")] private static extern uint MapVirtualKey(uint code, uint kind);
    [DllImport("user32.dll", SetLastError=true)] private static extern bool PostMessage(IntPtr hwnd, uint message, IntPtr wparam, IntPtr lparam);
    [DllImport("user32.dll")] private static extern bool SetProcessDpiAwarenessContext(IntPtr context);
    [DllImport("user32.dll")] public static extern uint GetDpiForWindow(IntPtr hwnd);
    [DllImport("kernel32.dll", SetLastError=true)] private static extern IntPtr OpenProcess(uint access, bool inherit, int pid);
    [DllImport("kernel32.dll", SetLastError=true)] private static extern bool GetExitCodeProcess(IntPtr process, out uint code);
    [DllImport("kernel32.dll")] public static extern bool CloseHandle(IntPtr handle);

    public static IntPtr RetainProcess(int pid) {
        IntPtr handle = OpenProcess(0x1000, false, pid);
        if (handle == IntPtr.Zero) throw new InvalidOperationException("Unable to retain owned process for exit verification");
        return handle;
    }
    public static uint ExitCode(IntPtr process) {
        uint code;
        if (!GetExitCodeProcess(process, out code)) throw new InvalidOperationException("Unable to read owned process exit status");
        return code;
    }

    public static void EnableDPI() { SetProcessDpiAwarenessContext(new IntPtr(-4)); }
    public static bool Owned(IntPtr hwnd, int pid) {
        uint actual; GetWindowThreadProcessId(hwnd, out actual);
        return hwnd != IntPtr.Zero && actual == (uint)pid;
    }
    public static IntPtr Find(int pid) {
        IntPtr found = IntPtr.Zero;
        EnumWindows(delegate(IntPtr hwnd, IntPtr unused) {
            Rect r;
            if (Owned(hwnd, pid) && IsWindowVisible(hwnd) && GetClientRect(hwnd, out r) && r.Right > 100 && r.Bottom > 100) {
                found = hwnd; return false;
            }
            return true;
        }, IntPtr.Zero);
        return found;
    }
    public static string Title(IntPtr hwnd) {
        StringBuilder s = new StringBuilder(512); GetWindowText(hwnd, s, s.Capacity); return s.ToString();
    }
    public static void Key(IntPtr hwnd, int key, bool down) {
        int scan = (int)MapVirtualKey((uint)key, 0);
        int flags = 1 | (scan << 16);
        if (!down) flags |= unchecked((int)0xc0000000);
        if (!PostMessage(hwnd, down ? 0x100u : 0x101u, new IntPtr(key), new IntPtr(flags)))
            throw new InvalidOperationException("Unable to post key to owned window");
    }
    public static Point PositionPointer(IntPtr hwnd, int x, int y) {
        Point p = new Point { X = x, Y = y };
        if (!ClientToScreen(hwnd, ref p) || !SetCursorPos(p.X, p.Y)) throw new InvalidOperationException("Unable to position pointer");
        if (GetAncestor(WindowFromPoint(p), 2) != hwnd) throw new InvalidOperationException("Owned window is occluded at pointer target");
        PostMessage(hwnd, 0x200, IntPtr.Zero, new IntPtr((y << 16) | (x & 0xffff)));
        return p;
    }
    public static void Button(IntPtr hwnd, int x, int y, bool down) {
        if (!PostMessage(hwnd, down ? 0x201u : 0x202u, new IntPtr(down ? 1 : 0), new IntPtr((y << 16) | (x & 0xffff))))
            throw new InvalidOperationException("Unable to post button to owned window");
    }
    public static void ResizeClient(IntPtr hwnd, int width, int height) {
        Rect client, window;
        if (!GetClientRect(hwnd, out client) || !GetWindowRect(hwnd, out window)) throw new InvalidOperationException("Unable to inspect owned window size");
        if (!SetWindowPos(hwnd, IntPtr.Zero, 0, 0, width + window.Right - window.Left - client.Right,
                height + window.Bottom - window.Top - client.Bottom, 0x16)) throw new InvalidOperationException("Unable to resize owned window");
    }
    private static Frame Statistics(Bitmap bitmap) {
        Dictionary<int, int> colors = new Dictionary<int, int>();
        double sum = 0; int count = 0, maximum = 0;
        for (int y = 0; y < bitmap.Height; y += 4) for (int x = 0; x < bitmap.Width; x += 4) {
            Color color = bitmap.GetPixel(x, y);
            int rgb = color.ToArgb() & 0xffffff;
            int n; colors.TryGetValue(rgb, out n); colors[rgb] = ++n;
            maximum = Math.Max(maximum, n); sum += (color.R + color.G + color.B) / 3.0; count++;
        }
        return new Frame { Width = bitmap.Width, Height = bitmap.Height, Colors = colors.Count, Mean = sum / count, DominantFraction = maximum / (double)count };
    }
    public static Frame Capture(IntPtr hwnd, string path) {
        Rect client;
        if (!GetClientRect(hwnd, out client) || client.Right < 100 || client.Bottom < 100) throw new InvalidOperationException("Owned window has no usable client area");
        using (Bitmap bitmap = new Bitmap(client.Right, client.Bottom, PixelFormat.Format32bppArgb)) {
            bool printed;
            using (Graphics g = Graphics.FromImage(bitmap)) {
                IntPtr hdc = g.GetHdc();
                try { printed = PrintWindow(hwnd, hdc, 3); } finally { g.ReleaseHdc(hdc); }
            }
            Frame result = Statistics(bitmap);
            string method = "PrintWindow client/full-content";
            if (!printed || result.Colors < 32 || result.DominantFraction > .995) {
                if (GetForegroundWindow() != hwnd) throw new InvalidOperationException("Cannot screen-capture an unfocused owned window");
                Point origin = new Point(); ClientToScreen(hwnd, ref origin);
                using (Graphics g = Graphics.FromImage(bitmap)) g.CopyFromScreen(origin.X, origin.Y, 0, 0, bitmap.Size);
                result = Statistics(bitmap); method = "desktop client-area capture";
            }
            if (result.Colors < 32 || result.DominantFraction > .995) throw new InvalidOperationException("Owned window capture is blank or unpainted");
            bitmap.Save(path, ImageFormat.Png); result.Path = path; result.Method = method; return result;
        }
    }
    public static double Difference(string before, string after) {
        using (Bitmap a = new Bitmap(before)) using (Bitmap b = new Bitmap(after)) {
            if (a.Size != b.Size) throw new InvalidOperationException("Comparison sizes differ");
            int changed = 0, count = 0;
            for (int y = 0; y < a.Height; y += 4) for (int x = 0; x < a.Width; x += 4) {
                Color p = a.GetPixel(x, y), q = b.GetPixel(x, y);
                if (Math.Abs(p.R-q.R) + Math.Abs(p.G-q.G) + Math.Abs(p.B-q.B) > 24) changed++;
                count++;
            }
            return changed / (double)count;
        }
    }
}
'@
}
[FluidUIDesktopProbe]::EnableDPI()
$originalForeground = [FluidUIDesktopProbe]::GetForegroundWindow()
$originalPointer = New-Object FluidUIDesktopProbe+Point
[FluidUIDesktopProbe]::GetCursorPos([ref]$originalPointer) | Out-Null
$script:lastPointer = $null
$previousDriver = $env:EBITENGINE_GRAPHICS_LIBRARY
$previousDirectX = $env:EBITENGINE_DIRECTX
$env:EBITENGINE_GRAPHICS_LIBRARY = 'directx'
$env:EBITENGINE_DIRECTX = 'version=11'
$report = [ordered]@{
    started = (Get-Date).ToString('o')
    graphicsRequest = 'Direct3D 11 hardware; each initialized device and draw submissions verified from application diagnostics'
    input = 'Keyboard/button window messages to owned HWNDs; pointer position temporarily moved within owned client area'
    runs = [Collections.Generic.List[object]]::new()
    passed = $false
}

function Assert-Owned($run) {
    $run.process.Refresh()
    if ($run.process.HasExited -or -not [FluidUIDesktopProbe]::Owned($run.hwnd, $run.process.Id)) {
        throw "Owned $($run.name) window exited unexpectedly"
    }
}
function Focus-Owned($run) {
    Assert-Owned $run
    [FluidUIDesktopProbe]::ShowWindow($run.hwnd, 5) | Out-Null
    [FluidUIDesktopProbe]::SetForegroundWindow($run.hwnd) | Out-Null
    Start-Sleep -Milliseconds 200
    if ([FluidUIDesktopProbe]::GetForegroundWindow() -ne $run.hwnd) { throw "Cannot focus owned $($run.name) window on this desktop" }
}
function Save-Frame($run, [string]$label) {
    Assert-Owned $run
    $frame = [FluidUIDesktopProbe]::Capture($run.hwnd, (Join-Path $OutputDirectory ($run.name + '-' + $label + '.png')))
    $run.evidence.frames.Add($frame)
    return $frame
}
function Send-Key($run, [int]$key) {
    Assert-Owned $run
    [FluidUIDesktopProbe]::Key($run.hwnd, $key, $true)
    Start-Sleep -Milliseconds 120
    [FluidUIDesktopProbe]::Key($run.hwnd, $key, $false)
    Start-Sleep -Milliseconds 120
}
function Send-Click($run, [int]$x, [int]$y) {
    Focus-Owned $run
    $script:lastPointer = [FluidUIDesktopProbe]::PositionPointer($run.hwnd, $x, $y)
    Start-Sleep -Milliseconds 120
    [FluidUIDesktopProbe]::Button($run.hwnd, $x, $y, $true)
    Start-Sleep -Milliseconds 120
    [FluidUIDesktopProbe]::Button($run.hwnd, $x, $y, $false)
    Start-Sleep -Milliseconds 250
}
function Start-Demo([string]$name, [string[]]$arguments) {
    $exe = Join-Path $repo ('artifacts/' + $name + '.exe')
    if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) { throw "Build $exe before running the desktop check" }
    $diagnostics = Join-Path $OutputDirectory ($name + '-diagnostics.json')
    if (Test-Path -LiteralPath $diagnostics) { Remove-Item -LiteralPath $diagnostics }
    $arguments += @('--diagnostics', ('"' + $diagnostics + '"'))
    $process = Start-Process -FilePath $exe -ArgumentList $arguments -WorkingDirectory $repo -WindowStyle Hidden -PassThru `
        -RedirectStandardOutput (Join-Path $OutputDirectory ($name + '.stdout.log')) -RedirectStandardError (Join-Path $OutputDirectory ($name + '.stderr.log'))
    $evidence = [ordered]@{ name = $name; pid = $process.Id; arguments = $arguments; frames = [Collections.Generic.List[object]]::new(); checks = [Collections.Generic.List[object]]::new() }
    $report.runs.Add($evidence)
    $run = @{ name = $name; process = $process; hwnd = [IntPtr]::Zero; evidence = $evidence; diagnostics = $diagnostics; exitHandle = [FluidUIDesktopProbe]::RetainProcess($process.Id) }
    $script:owned.Add($run)
    $deadline = (Get-Date).AddSeconds(30)
    while ((Get-Date) -lt $deadline) {
        $process.Refresh()
        if ($process.HasExited) { throw "$name exited before displaying its window; inspect $name.stderr.log" }
        $run.hwnd = [FluidUIDesktopProbe]::Find($process.Id)
        if ($run.hwnd -ne [IntPtr]::Zero) { break }
        Start-Sleep -Milliseconds 100
    }
    if ($run.hwnd -eq [IntPtr]::Zero) { throw "$name has no visible application window after 30 seconds" }
    $evidence.title = [FluidUIDesktopProbe]::Title($run.hwnd)
    $run.dpi = [FluidUIDesktopProbe]::GetDpiForWindow($run.hwnd) / 96.0
    $evidence.dpiScale = $run.dpi
    Focus-Owned $run
    Start-Sleep -Milliseconds 1000
    return $run
}
function Wait-CleanExit($run) {
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while (-not $run.process.HasExited -and (Get-Date) -lt $deadline) {
        Start-Sleep -Milliseconds 250
        $run.process.Refresh()
    }
    if (-not $run.process.HasExited) { throw "$($run.name) did not exit at its frame limit" }
    $run.process.WaitForExit()
    $run.evidence.exitCode = [FluidUIDesktopProbe]::ExitCode($run.exitHandle)
    if ($run.evidence.exitCode -ne 0) { throw "$($run.name) exited with code $($run.evidence.exitCode)" }
    $gpu = Assert-GPUReport -Path $run.diagnostics
    $run.evidence.device = $gpu.device
    $run.evidence.diagnostics = $run.diagnostics
    $run.evidence.checks.Add('Actual initialized Direct3D 11 hardware device and positive backend draw submissions verified')
    $run.evidence.checks.Add('Bounded application exited cleanly at its frame limit')
}

$script:owned = [Collections.Generic.List[object]]::new()
try {
    if (-not $SkipGallery) {
        $gallery = Start-Demo 'gallery' @('-dark', '-frames', "$Frames")
        $originalRect = New-Object FluidUIDesktopProbe+Rect
        [FluidUIDesktopProbe]::GetWindowRect($gallery.hwnd, [ref]$originalRect) | Out-Null
        $dark = Save-Frame $gallery 'dark'
        # Theme is the first focusable control in the responsive gallery.
        Send-Key $gallery 9
        Send-Key $gallery 32
        Start-Sleep -Milliseconds 300
        $light = Save-Frame $gallery 'keyboard-light'
        $themeDifference = [FluidUIDesktopProbe]::Difference($dark.Path, $light.Path)
        if ($light.Mean - $dark.Mean -lt 60 -or $themeDifference -lt .5) { throw 'Gallery Tab/Space did not visibly switch dark to light theme' }
        $gallery.evidence.checks.Add(@{ action = 'Tab then Space activates theme'; changedFraction = $themeDifference; brightnessIncrease = $light.Mean - $dark.Mean })
        # Pointer click at the theme toggle, with the cursor restored on exit.
        Send-Click $gallery ([int](692 * $gallery.dpi)) ([int](42 * $gallery.dpi))
        $pointerDark = Save-Frame $gallery 'pointer-dark'
        if ($light.Mean - $pointerDark.Mean -lt 60) { throw 'Gallery pointer click did not visibly restore dark theme' }
        $gallery.evidence.checks.Add('Targeted pointer/button interaction restored dark theme')
        foreach ($width in @(420, 1024, 600)) {
            Assert-Owned $gallery
            [FluidUIDesktopProbe]::ResizeClient($gallery.hwnd, [int]($width * $gallery.dpi), [int](636 * $gallery.dpi))
            Start-Sleep -Milliseconds 700
            $frame = Save-Frame $gallery ("resized-$width")
            if ([Math]::Abs($frame.Width - $width * $gallery.dpi) -gt 2) { throw "Gallery client width did not follow resize to $width" }
            $gallery.evidence.checks.Add(@{ action = 'Native window resize and nonblank repaint'; logicalWidth = $width; actualWidth = $frame.Width; colors = $frame.Colors })
        }
        [FluidUIDesktopProbe]::SetWindowPos($gallery.hwnd, [IntPtr]::Zero, $originalRect.Left, $originalRect.Top, $originalRect.Right-$originalRect.Left, $originalRect.Bottom-$originalRect.Top, 0x14) | Out-Null
        Start-Sleep -Milliseconds 700
        $restored = Save-Frame $gallery 'restored'
        if ($restored.Width -ne $dark.Width -or $restored.Height -ne $dark.Height) { throw 'Gallery did not restore original client dimensions' }
        Wait-CleanExit $gallery
    }
    if (-not $SkipMotion) {
        $motion = Start-Demo 'motion' @('--shape', 'wails', '--width', '1100', '--height', '800', '--frames', "$Frames")
        $first = Save-Frame $motion 'playing-first'
        Start-Sleep -Milliseconds 700
        $second = Save-Frame $motion 'playing-second'
        $animationDifference = [FluidUIDesktopProbe]::Difference($first.Path, $second.Path)
        if ($animationDifference -lt .001) { throw 'Motion scene did not visibly animate' }
        $motion.evidence.checks.Add(@{ action = 'Playing animation changes rendered pixels'; changedFraction = $animationDifference })
        # Theme is first in the workspace focus order; validate native keyboard routing.
        Send-Key $motion 9
        Send-Key $motion 32
        Start-Sleep -Milliseconds 300
        $light = Save-Frame $motion 'keyboard-light'
        if ($light.Mean - $second.Mean -lt 60) { throw 'Motion Tab/Space did not visibly activate light theme' }
        $motion.evidence.checks.Add('Native keyboard activation changed motion theme')
        [FluidUIDesktopProbe]::ResizeClient($motion.hwnd, [int](420 * $motion.dpi), [int](800 * $motion.dpi))
        Start-Sleep -Milliseconds 700
        $narrow = Save-Frame $motion 'narrow'
        if ([Math]::Abs($narrow.Width - 420 * $motion.dpi) -gt 2) { throw 'Motion did not resize to narrow client width' }
        $motion.evidence.checks.Add('Motion narrow native window repainted nonblank')
        Wait-CleanExit $motion
    }
    $report.passed = $true
} catch {
    $report.error = $_.Exception.Message
    throw
} finally {
    foreach ($run in $script:owned) {
        if (-not $run.process.HasExited) {
            $run.process.CloseMainWindow() | Out-Null
            if (-not $run.process.WaitForExit(3000)) { $run.process.Kill(); $run.process.WaitForExit() }
        }
        $run.process.Dispose()
        [FluidUIDesktopProbe]::CloseHandle($run.exitHandle) | Out-Null
    }
    if ($null -ne $script:lastPointer) {
        $currentPointer = New-Object FluidUIDesktopProbe+Point
        [FluidUIDesktopProbe]::GetCursorPos([ref]$currentPointer) | Out-Null
        # Do not undo a user's own pointer movement during the check.
        if ($currentPointer.X -eq $script:lastPointer.X -and $currentPointer.Y -eq $script:lastPointer.Y) {
            [FluidUIDesktopProbe]::SetCursorPos($originalPointer.X, $originalPointer.Y) | Out-Null
        }
    }
    [FluidUIDesktopProbe]::SetForegroundWindow($originalForeground) | Out-Null
    $env:EBITENGINE_GRAPHICS_LIBRARY = $previousDriver
    $env:EBITENGINE_DIRECTX = $previousDirectX
    $report.finished = (Get-Date).ToString('o')
    $report | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath (Join-Path $OutputDirectory 'desktop-report.json') -Encoding UTF8
    Write-Output "Desktop evidence: $OutputDirectory"
}
