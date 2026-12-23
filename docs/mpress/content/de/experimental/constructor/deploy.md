---
title: "Erstellen, paketieren und signieren"
description: "Benennen Sie Ihre Anwendung, wählen Sie für jedes System aus, was beim Paketieren erstellt wird, signieren Sie es und verfolgen Sie den Build in der Pipeline – ausgehend von Constructors Phase „Bereitstellen“."
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

Die Phase **Bereitstellen** macht aus Ihrem Projekt etwas, das Sie weitergeben können. Im linken Bereich stehen der Name der Anwendung und die zu erstellenden Elemente. Am unteren Rand befinden sich **Erstellen** und **Paketieren**; die **Pipeline** rechts verfolgt jeden Schritt während der Ausführung.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Bereitstellen: links die Identität der Anwendung und die beim Paketieren erstellten Elemente, darunter Erstellen und Paketieren; rechts die Pipeline von den Ansichten über die Kompilierung bis zu den einzelnen Linux-Paketen" expand}

## Anwendung benennen

Oben im Bereich „Bereitstellen“ steht die Identität der Anwendung: **Produktname**, **Unternehmen**, **Anwendungs-ID**, **Version** und unter **Details** eine **Beschreibung**. Jeder Wert wird beim Verlassen des Felds unter `project:` in `wails.yaml` gespeichert. Wenn Sie das Produkt umbenennen, wird auch ein Fenster umbenannt, dessen Titel dem alten Namen entsprach.

Das Symbol ist ein einziges Bild für alle Systeme: eine quadratische PNG- oder JPEG-Datei, idealerweise 1024 × 1024, gespeichert als `build/appicon.png`. Klicken Sie auf **Ändern…**, um ein anderes auszuwählen. Ein nicht quadratisches Bild wird abgelehnt; ein kleines wird mit dem Hinweis akzeptiert, dass es unscharf wirken wird.

## Erstellen und paketieren

- **Erstellen** entspricht `wails3 build`: die Anwendung für diesen Computer, ohne sie zu paketieren.
- **Paketieren** entspricht `wails3 package`: die Anwendung und die unter **Beim Paketieren erstellen** ausgewählten Pakete.

Die Konsole zeigt die Ausgabe an. Nach Abschluss lautet ihre Überschrift „Erstellt“ oder „Paketiert“. Mit **Anzeigen** zeigen Sie das Ergebnis in Ihrem Dateimanager an, mit **Erstellte Anwendung öffnen** starten Sie sie. Falls etwas fehlschlägt, nennt die Überschrift den Grund, der fehlgeschlagene Schritt wird in der Pipeline rot und die nachfolgenden Schritte werden als „Blockiert“ angezeigt.

## Auswählen, was beim Paketieren erstellt wird

**Beim Paketieren erstellen** führt auf, was dieser Computer erstellen kann. Die Anwendung selbst wird immer erstellt. Jedes Paket hat einen Schalter; mit dem danebenstehenden **>** öffnen Sie seine Einstellungen.

@tabs{sync-key="platform"}
[macOS]
- **Disk-Image** (`.dmg`), das Fenster, aus dem jemand Ihre Anwendung in „Programme“ zieht. Standardmäßig aktiviert.

[Windows]
- **Installationsprogramm** (`.exe`), ein NSIS-Installationsprogramm. Standardmäßig aktiviert. Das mitgelieferte Installationsprogramm ist in Go geschrieben. NSIS selbst wird daher nur für ein eigenes Skript, Definitionen oder eine andere Sprache als Englisch benötigt.
- **MSIX**.

[Linux]
- **Debian und Ubuntu** (`.deb`), **Fedora** (`.rpm`), **Arch** (`.pkg.tar.zst`) und **Void** (`.xbps`), die GTK und WebKitGTK vom System beziehen.
- **AppImage**, das beide mitbringt. Standardmäßig aktiviert.

@end

Ihre Auswahl wird in `wails.yaml` unter jedem System als `formats:` gespeichert. Fehlt das Werkzeug für ein Paket, wird neben seinem Schalter eine Warnschaltfläche wie **NSIS erforderlich** angezeigt.

**Andere Zielsysteme** darunter führt die anderen Systeme jeweils mit der Anzahl der dafür erstellten Pakete auf. Wählen Sie ein System aus, um festzulegen, was dafür erstellt wird, und es von hier aus zu paketieren, sofern dieser Computer dies kann. Unter **Werkzeuge** steht, was zum Erstellen für ein anderes System benötigt wird, etwa Docker oder Podman.

## Signieren

Aktivieren Sie **Signieren**, um die beim Paketieren erstellten Elemente zu signieren, damit sie auf dem Computer einer anderen Person ohne Warnung geöffnet werden. Ein Hinweis daneben nennt den Umfang, etwa „Signiert und notarisiert“ oder „Nicht signiert“. Zum Signieren muss zunächst Folgendes festgelegt sein:

@tabs{sync-key="platform"}
[macOS]
In den macOS-Einstellungen unter **Signieren** eine **Signieridentität** oder eine **Zertifikatsdatei** (`.p12`). Ohne beides wird eine Anwendung nur für diesen Mac ad hoc signiert. Mit einem **Schlüsselbundprofil** aus `xcrun notarytool store-credentials` oder mit einem App Store Connect-API-Schlüssel samt dessen ID und Aussteller-ID notarisiert „Paketieren“ die Anwendung zusätzlich.

[Windows]
In den Windows-Einstellungen unter **Signieren** eine **Zertifikatsdatei** (`.pfx`) oder einen **Zertifikatfingerabdruck**. Ein Fingerabdruck erfordert SignTool. Als **Zeitstempelserver** wird `http://timestamp.digicert.com` verwendet, sofern Sie keinen anderen festlegen.

[Linux]
In den Linux-Einstellungen unter **Signieren** eine **PGP-Schlüsseldatei**. AppImages und Void-Pakete werden nicht signiert; deaktivieren Sie sie daher, um die übrigen zu signieren.

@end

„Signieren“ schreibt ein Profil namens `signed` nach `wails.yaml`. Ist es aktiviert, entspricht „Paketieren“ `wails3 build signed`. Falls `wails.yaml` bereits ein Profil dieses Namens enthält, das nicht von „Signieren“ geschrieben wurde, benennen Sie es zuerst um.

## Einstellungen für jedes System

Mit dem **>** neben einem Paket oder einem System unter **Andere Zielsysteme** öffnen Sie dessen Einstellungen im Bereich **Zielsysteme**. Dieser ersetzt bis zum Schließen die Pipeline und die Konsole. Seine Registerkarten heißen **macOS**, **Windows**, **Linux**, **Standardwerte** und **Werkzeuge**.

@tabs{sync-key="platform"}
[macOS]
- **App**: die **macOS-Mindestversion**.
- **Disk-Image**: **Disk-Image gestalten…** öffnet einen Designer für das zugehörige Fenster. Ziehen Sie die Symbole an die gewünschten Positionen und wählen Sie eine Größe sowie eine Hintergrundfarbe, einen Farbverlauf oder ein Bild. Ihre Änderungen werden fortlaufend in `build/darwin/dmg.json` gespeichert.
- **Signieren** und **Notarisieren**, siehe oben.

[Windows]
- **Installationsprogramm**: **Installieren für** alle oder nur die installierende Person, die **Sprache**, die **Verknüpfungen**, die **Komprimierung**, der **Installationsordner**, eine **Lizenzdatei** und bei einer Anwendung mit Webansicht, ob **WebView2** installiert werden soll, wenn es fehlt. Ein eigenes **Installationsskript** ersetzt das mitgelieferte.
- **MSIX**: der **Herausgeber**, der mit dem Antragsteller des Zertifikats übereinstimmen muss, und das **Manifest**.
- **Signieren**, siehe oben.

[Linux]
- **Alle Pakete**: der **Betreuer** im Format `Name <email>`.
- Die **Abhängigkeiten** jedes Pakets und der **Abschnitt** eines `.deb`.
- **AppImage**: die **Kategorien**, **GTK** 3 oder 4, **Update-Informationen** und eine
  **Prüfsummendatei**.
- **Signieren**, siehe oben.

@end

Eine Einstellung stammt aus der `wails.yaml` des Projekts, andernfalls aus deinen eigenen Standardwerten oder aus den integrierten Standardwerten. Die Beschriftung gibt die jeweilige Quelle an. Bewege den Mauszeiger über eine Einstellung, um sie für dieses Projekt festzulegen, zum Standardwert zurückzukehren oder sie mit **Als eigenen Standardwert für alle Projekte speichern** zu übernehmen. Der Tab **Standardwerte** listet deine Standardwerte auf. Sie werden auf jedem System in `~/.config/wails/defaults.yaml` gespeichert oder unter `$XDG_CONFIG_HOME`, wenn dies festgelegt ist.

## Smartphones und Tablets

**Weitere Ziele** führt auch iOS und Android auf. Wähle eines davon aus. Wenn das Projekt noch nicht dafür gebaut werden kann, fügt **iOS hinzufügen** oder **Android hinzufügen** das Ziel hinzu. Dabei wird nur das Ziel in `wails.yaml` eingetragen: Deine Ansichten und dein Go-Code bleiben unverändert, und Wake erstellt das Smartphone-Projekt bei jedem Build unter `.wails`. Ein Projekt, das mit einem Taskfile gebaut wird, muss zuerst zu Wake migriert werden.

- **iOS** wird auf einem Mac mit Xcode gebaut. Unter Windows oder Linux kannst du das Ziel dennoch hinzufügen und konfigurieren und es anschließend auf einem Mac bauen. **Für Simulator bauen** erstellt eine App für den iOS Simulator und erfordert keinen Apple-Account. **Für iOS paketieren** erstellt eine `.ipa` für ein Gerät oder den App Store und erfordert eine **Signieridentität** sowie ein **Bereitstellungsprofil**.
- **Android** erfordert Java, das Android SDK und das Android NDK. Der Tab **Werkzeuge** zeigt, wie du diese jeweils installierst. **Für Android paketieren** erstellt ein unsigniertes Paket, das von der Play Console abgelehnt wird. **Paketieren und signieren** erstellt ein signiertes Paket und erfordert einen **Keystore**, einen **Schlüsselalias** und eine **Passwortvariable**: den Namen einer Umgebungsvariable, die das Passwort enthält und vor dem Start von Constructor gesetzt werden muss.

Die Seite eines Smartphones nennt alle fehlenden Werkzeuge. Was der jeweilige Build erzeugt, wird in der Pipeline angezeigt. [Smartphones und Tablets](/experimental/fluidui/mobile/) beschreibt die Werkzeuge und die Ausführung in einem Simulator, einem Emulator oder auf einem Gerät.

## Werkzeuge

Der Tab **Werkzeuge** zeigt, was auf diesem Computer installiert ist. Nur Go ist zwingend erforderlich. Die übrigen Werkzeuge werden ausschließlich für die Pakete und Ziele benötigt, die sie angeben, etwa NSIS, Docker oder Podman, Xcode oder SignTool. Bei einem fehlenden Werkzeug zeigt **Installationsanleitung** den passenden Befehl für dein System. Nachdem du es installiert hast, prüft **Erneut prüfen** noch einmal.

## Die Pipeline

Die **Pipeline** stellt vor der Ausführung die Schritte für Build und Paketierung anhand des Plans von [Wake](/experimental/wake/), dem Build-System, dar: die Ansichten, die Symbole, die Kompilierung, das Signieren und jedes Paket. Während der Ausführung leuchtet jeder Schritt auf und zeigt anschließend seine Dauer an oder „Aktuell“, wenn sich nichts geändert hat. Klicke auf einen abgeschlossenen Schritt, um seine Ergebnisse anzuzeigen, oder auf einen fehlgeschlagenen Schritt, um den Grund in der Konsole zu sehen. Ziehe, um dich in der Darstellung zu bewegen. Mit dem Mausrad, einer Aufziehgeste oder Strg-Scrollen zoomst du.

Ein Projekt, das vor Wake erstellt wurde, wird mit einem Taskfile gebaut. Seine Deploy-Phase funktioniert, einige Einstellungen sind jedoch abgeblendet, und unter Signieren steht „Nur Wake“. `wails3 migrate` migriert ein solches Projekt noch nicht. Um es zu Wake zu migrieren, erstelle daher mit `wails3 init` ein neues Projekt und kopiere deine `main.go`, `views/` und Bilder hinein, wie unter [Bekannte Einschränkungen](/experimental/fluidui/what-to-expect/) beschrieben.

Weiter: [Einstellungen und Tutorials](/experimental/constructor/settings/).
