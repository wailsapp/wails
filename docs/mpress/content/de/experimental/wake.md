---
title: "Erste Schritte mit Wake"
description: "Erstellen Sie Ihr erstes Wake-Projekt, durchlaufen Sie den Assistenten zur Projekterstellung, bauen Sie das Projekt, führen Sie es aus und migrieren Sie ein vorhandenes Taskfile-Projekt."
slug: "experimental/wake"
sourcePath: "experimental/wake.md"
---

Wake ist das experimentelle Build-System von Wails. Eine `wails.yaml` beschreibt Ihre Anwendung, das Frontend, die Zielplattformen, Pakete und Signierungseinstellungen. Anhand dieser Konfiguration plant Wake Builds und führt sie aus, verwendet unveränderte Arbeit aus dem Cache und meldet die erzeugten Dateien.

In diesem Tutorial erstellen Sie eine kleine Desktop-Anwendung, konfigurieren sie im Browser, bauen sie für Ihren eigenen Computer und führen sie im Entwicklungsmodus aus. Beginnen Sie mit einem lokalen Ziel und einem unsignierten Build. Fügen Sie Cross-Kompilierung und Distributionspakete hinzu, nachdem dieser erste Build funktioniert.

Sie haben bereits eine Anwendung? Fahren Sie mit [Vorhandenes Projekt migrieren](#ein-vorhandenes-projekt-migrieren) fort. Informationen zu einzelnen Feldern und fortgeschrittenen Workflows finden Sie im [Leitfaden für YAML-Builds](/experimental/yaml-builds/) und in der [Manifestreferenz](/reference/wails-yaml-fields/).

## Was Sie vom Experiment erwarten können

@note{type="caution" title="Verwenden Sie ein Testprojekt oder einen separaten Branch"}
Wake muss ausdrücklich aktiviert werden. Seine Konfiguration, Befehle und sein Verhalten können sich zwischen Vorschau-Builds ändern. Es bietet noch nicht die Kompatibilitätsgarantien eines stabilen Build-Systems. Bewahren Sie eine nachweislich funktionierende Revision Ihres Projekts auf und dokumentieren Sie die getesteten CLI- und Framework-Versionen. Testen Sie Pakete vor der Verteilung auf den jeweiligen Zielsystemen.
@end

Wake und das **Pure-Go**-Backend sind voneinander unabhängige Optionen. Das Aktivieren von Wake aktiviert Pure Go nicht automatisch. In dieser Anleitung wird das Standard-Backend verwendet; GUI-Builds für macOS und Linux benötigen daher weiterhin die üblichen nativen Entwicklungswerkzeuge.

Der Assistent prüft die Voraussetzungen und speichert die Konfiguration. Das Speichern ist kein Build und kein Nachweis dafür, dass jedes ausgewählte Ziel bereit ist. Fehlende Werkzeuge oder Anmeldedaten können später ergänzt werden, beispielsweise auf einem CI-Host. Ungültige Kombinationen aus Ziel und Paket müssen vor dem Speichern korrigiert werden.

Die Migration ist eine **Einbahnstraße**. Wake führt keine Taskfiles aus, erweitert keine Task-Vorlagen und wandelt YAML nicht zurück in Taskfiles um. Nicht migrierte Projekte verwenden weiterhin die separate Legacy-Task-Laufzeit. Eine aktive `wails.yaml` greift nie stillschweigend darauf zurück.

## Bevor Sie beginnen

Sie benötigen Go, Node.js mit npm für das Starter-Frontend und die [Plattformabhängigkeiten](/getting-started/installation/#platform-specific-dependencies) für Ihren Computer. Beginnen Sie in einem Verzeichnis, in dem der neue Projektordner erstellt werden soll. Für den Assistenten benötigen Sie außerdem einen Browser.

Die hier beschriebenen Bildschirme zur Erstellung eines Wake-Projekts sind in der neuesten Version der CLI enthalten. Installieren Sie sie:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

Stellen Sie sicher, dass sich das Verzeichnis mit der ausführbaren Go-Datei in `PATH` befindet; die [Installationsanleitung](/getting-started/installation/) erläutert dies. Später im Tutorial verweisen Sie die Go-Abhängigkeit der Anwendung auf dieselbe Version. Verwenden Sie für reproduzierbare Builds dieselbe Version für CLI und Framework.

### Wake im Terminal aktivieren

In Bash oder Zsh:

```bash
export WAILS_EXP_USE_WAKE=1
```

In PowerShell:

```powershell
$env:WAILS_EXP_USE_WAKE = '1'
```

Lassen Sie dieses Terminal für den Rest des Tutorials geöffnet. Setzen Sie die Variable erneut in jedem neuen Terminal oder CI-Job, in dem Wake-Befehle ausgeführt werden. Ihre **Anwesenheit** aktiviert Wake: Der Wert `false` oder eine leere Zeichenfolge deaktiviert Wake nicht. Der alte Name `WAILS_USE_WAKE` wird ignoriert.

## Anwendung erstellen

Starten Sie den Assistenten zur Projekterstellung:

```sh
wails3 init -ui
```

Im Browser wird ein Projektassistent geöffnet. Wenn Wake aktiviert ist, erfasst er die Quell- und Build-Optionen in einem einzigen Ablauf. Bis zur abschließenden Schaltfläche **Projekt erstellen** wird nichts erstellt. `wails3 setup` ist ein separater Assistent für globale Einstellungen, Werkzeuge und Signierungsanmeldedaten; er konfiguriert nicht das Wake-Profil dieses Projekts.

| Bildschirm | Auswahl für dieses Tutorial | Was als Nächstes geschieht |
| --- | --- | --- |
| **Projekt – Wails-Projekt erstellen** | Geben Sie `wake-demo` ein und klicken Sie dann auf **Weiter**. | Das Projekt wird in einem neuen Ordner namens `wake-demo` unter dem angezeigten Verzeichnis erstellt. |
| **Framework – Framework auswählen** | Wählen Sie **Vanilla** und klicken Sie dann auf **Weiter**. | Sie erhalten ein kleines Frontend, ohne sich zuerst in ein bestimmtes Framework einarbeiten zu müssen. |
| **Sprache – Spracheinstellung** | Wählen Sie **JavaScript** und klicken Sie dann auf **Weiter**. | Der ausschließlich für TypeScript vorgesehene Bildschirm **Bindungen** wird übersprungen. |
| **Details – Projektdetails** | Verwenden Sie den Produktnamen `Wake Demo`, die Bundle-Kennung `com.example.wakedemo` und die Version `0.1.0`. Klicken Sie auf **Weiter**. | Ihre Metadaten bleiben im Assistenten erhalten, während Sie die Build-Einstellungen auswählen. |

Verwenden Sie für diese Anleitung nicht **Globale Standardwerte verwenden**: Dadurch werden die Auswahl von Framework und Sprache übersprungen. Wenn Sie in einem anderen Projekt TypeScript auswählen, können Sie auf dem Bildschirm **Bindungen** zwischen Schnittstellen und Klassen für die generierten Go-Datenbindungen wählen.

## Build-Einstellungen vor der Erstellung auswählen

Fahren Sie im selben Browserfenster fort. Die folgenden Screenshots zeigen diesen Ablauf unter Linux. Unter Windows oder macOS unterscheiden sich Ihr Host-Ziel und die erforderlichen Werkzeuge.

### Anwendung – Was erstellen Sie?

Behalten Sie **Desktop-Anwendung** bei und wählen Sie **Standard-Backend**. Klicken Sie auf **Weiter**.

![Anwendungsbildschirm im Assistenten zur Projekterstellung mit ausgewählter Desktop-Anwendung und ausgewähltem Standard-Backend.](/assets/screenshots/wake/application.png)

In dieser Anleitung erstellen Sie eine GUI mit einem Web-Frontend. **Pure Go (experimentell)** muss separat aktiviert werden. Für unterstützte Desktop-Kompilierungen entfällt damit die Anforderung eines C-Compilers, sofern auch Ihre Abhängigkeiten ohne CGo gebaut werden können. Ziellaufzeitbibliotheken sowie sämtliche Paketierungs- und Signierungswerkzeuge werden dadurch nicht überflüssig.

Das Backend ist eine **projektweite Einstellung**. Andere Profile, die diese Einstellungen übernehmen, verwenden ebenfalls das ausgewählte Backend.

### Ziele – Wo soll die Anwendung ausgeführt werden?

Behalten Sie nur das Ziel für den aktuell verwendeten Computer bei und klicken Sie dann auf **Weiter**. Der Assistent wählt zunächst das Betriebssystem und die Architektur des Hosts aus.

![Zielbildschirm, auf dem für den Tutorial-Host nur linux/amd64 ausgewählt ist.](/assets/screenshots/wake/targets.png)

Zielnamen kombinieren ein Betriebssystem und eine CPU-Architektur: beispielsweise `windows/amd64`, `darwin/arm64` für einen Apple-Silicon-Mac oder `linux/amd64`. `darwin` steht für macOS. Wenn Sie ein anderes Ziel auswählen, fordern Sie eine ausführbare Datei für diesen Computer an; dadurch lässt sich diese Datei nicht auf Ihrem aktuellen Computer ausführen.

Fügen Sie zusätzliche Architekturen, universelle macOS-Builds und mobile Ziele erst später hinzu. Nach dem ersten lokalen Build können Sie sie zu `wails.yaml` hinzufügen.

### Pakete – Release-Ausgaben auswählen

Lassen Sie die Kontrollkästchen für Paketformate deaktiviert und schalten Sie **Release-Ausgaben signieren** aus. Klicken Sie auf **Weiter**.

![Paketbildschirm ohne ausgewählte zusätzliche Linux-Paketformate und mit deaktivierter Signierung.](/assets/screenshots/wake/packages.png)

Wenn keine zusätzlichen Formate ausgewählt sind, erzeugt Wake die Standardausgabe des Ziels: eine Desktop-Programmdatei oder für eine macOS-GUI ein macOS-App-Bundle. Das genügt, um die Anwendung lokal zu testen. Durch die Auswahl von Formaten werden, sofern unterstützt, Distributionsausgaben wie DMG, MSIX, NSIS, DEB oder AppImage hinzugefügt.

Für diesen ersten lokalen Build ist die Signierung optional. Ein erfolgreicher unsignierter Build bedeutet nicht, dass die Anwendung zur öffentlichen Verteilung bereit ist. Konfigurieren Sie für ein signiertes Projekt vor der Erstellung wiederverwendbare Anmeldedaten mit `wails3 setup` oder richten Sie die Signierung anschließend in `wails.yaml` ein. Der Erstellungsassistent verwendet Ihre konfigurierten Anmeldedaten; Ihre globalen Signierungseinstellungen ändert er nicht.

Wake kann konfigurierte Zertifikatdateien außerhalb des Projekts verwenden, ohne private Schlüssel oder Passwörter nach `wails.yaml` zu kopieren. Explizite Signierungseinstellungen des Projekts haben Vorrang. Befolgen Sie vor der Vorbereitung einer öffentlichen Veröffentlichung die [Anleitung zum Einrichten der Signierung](/getting-started/setup/) und den [Leitfaden zur Paketierung und Signierung](/experimental/yaml-builds/#package-and-sign-for-distribution). Die Signierung für Mobilplattformen wird in YAML konfiguriert.

### Tools — Werkzeuge für Ihren Build

Lesen Sie die Anforderungen für Ihre Auswahl. Die Liste stammt aus dem Build-Plan von Wake; sie fordert nicht dazu auf, jedes Werkzeug auf jeder Plattform zu installieren.

![Tools-Ansicht mit den ermittelten Anforderungen für den lokalen Linux-Build aus dem Quellcode.](/assets/screenshots/wake/tools.png)

Für diese Lektion benötigen Sie voraussichtlich Go und die Frontend-Werkzeuge sowie die nativen Entwicklungswerkzeuge, die das standardmäßige GUI-Backend Ihres Hostsystems erfordert. Docker ist keine allgemeine Voraussetzung. Ein Cross-Build mit CGo kann einen Compiler und Zielbibliotheken oder eine unterstützte Container-Toolchain erfordern.

Beheben Sie Einträge mit dem Status **Nicht bereit**, **Konfiguration erforderlich** oder **Aktualisierung erforderlich**, bevor Sie den lokalen Build versuchen. Verwenden Sie, sofern vorhanden, die angezeigten Anweisungen oder die [Installationsanleitung für die Plattform](/getting-started/installation/) und klicken Sie dann auf **Anforderungen erneut prüfen**. Falls eine Installation die `PATH` des Terminals geändert hat, starten Sie `wails3 init -ui` aus einem aktualisierten Terminal neu und wiederholen Sie Ihre Auswahl.

Der Assistent kann auch dann ein gültiges Projekt erstellen, wenn auf diesem Computer Werkzeuge oder Signierungsanmeldedaten fehlen. Das ist für die CI-Konfiguration nützlich, für dieses Tutorial benötigen Sie jedoch einen Build, der hier ausgeführt werden kann. Eine ungültige Konfiguration muss vor der Erstellung korrigiert werden.

### Projekt erstellen

Prüfen Sie Ihre Auswahl: Desktop-Anwendung, Standard-Backend, Ihr Hostziel und deaktivierte Signierung. Klicken Sie unter **Tools** auf **Projekt erstellen** und warten Sie auf **Projektauswahl übernommen**. Kehren Sie zum Terminal zurück und warten Sie, bis die CLI das Projekt vollständig erstellt hat; die Bestätigung im Browser übernimmt lediglich Ihre Auswahl.

![Bestätigungsansicht „Projektauswahl übernommen“ mit dem geplanten Anwendungspfad und den Befehlen für die Zeit nach erfolgreicher Erstellung.](/assets/screenshots/wake/save.png)

Der Assistent erstellt den Quellcode und speichert die Auswahl für Ziel, Paket und Signierung unter `profiles.setup` in `wails.yaml`. Außerdem legt er den Anwendungstyp, die Aktivierung des Frontends und das projektweite Backend fest. Sie können den Browser schließen und zum Terminal zurückkehren. Warten Sie, bis die Projekterstellung abgeschlossen ist, und führen Sie dann Folgendes aus:

```sh
cd wake-demo
go get github.com/wailsapp/wails/v3@latest
```

Sie sollten nun über `main.go`, ein Go-Modul, ein Verzeichnis `frontend` und eine native `wails.yaml` verfügen. Die integrierte Vorlage verwendet Wake direkt; dieses neue Projekt müssen Sie nicht migrieren. Eine Community-Vorlage kann benutzerdefinierte Legacy-Tasks enthalten und stattdessen die unten beschriebene Migrationsprüfung erfordern.

Die Abschlussansicht zeigt `wails3 build setup` und `wails3 dev`. Der Profilname ist wichtig: `wails3 build setup` verwendet die soeben gespeicherte Auswahl. Ein einfaches `wails3 build` wählt das Profil `setup` nicht automatisch aus. Der Profilname bedeutet nicht, dass Sie `wails3 setup` ausführen müssen.

## Ihre erste Anwendung bauen und ausführen

Führen Sie den vom Assistenten angezeigten Befehl aus:

```sh
wails3 build setup
```

Der erste Build installiert die Frontend-Abhängigkeiten, generiert Bindings und kompiliert die Anwendung. Spätere Builds können unveränderte Arbeit wiederverwenden. Warten Sie auf **Build erfolgreich** und lesen Sie die von der CLI ausgegebenen Ausgabepfade. Das Standardausgabeverzeichnis ist `bin`; eine macOS-GUI wird als `.app`-Bundle zusammengestellt.

Starten Sie den Entwicklungsmodus auf Ihrem eigenen Computer:

```sh
wails3 dev
```

Nun sollte das Fenster der Starteranwendung angezeigt werden. Geben Sie Ihren Namen ein und probieren Sie die Begrüßung aus. Ändern Sie den Platzhalter des Namensfelds in `frontend/index.html` und speichern Sie die Datei; das Frontend sollte aktualisiert werden. Bearbeiten Sie die Begrüßung in `greetservice.go`, um einen erneuten Go-Build auszulösen. Drücken Sie abschließend im Terminal **Ctrl+C**.

Die Entwicklung ist ein lokaler Host-Workflow. Ein Release-Profil kann mehrere Cross-Build-Ziele enthalten, ohne zu ändern, auf welchem Computer das Entwicklungsfenster ausgeführt werden kann. Verwenden Sie `wails3 run`, um eine Produktionsanwendung lokal zu bauen und zu starten; siehe die [Referenz zum Ausführen](/reference/wails-yaml-run/).

Sie verfügen nun über ein Quellprojekt, ein geprüftes Build-Profil und einen funktionierenden lokalen Entwicklungszyklus. Übernehmen Sie den Quellcode und `wails.yaml` in die Versionsverwaltung. Generierte `.wails/`-Arbeitsdateien sind nicht die Quelle Ihrer Konfiguration.

## Nächste Schritte

| Ziel | Wake-Unterstützung | Zuerst zu prüfen |
| --- | --- | --- |
| Für ein anderes Desktop-System bauen | Ziele für Windows, macOS und Linux, einschließlich beider macOS-Architekturen und universeller Ausgabe. | Pure Go und CGo stellen unterschiedliche Compileranforderungen. Testen Sie auf dem Zielbetriebssystem und der Zielarchitektur. |
| Installationsprogramme oder Pakete erstellen | MSIX, NSIS, macOS-App/DMG, DEB, RPM, Arch, Void und AppImage. | NSIS benötigt `makensis`. AppImage benötigt eine Ziellaufzeit; die plattformübergreifende GUI-Paketierung erfordert außerdem einen bereitgestellten Linux-Laufzeitbaum. |
| Eine Veröffentlichung signieren | Portable Signierung mit exportierten Schlüsseln für Windows, macOS und DEB/RPM/Arch; native Identitätsspeicher bleiben verfügbar. | Für jede Identität, jedes Format und jeden Host gelten Einschränkungen. AppImage und Void verfügen über keinen integrierten Signierungsablauf. |
| Eine macOS-App notarisieren | Übermittlung mit einem Team-API-Schlüssel und Anheften des Tickets oder ein macOS-Schlüsselbundprofil. | Eine geeignete Developer-ID-Signatur und ein Zeitstempel sind weiterhin erforderlich. Dass mit Go erzeugte Testsignaturen native Prüfungen bestehen, beweist nicht, dass Apple Ihre Veröffentlichung akzeptiert. |
| Mehrere Programme bauen | Ein primäres GUI-, CLI- oder Serverprogramm sowie benannte Begleitprogramme. | Deklarieren Sie Pakete und Typen der Begleitprogramme in YAML. Der Assistent generiert deren Quellcode nicht. |
| Andernorts erstellte Dateien paketieren | `wails3 build setup --skip-build`. | Geben Sie in `build.output` übereinstimmende Namen und Architekturen der Programmdateien an. Dieses Flag ist eine einmalige Befehlsoption und keine dauerhafte Profileinstellung. |
| Release-Automatisierung hinzufügen | Benannte Profile, begrenzte Lifecycle-Hooks, Caching und parallele Paketverarbeitung. | Verwenden Sie literales YAML und deklarierte, zum Projekt gehörende Skripte. Beliebiges Taskfile-Verhalten ist kein Erweiterungsmechanismus für Wake. |

Bearbeiten Sie `profiles.setup`, weitere benannte Profile und erweiterte Einstellungen in `wails.yaml`. Verwenden Sie `wails3 setup`, um gemeinsame Einstellungen und Anmeldedaten zu ändern. Vollständige Beispiele und Paketanforderungen finden Sie im [YAML-Build-Leitfaden](/experimental/yaml-builds/). GUI-Anwendungen benötigen weiterhin die Systembibliotheken des Zielsystems; Pure Go macht daraus keine vollständig statischen Anwendungen.

iOS und Android benötigen ihre jeweiligen Plattform-SDKs und CGo und sind nicht Bestandteil dieser ersten Desktop-Lektion. Der Assistent macht mobile Builds nicht zwischen beliebigen Hosts portierbar.

## Ein vorhandenes Projekt migrieren

Arbeiten Sie in einem separaten Branch oder mit einer Kopie eines funktionsfähigen **Wails-v3**-Projekts. Dies ist eine Migration der Build-Konfiguration, kein Upgrade von Wails v2. Bewahren Sie Ihr vorhandenes Build-Ergebnis und Ihre Tests auf, damit Sie das Verhalten nach der Aktivierung vergleichen können.

@note{type="note" title="Mit einer geprüften Migration beginnen"}
Neue Projekte, die aus den aktuellen integrierten Legacy-Vorlagen erzeugt wurden, können migriert werden, bevor ihr Frontend gebaut wurde. Wake erkennt deren unveränderte Task-Selektoren und Entwicklungslebenszyklus, ohne Taskfiles auszuführen oder benutzerdefinierte Ausdrücke auszuwerten.

Benutzerdefinierte Tasks, Variablenüberschreibungen und Entwicklungsrichtlinien müssen weiterhin geprüft werden. Wenn die Analyse Ihr Projekt nicht abbilden kann, behalten Sie das Legacy-Buildsystem bei und melden Sie die Diagnoseinformationen. Entfernen Sie kein benötigtes Verhalten, nur damit die Aktivierung erfolgreich ist. Für das obige Tutorial zu neuen Projekten ist keine Migration erforderlich.
@end

### 1. Analysieren, ohne das aktive Buildsystem zu ändern

Aktivieren Sie Wake und verwenden Sie die Vorschau-CLI wie am Anfang dieser Seite beschrieben. Führen Sie im Stammverzeichnis des vorhandenen Projekts Folgendes aus:

```sh
wails3 migrate --dry-run
```

Prüfen Sie die gemeldeten unterstützten Einstellungen und Blocker. Der Analysator liest Legacy-Deklarationen, führt deren Befehle jedoch nicht aus. Ein Testlauf erstellt kein aktives Manifest. Verwenden Sie für maschinenlesbare Diagnoseinformationen `wails3 migrate --json`. Wenn außerdem kein Entwurf geschrieben werden soll, verwenden Sie `--dry-run --json`.

### 2. Inaktiven Vorschlag erstellen und prüfen

```sh
wails3 migrate
```

Dadurch wird **`wails.migrated.yaml`** erstellt, nicht `wails.yaml`. Prüfen Sie die Datei zusammen mit Ihren vorhandenen Taskfiles und `build/config.yml`. Kontrollieren Sie Projektmetadaten, Frontend-Befehle, Zielarchitekturen, Paketinhalte, Assets und Signierungseinstellungen. Bewahren Sie Geheimnisse in Umgebungsvariablen oder Ihrem Anmeldedatenspeicher auf.

Bekannte integrierte Tasks können nativen Einstellungen zugeordnet werden. Konservative Lebenszyklus-Tasks ohne Argumente, die ein projekteigenes Skript aufrufen, können zu Hooks werden. Anderes erreichbares Verhalten benutzerdefinierter Tasks ist ein Blocker; Wake verwirft es weder stillschweigend noch führt es ersatzweise über Task aus.

Wenn bereits ein Entwurf vorhanden ist, überschreibt die Migration Ihre geprüften Änderungen nicht. Bewahren Sie eine Kopie auf, bevor Sie ihn absichtlich ersetzen oder neu erzeugen. Benennen Sie einen blockierten Entwurf nicht in `wails.yaml` um, um die Aktivierungsprüfungen zu umgehen. Reduzieren oder ersetzen Sie nicht unterstütztes Legacy-Verhalten und führen Sie die Analyse vor der Aktivierung erneut aus. Wenn das Projekt noch nicht abgebildet werden kann, behalten Sie sein Legacy-Buildsystem bei und melden Sie die Lücke.

### 3. Explizit aktivieren

Führen Sie nach der Prüfung des Entwurfs und der Behebung der Blocker Folgendes aus:

```sh
wails3 migrate --activate --dry-run
wails3 migrate --activate
```

Der erste Befehl prüft die Aktivierung, ohne sie zu veröffentlichen. Der zweite prüft die Legacy-Deklarationen erneut und validiert den Entwurf, bevor `wails.yaml` atomar erstellt wird. Nach erfolgreicher Aktivierung wird das inaktive `wails.migrated.yaml` entfernt. Taskfiles, `build/config.yml`, Skripte und Assets bleiben unverändert. Ab diesem Zeitpunkt steuert das aktive Manifest die Wake-Builds. Die alten Dateien sind keine zweite Konfigurationsquelle.

Einige ältere Projekte besitzen bereits ein reines Metadaten-`wails.yaml` mit einem Abschnitt `info:` auf oberster Ebene. Obwohl es kein natives Wake-Manifest ist, belegt es dennoch das Aktivierungsziel. Bewahren Sie diese Legacy-Datei auf und verschieben Sie sie vor der Aktivierung bewusst. Das Migrationswerkzeug überschreibt oder benennt sie nicht für Sie um.

### 4. Migrierte Anwendung überprüfen

```sh
wails3 config check
wails3 build
wails3 dev
```

Vergleichen Sie die Anwendung und die Paketinhalte einschließlich Ihres benutzerdefinierten Release-Verhaltens mit dem vorherigen Build. Führen Sie Ihre Projekttests aus. Prüfen Sie jedes migrierte Profil explizit, beispielsweise `wails3 config check release` und `wails3 build release`, wenn der Entwurf ein Profil `release` enthält.

Bearbeiten Sie die migrierten Profile direkt in `wails.yaml`. `wails3 init -ui` erstellt neue Projekte; `wails3 setup` verwaltet globale Einstellungen. Keiner der beiden Befehle dient zum Bearbeiten des Release-Profils eines vorhandenen Projekts.

### Wenn Sie das Experiment beenden müssen

Das Aufheben von `WAILS_EXP_USE_WAKE` deaktiviert die explizite Aktivierung, ein aktives `wails.yaml` blockiert jedoch weiterhin die automatische Weiterleitung an Taskfiles. Ungültiges YAML führt ebenfalls zu einem Abbruch mit einer Fehlermeldung. Es gibt keinen Befehl für eine Rückmigration.

Um zum alten Workflow zurückzukehren, stellen Sie in der Versionsverwaltung die vollständige Projektversion vor der Migration wieder her, einschließlich des nicht vorhandenen aktiven Manifests, und verwenden Sie deren kompatible CLI und Abhängigkeiten. Sichern Sie zuvor alle neuen Quellcodeänderungen, die Sie benötigen. Ein separater Test-Branch erleichtert diese bewusste Wiederherstellung erheblich.

## Problem diagnostizieren und Feedback geben

| Symptom | Erste Prüfung |
| --- | --- |
| Bei der Projekterstellung werden Anwendung, Ziele, Pakete und Werkzeuge übersprungen | Setzen Sie `WAILS_EXP_USE_WAKE` in dem Terminal, aus dem Sie den Vorgang starten, und prüfen Sie, welche ausführbare `wails3`-Datei über `PATH` gefunden wird. Das globale `wails3 setup` verwendet immer den Ablauf für Einstellungen. |
| Eine Community-Vorlage muss migriert werden | Prüfen Sie vor der Aktivierung ihre Legacy-Konfiguration mit den Migrationsbefehlen. |
| Ein gespeicherter Build meldet fehlende Werkzeuge | Beim Erstellen eines Projekts wird die beabsichtigte Konfiguration gespeichert. Installieren Sie vor dem Build die gemeldeten Host-Anforderungen; bei der Erstellung werden nicht alle ausgewählten Werkzeuge installiert. |
| Eine für ein anderes Ziel gebaute ausführbare Datei startet auf diesem System nicht | Führen Sie sie auf dem ausgewählten Betriebssystem und der ausgewählten Architektur aus. Verwenden Sie für die lokale Entwicklung das Host-Ziel. |
| Im Prebuilt-Modus wird eine Binärdatei nicht gefunden | Prüfen Sie die [Dateinamen und Pfade der vorgefertigten Binärdateien](/experimental/yaml-builds/#use-prebuilt-desktop-executables) einschließlich der Unterverzeichnisse für mehrere Ziele. |
| Eine Manifeständerung schlägt fehl | Führen Sie `wails3 config check` für das betreffende Profil aus und folgen Sie dem Diagnosehinweis für das Feld. Wake greift nicht auf Taskfiles zurück. |

Prüfen Sie einen Build vor seiner Ausführung mit `wails3 build setup --plan --json`. `wails3 config check` validiert die Konfiguration, und `wails3 eject` schreibt einen inaktiven `wails.ejected.yaml`-Snapshot, ohne das aktive Manifest zu ändern. Prüfen Sie die Befehlsausgabe, bevor Sie sie weitergeben: Projektpfade und Speicherorte von Anmeldedaten können Rückschlüsse auf Ihre lokale Umgebung zulassen.

Geben Sie Feedback in den [Diskussionen zu Experimenten](https://github.com/wailsapp/wails/discussions/categories/experiments) oder [melden Sie einen reproduzierbaren Fehler](https://github.com/wailsapp/wails/issues). Geben Sie die Versionen Ihrer CLI und Ihres Frameworks, Host-Betriebssystem und -Architektur, das ausgewählte Ziel, den genauen Befehl, die Auswahl von Pure Go sowie die relevante Diagnose an. Geben Sie an, ob der Fehler beim Kompilieren, Paketieren, Signieren oder Ausführen der Anwendung aufgetreten ist. Fügen Sie ein minimales Manifest ohne Geheimnisse und, sofern hilfreich, die Ausgabe von `wails3 doctor` bei.
