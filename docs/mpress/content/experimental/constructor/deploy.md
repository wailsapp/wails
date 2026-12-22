---
title: "Build, package and sign"
description: "Name your application, choose what Package makes for each system, sign it, and follow the build in the Pipeline, from Constructor's Deploy stage."
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

The **Deploy** stage turns your project into something to hand to someone. Its panel on the
left says what the application is called and what to make. **Build** and **Package** are at
its foot, and the **Pipeline** on the right follows each step as it runs.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy: the application's identity and what Package makes on the left, with Build and Package at its foot, and on the right the Pipeline, from the views through the compile to each Linux package" expand}

## Name it

The top of the Deploy panel is the application's identity: **Product name**, **Company**,
**Application ID**, **Version** and, under **Details**, a **Description**. Each is saved to
`wails.yaml` as you leave the field, under `project:`. Renaming the product also renames a
window whose title was the old name.

The icon is one picture for every system: a square PNG or JPEG, 1024 × 1024 at best, kept
as `build/appicon.png`. Press **Change…** to choose another. A picture that is not square
is refused, and a small one is accepted with a warning that it will look soft.

## Build and Package

- **Build** is `wails3 build`: the application for this computer, without packaging it.
- **Package** is `wails3 package`: the application and the packages chosen under
  **Package makes**.

The Console shows their output, and its headline says "Built" or "Packaged" when they
finish, with **Reveal** to show the result in your file manager and **Open built app** to
start it. If something fails, the headline says why, the step that failed turns red in the
Pipeline, and the steps after it say "Blocked".

## Choose what Package makes

**Package makes** lists what this computer can make. The application itself is always
made. Each package has a switch, and **>** beside it opens its settings.

@tabs{sync-key="platform"}
[macOS]
- **Disk image** (`.dmg`), the window someone drags your application from into
  Applications. On by default.

[Windows]
- **Installer** (`.exe`), an NSIS installer. On by default. The stock one is built in Go,
  so NSIS itself is needed only for a script of your own, defines, or a language other than
  English.
- **MSIX**.

[Linux]
- **Debian and Ubuntu** (`.deb`), **Fedora** (`.rpm`), **Arch** (`.pkg.tar.zst`) and
  **Void** (`.xbps`), which ask the system for GTK and WebKitGTK.
- **AppImage**, which brings them with it. On by default.

@end

Your choices are saved in `wails.yaml`, as `formats:` under each system. A package whose
tool is missing shows a warning button, such as **Needs NSIS**, beside its switch.

**Other targets**, below, lists the other systems, each with how many packages it makes.
Choose one to set what it makes and to package for it from here, when this computer can.
**Tools** says what building for another system needs, such as Docker or Podman.

## Sign it

Turn on **Sign** to sign what Package makes, so that it opens on someone else's computer
without a warning. Beside it, a note says how far that goes, such as "Signed and notarised"
or "Not signed". Sign needs something set first:

@tabs{sync-key="platform"}
[macOS]
A **Signing identity** or a **Certificate file** (`.p12`), under **Signing** in the macOS
settings. Without either, an application is signed ad hoc, for this Mac only. With a
**Keychain profile** from
`xcrun notarytool store-credentials`, or an App Store Connect API key, its ID and issuer
ID, Package notarises it too.

[Windows]
A **Certificate file** (`.pfx`) or a **Certificate thumbprint**, under **Signing** in the
Windows settings. A thumbprint needs SignTool. The **Timestamp server** is
`http://timestamp.digicert.com` unless you set another.

[Linux]
A **PGP key file**, under **Signing** in the Linux settings. Nothing signs an AppImage or a
Void package, so turn those off to sign the others.

@end

Sign writes a profile called `signed` to `wails.yaml`, and with it on, Package is
`wails3 build signed`. If `wails.yaml` already has a profile of that name that Sign did not
write, rename it first.

## Settings for each system

The **>** beside a package, or a system under **Other targets**, opens its settings in
the **Targets** panel, which takes the place of the Pipeline and the Console until you close it. Its tabs are
**macOS**, **Windows**, **Linux**, **Defaults** and **Tools**.

@tabs{sync-key="platform"}
[macOS]
- **App**: the **Minimum macOS**.
- **Disk image**: **Design disk image…** opens a designer for its window. Drag the icons to
  place them, and choose a size, a background colour, gradient or picture. It is saved to
  `build/darwin/dmg.json` as you change it.
- **Signing** and **Notarising**, above.

[Windows]
- **Installer**: **Install for** everyone or just the person installing, the
  **Language**, the **Shortcuts**, the **Compression**, the **Install folder**, a
  **License file**, and for an application with a web view, whether to install
  **WebView2** if it is missing. An **Installer script** of your own replaces the stock one.
- **MSIX**: the **Publisher**, which has to match the certificate's subject, and the
  **Manifest**.
- **Signing**, above.

[Linux]
- **All packages**: the **Maintainer**, as `Name <email>`.
- Each package's **Dependencies**, and a `.deb`'s **Section**.
- **AppImage**: its **Categories**, **GTK** 3 or 4, **Update information** and a
  **Checksum file**.
- **Signing**, above.

@end

A setting comes from the project's `wails.yaml`, or else from your own defaults, or else
what is built in, and its label says which. Rest the pointer on one to set it in this
project, go back to the default, or **Save as your default for all projects**. The
**Defaults** tab lists yours, which are kept in `~/.config/wails/defaults.yaml` on every
system, or under `$XDG_CONFIG_HOME` when that is set.

## Phones and tablets

**Other targets** lists iOS and Android too. Choose one, and if the project does not build
for it yet, **Add iOS** or **Add Android** adds it. That writes only the target to
`wails.yaml`: your views and Go code stay as they are, and Wake makes the phone project
under `.wails` each time it builds. A project that builds with a Taskfile has to move to
Wake first.

- **iOS** is built on a Mac with Xcode. On Windows or Linux you can still add it and set it
  up, then build it on a Mac. **Build for Simulator** makes an app for the iOS Simulator and
  needs no Apple account. **Package for iOS** makes an `.ipa` for a device or the App Store,
  and needs a **Signing identity** and a **Provisioning profile**.
- **Android** needs Java, the Android SDK and the Android NDK, and the **Tools** tab shows how to install each. **Package for Android** makes a package
  that is not signed, so Play Console refuses it. **Package and sign** makes a signed one,
  and needs a **Keystore**, a **Key alias** and a **Password variable**: the name of an
  environment variable that holds the password, set before you start Constructor.

A phone's page names any tool it lacks, and what each build makes appears in the Pipeline.
[Phones and tablets](/experimental/fluidui/mobile/) covers the tools and running on a
simulator, an emulator or a device.

## Tools

The **Tools** tab says what is installed on this computer. Go is the only one you must have:
the rest are needed only for the packages and targets that name them, such as NSIS, Docker
or Podman, Xcode or SignTool. A missing one has **How to install**, with the command for
your system, and **Check again** looks again once you have.

## The Pipeline

The **Pipeline** draws the steps of Build and Package before they run, from the plan
of [Wake](/experimental/wake/), the build system: the views, the icons, the compile,
signing, and each package. As they run, each step lights up, then shows how long it took,
or "Up to date" when nothing changed. Click a finished step to reveal what it made, or a
failed one to see why in the Console. Drag to move around it. A mouse wheel, a pinch or
Ctrl-scroll zooms it.

A project made before Wake builds with a Taskfile. Its Deploy stage works, but some
settings are dimmed, and Sign says "Wake only". `wails3 migrate` does not yet carry such a
project across, so to move one to Wake, make a new project with `wails3 init` and copy in
your `main.go`, `views/` and pictures, as [Known limits](/experimental/fluidui/what-to-expect/)
describes.

Next: [Settings and tutorials](/experimental/constructor/settings/).
