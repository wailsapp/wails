---
title: "Smartphones und Tablets"
description: "Eine FluidUI-Anwendung unter iOS und Android mit derselben main.go ausführen: Voraussetzungen, Ausführung und Build sowie die auf einem Smartphone unterstützten Funktionen."
slug: "experimental/fluidui/mobile"
sourcePath: "experimental/fluidui/mobile.md"
---

Dieselbe `main.go` läuft auf einem iPhone, einem iPad oder einem Android-Gerät. Unter iOS wird das Fenster mit Metal gezeichnet, unter Android mit OpenGL ES. Ihr Code enthält nichts Plattformspezifisches. Das erste Fenster, das Sie mit `app.Window.NewFluidUIWindow` öffnen, füllt den Bildschirm aus, und die Widgets lassen sich sowohl per Touch als auch mit Maus und Tastatur bedienen. Ein für ein breites Fenster erstelltes Layout muss auf einem Smartphone möglicherweise umbrechen: Das [Notes-Tutorial](/tutorials/05-notes-fluidui/) zeigt in seinen letzten Schritten, wie das geht.

@carousel{label="Die Komponentengalerie unter Android"}
@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="Die Komponentengalerie auf zwei Android-Smartphones: Eines zeigt das Dashboard mit Statistik-Kacheln und einer Profilkarte, das andere den Diagrammbereich; jeweils unter dem Wails-Logo und einer Bereichsauswahl" expand}

**Smartphone.** Auf einem schmalen Bildschirm wird die Seitenleiste der Galerie zu einer Auswahl am oberen Rand, und jeder Bereich nimmt die gesamte Breite ein.
---
@image{light="/assets/fluidui/mobile-tablet-light.webp" dark="/assets/fluidui/mobile-tablet-dark.webp" alt="Die Komponentengalerie auf einem Android-Tablet im Querformat: links die Seitenleiste mit den Bereichen und daneben das Dashboard" expand}

**Tablet.** Auf einem Tablet ist genug Platz für dasselbe Layout wie auf dem Desktop. Beide folgen der Hell- oder Dunkeleinstellung des Systems.
@end

@video{src="/assets/videos/gallery-android-av1.mp4, /assets/videos/gallery-android-h264.mp4" poster="/assets/videos/gallery-android-poster.webp" title="Die Komponentengalerie im Android-Emulator: Das Dashboard lässt sich scrollen, das dunkle Design ist aktiviert und der Auswahlbereich öffnet die Diagramme" width="540" height="1212"}

@note{type="caution" title="Neu"}
Die Unterstützung für Smartphones und Tablets ist neuer als die für Desktops. Texteingabe und Installation wurden auf einem iPhone getestet, alles Weitere im iOS Simulator und im Android Emulator; auf einem Android-Gerät wurde noch nichts ausgeführt. Unter [Bekannte Einschränkungen](/experimental/fluidui/what-to-expect/) finden Sie die Funktionen, von denen bekannt ist, dass sie nicht funktionieren.
@end

## Voraussetzungen

| Plattform | Zusätzlich erforderlich |
| --- | --- |
| iOS und iPadOS | Ein Mac mit der vollständigen Xcode-Installation, nicht nur den Befehlszeilenwerkzeugen |
| Android | Das Android SDK mit platform-tools, einer SDK-Plattform (API 36), build-tools und dem NDK (r29); ein JDK wie OpenJDK 21 für Gradle; außerdem muss `ANDROID_HOME` auf das SDK verweisen |

### Android-Werkzeuge

`wails3 doctor` führt die erkannten iOS-SDKs und Android-Werkzeuge auf. So installieren Sie die Android-Komponenten mit den Befehlszeilenwerkzeugen und erstellen einen Emulator:

```sh
sdkmanager "platform-tools" "platforms;android-36" "build-tools;36.0.0" \
           "ndk;29.0.14206865" "emulator" "system-images;android-36;google_apis;arm64-v8a"
avdmanager create avd --name wails --device pixel_7 \
           --package "system-images;android-36;google_apis;arm64-v8a"
```

Verwenden Sie auf einem Intel- oder AMD-Computer für den Emulator `x86_64` anstelle von `arm64-v8a`.

## Anwendung ausführen

Führen Sie in Ihrem Projekt Folgendes aus:

```sh
# The iOS Simulator
wails3 run --target ios/arm64
# A connected iPhone or iPad, by its identifier
wails3 run --target ios/arm64 --destination device --device <udid>
# A connected Android device, or the Android Emulator on a Mac with Apple silicon
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

Jeder Befehl erstellt die Anwendung, installiert und startet sie und zeigt unter Android ihr Protokoll an. Mit `--device` wählen Sie ein bestimmtes Gerät oder einen bestimmten Simulator aus; für ein iPhone oder iPad ist diese Angabe erforderlich. Unter Android bezeichnet `--emulator` das zu startende virtuelle Gerät. `wails3 dev` akzeptiert dieselbe Option `--target`.

Eine Anwendung, die Daten mit `data` oder dem SQLite-Dienst speichert, wird im Android Emulator auf einem PC sofort beendet, da dort x86_64-Android ausgeführt wird: Das verwendete SQLite führt Systemaufrufe aus, die x86_64-Android untersagt. Bis dies im Upstream-Projekt behoben ist, führen Sie im Projekt zuerst `go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1` und `go mod tidy` aus. Smartphones und der arm64-Emulator sind nicht betroffen.

Der Android Emulator muss die GPU Ihres Computers zum Rendern verwenden. Ein Emulator, der per Software mit SwiftShader rendert, wie es ohne verfügbare GPU der Fall ist, wird nicht unterstützt: Die Anwendung wird geöffnet und sofort wieder geschlossen, und im Protokoll steht `hardware GPU required`. Auf einem Smartphone gibt es noch keine Einstellung, die Software-Rendering erlaubt. Starten Sie den Emulator daher mit der GPU:
`emulator -avd <name> -gpu host`.

## Anwendung erstellen

```sh
# An .app for the iOS Simulator: bin/<product_name>-ios.app, beside the macOS .app
wails3 build --targets ios/arm64
# An AAB for Google Play: bin/<binary_name>.aab (wails3 run makes the APK it installs)
wails3 build --targets android/arm64
```

`product_name` und `binary_name` sind die Namen unter `project` in `wails.yaml`.

### Signierung und Stores

Ein Gerät, der App Store und Google Play erfordern eine Signierung: Tragen Sie im Block `ios` von `wails.yaml` unter `signing` eine Signierungsidentität und ein Bereitstellungsprofil und im Block `android` unter `signing` einen Keystore ein. `wails3 package --targets android/arm64 --formats aab` erstellt eine `.aab`, und `wails3 sign --targets android/arm64 --formats aab` signiert sie für Google Play. Für das Hochladen in den jeweiligen Store sind Sie selbst verantwortlich.

Ein iPhone, ein iPad oder der App Store benötigt eine `.ipa`, die für ein Gerät und nicht für den Simulator erstellt wurde. Fügen Sie dafür unter `wails.yaml` ein Profil hinzu:

```yaml
profiles:
  appstore:
    targets:
      ios/arm64:
        destination: device
        formats: [ipa]
        sign: true
```

Wenn die oben beschriebene iOS-Signierung eingerichtet ist, erstellt `wails3 package --profile appstore` eine signierte `bin/<binary_name>.ipa`. Dafür ist ein Mac erforderlich.

## Auf einem Smartphone

### Bildschirm und Touch-Bedienung

- **Bildschirm:** Das erste FluidUI-Fenster nimmt den gesamten Bildschirm ein. Sein Inhalt bleibt innerhalb des sicheren Bereichs und hält Abstand zur Aussparung, Statusleiste und Navigationsleiste. Der umgebende Bereich übernimmt die Farbe der Seite.
- **Touch-Bedienung:** Tippen, Ziehen und Scrollen funktionieren wie auf jedem Touchscreen. Ein Feld erhält den Fokus, sobald der Finger angehoben wird; durch Ziehen darüber wird gescrollt.

### Text und Tastaturen

- **Text:** Ein fokussiertes Feld wird über den vom Toolkit gezeichneten Text hinweg mit den nativen Steuerelementen der Plattform bearbeitet: Einfügemarke, Auswahl und deren Anfasser, Lupe, Bearbeitungsmenü sowie die Tastatur mit ihren Vorschlägen stammen von iOS beziehungsweise Android. Das Feld bleibt oberhalb der Tastatur. Felder für Einmalcodes, Uhrzeiten und Rich Text verwenden weiterhin die Bearbeitungsfunktionen des Toolkits.
- **Tastaturen, Mäuse und Trackpads:** Eine Hardwaretastatur kann den Inhalt vollständig bedienen, einschließlich Pfeiltasten und Tastenkürzeln. Ein Trackpad oder eine Maus bewegt einen Zeiger, sodass Elemente ihren Hover-Zustand anzeigen; das Scrollen funktioniert wie auf einem Desktop.

### Zwischenablage und Systemeinstellungen

- **Kopieren und Einfügen** verwenden die Systemzwischenablage einschließlich der vom Toolkit kopierten Rich-Text-Formate. Wie bei jeder App fragt iOS die Person um Erlaubnis, bevor eine App Inhalte einfügt, die von einer anderen App kopiert wurden.
- **Die Statusleiste** wird passend zur Seitenfarbe dunkel oder hell dargestellt, sofern die Anwendung ihren Stil nicht selbst festlegt.
- **Einstellungen:** Der Inhalt übernimmt Änderungen am hellen oder dunklen Erscheinungsbild, an Textgröße, reduzierter Bewegung, erhöhtem Kontrast, Sprache und Region sowie unter Android am 24-Stunden-Format und an der Akzentfarbe des Systems.

### Barrierefreiheit und Dateien

- **VoiceOver und TalkBack** lesen den Inhalt in Lesereihenfolge vor: Text, Felder, Schaltflächen, Umschalter, Schieberegler und Scrollbereiche einschließlich ihrer Zustände. Außerdem geben sie seine Ansagen wieder.
- **Abgelegte Dateien**, etwa aus „Dateien“ auf einem iPad oder von der anderen Seite eines geteilten Bildschirms unter Android, werden in den eigenen Ordner der App kopiert und dem Inhalt als abgelegte Dateien übergeben.

### Lebenszyklus und Einschränkungen

- **Wechsel zwischen Vorder- und Hintergrund:** Während sich die App im Hintergrund befindet, wird nichts gezeichnet. Anschließend wird sie an derselben Stelle fortgesetzt. Unter Android verschiebt „Zurück“ die App ebenso wie „Home“ in den Hintergrund. Eine iOS-App wird nicht beendet.
- **Ohne Wirkung** sind Fenstergröße und -position, Titelleisten, Cursor und Menüs; außerdem wird nur das erste Fenster angezeigt. Eine System-WebView innerhalb eines FluidUI-Fensters wird noch nicht angezeigt.
- **Kein Agent-Server unter iOS:** Eine iOS-App stellt `WAILS_FLUIDUI_MCP` nicht bereit, daher kann ein Agent sie weder untersuchen noch steuern. Verwenden Sie den Agent-Server auf dem Desktop mit derselben `main.go`.

## Eine main.go gemeinsam mit dem Desktop verwenden

Auf einem Smartphone ist `runtime.GOOS` entweder `"ios"` oder `"android"`. Eine Datei, die nur für einen Mac erstellt werden soll, benötigt `//go:build darwin && !ios`, da `ios` als `darwin` gilt. Eine Datei, die nur für einen Linux-Desktop erstellt werden soll, benötigt `//go:build linux && !android`, da `android` als `linux` gilt.

### Dialoge und Ordner

Ein Dialog zum Speichern einer Datei gibt auf beiden Plattformen einen Fehler zurück, und unter Android kann kein Ordner ausgewählt werden. Schreiben Sie stattdessen in den eigenen Speicher der App und bieten Sie an, das erstellte Ergebnis zu teilen.

Weiter: [Komponentengalerie](/experimental/fluidui/components/).
