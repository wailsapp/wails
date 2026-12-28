"""Build a public XCTest UI probe from the installed Apple toolchain."""
from pathlib import Path
import platform
import plistlib
import re
import shutil
import subprocess

ASSETS = Path(__file__).resolve().parent
CASES = {
    "light": "testLightNativeKeyboard",
    "dark": "testDarkNativeKeyboard",
    "protocol": "testEngineProtocol",
    "lifecycle-light": "testLightLifecycle",
    "lifecycle-dark": "testDarkLifecycle",
    "keyboard-light": "testLightKeyboardVisibility",
    "keyboard-dark": "testDarkKeyboardVisibility",
}


def output(command):
    return subprocess.check_output(command, text=True).strip()


def build_runner(directory, safari, case):
    developer = Path(output(["xcode-select", "-p"]))
    simulator = developer / "Platforms/iPhoneSimulator.platform/Developer"
    library = simulator / "Library"
    app = directory / "FluidUISafariCheck-Runner.app"
    shutil.copytree(library / "Xcode/Agents/XCTRunner.app", app)
    info = plistlib.loads((app / "Info.plist").read_bytes())
    info.update(CFBundleIdentifier="org.fluidui.audit.SafariCheck.xctrunner",
                CFBundleName="FluidUISafariCheck-Runner", CFBundleExecutable="XCTRunner")
    info.pop("UIRequiredDeviceCapabilities", None)
    (app / "Info.plist").write_bytes(plistlib.dumps(info))
    bundle = app / "PlugIns/SafariCheck.xctest"
    bundle.mkdir(parents=True)
    (bundle / "Info.plist").write_bytes(plistlib.dumps({
        "CFBundleIdentifier": "org.fluidui.audit.SafariCheck",
        "CFBundleExecutable": "SafariCheck", "CFBundlePackageType": "BNDL",
        "CFBundleName": "SafariCheck", "CFBundleVersion": "1",
        "CFBundleShortVersionString": "1.0", "MinimumOSVersion": "17.0",
    }))
    sdk = output(["xcrun", "--sdk", "iphonesimulator", "--show-sdk-path"])
    arch = platform.machine()
    subprocess.run([
        "xcrun", "--sdk", "iphonesimulator", "clang", "-arch", arch,
        "-target", f"{arch}-apple-ios17.0-simulator", "-isysroot", sdk,
        "-fobjc-arc", "-bundle", "-F" + str(library / "Frameworks"),
        "-F" + str(library / "PrivateFrameworks"), "-framework", "XCTest",
        "-framework", "XCUIAutomation", "-framework", "Foundation", "-framework", "UIKit",
        "-Wl,-rpath,@loader_path/../../Frameworks", str(ASSETS / "MobileSafariCheck.m"),
        "-o", str(bundle / "SafariCheck"),
    ], check=True)
    copy_dependencies(library, simulator, app)
    subprocess.run(["codesign", "--force", "--deep", "--sign", "-", str(app)], check=True)
    target = {
        "BlueprintName": "SafariCheck", "ProductModuleName": "SafariCheck",
        "IsUITestBundle": True, "TestHostPath": str(app), "TestBundlePath": str(bundle),
        "UITargetAppPath": str(safari), "ParallelizationEnabled": False,
        "TestingEnvironmentVariables": {"DYLD_FRAMEWORK_PATH": "__TESTHOST__/Frameworks",
                                        "DYLD_LIBRARY_PATH": "__TESTHOST__/Frameworks"},
        "OnlyTestIdentifiers": ["MobileSafariInput/" + CASES[case]],
        "SystemAttachmentLifetime": "keepAlways", "UserAttachmentLifetime": "keepAlways",
    }
    config = {"__xctestrun_metadata__": {"FormatVersion": 2}, "TestConfigurations": [
        {"Name": "OwnedMobileSafari", "IsEnabled": True, "TestTargets": [target]}]}
    path = directory / "SafariCheck.xctestrun"
    path.write_bytes(plistlib.dumps(config))
    return app, path


def copy_dependencies(library, simulator, app):
    frameworks = app / "Frameworks"
    frameworks.mkdir(exist_ok=True)
    pending, copied = ["XCTest.framework", "XCUIAutomation.framework"], set()
    while pending:
        name = pending.pop()
        if name in copied:
            continue
        if name.endswith(".framework"):
            source = next((library / folder / name for folder in ("Frameworks", "PrivateFrameworks")
                           if (library / folder / name).is_dir()), None)
            if source is None:
                raise RuntimeError("Missing installed framework " + name)
            shutil.copytree(source, frameworks / name, symlinks=True)
            binary = source / source.stem
        else:
            source = simulator / "usr/lib" / name
            shutil.copy2(source, frameworks / name)
            binary = source
        copied.add(name)
        dependencies = output(["otool", "-L", str(binary)])
        pending.extend(re.findall(r"@rpath/([^/\s]+\.framework)/", dependencies))
        pending.extend(re.findall(r"@rpath/([^/\s]+\.dylib)", dependencies))
