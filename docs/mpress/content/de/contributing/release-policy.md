---
title: "Release-Richtlinie"
description: "Wie Wails v3 seine nächtlichen und zweiwöchentlichen Releases versioniert, wie Maintainer sie erstellen und warum Benutzer Versionen fixieren sollten."
slug: "contributing/release-policy"
sourcePath: "contributing/release-policy.md"
---

## Das Modell in einer Tabelle

Wails v3 veröffentlicht **zeitgesteuert, nicht funktionsgesteuert**. Nach der `v3.0.0`-Basisversion:

| Release | Tag | Rhythmus | GitHub-Release | npm `@wailsio/runtime` |
| --- | --- | --- | --- | --- |
| Nightly | `v3.<next>.0-nightly.<YYYYMMDD>` (UTC-Datum; bei erneuter Ausführung am selben Tag wird `.N` angehängt) | automatisiert, täglich, nur wenn zusammengeführte PRs im getesteten Release-Bereich benutzersichtbare Hinweise erzeugen | Pre-Release, **nicht** Latest | dieselbe Version ohne `v`, Dist-Tag `nightly` |
| Zweiwöchentlich | `v3.<next>.0` | automatisiert, jeden zweiten Sonntag 20:00 Australia/Sydney **(Tag unbestätigt)** | reguläres Release, Latest | dieselbe Version, Dist-Tag `latest` |
| Hotfix | `v3.<current>.<N>`, `N > 0` | selten, manuell | normale Veröffentlichung, Latest | dieselbe Version, Dist-Tag `latest` |
| Major | `v4.0.0` | nur bei inkompatiblen Änderungen | reguläres Release | `latest` |

`<next>` ist die höchste **veröffentlichte** Minor-Version von v3 plus eins. Ein Nightly ist eine Vorschau auf das **nächste zweiwöchentliche Release**. Deshalb basiert es auf dem höchsten Release-Tag (Pre-Releases werden ignoriert): Nach einem Hotfix `v3.1.1` ist das nächste Nightly weiterhin `v3.2.0-nightly.*`. Es muss eine höhere Version tragen, weil ein Pre-Release in der Sortierung unter seinem eigenen Release liegt: `v3.0.0-nightly.<date>` würde vor `v3.0.0` einsortiert.

**Eine Erhöhung der Minor-Version ist kein Feature-Meilenstein.** `v3.4.0` ist „das zweiwöchentliche Release nach `v3.3.0`“. Lesen Sie die Versionshinweise, nicht die Versionsnummer, um zu sehen, was sich geändert hat.

Die Richtlinie wird anhand der **Form** der Version ausgewählt: Ein `-nightly.`-Suffix kennzeichnet ein Nightly; jedes andere Suffix (`-alpha`, `-beta`, `-rc`) kennzeichnet einen älteren Build aus der Zeit vor GA; ohne Suffix handelt es sich um ein Release.

### Synchronisierte Versionen

Die CLI, das Go-Modul und das npm-Paket `@wailsio/runtime` verwenden **dieselbe Version** aus `v3/internal/version/version.txt` (`3.2.0-nightly.20261102` auf npm für den Tag `v3.2.0-nightly.20261102`). Mit `wails3 init` erstellte Projekte schreiben `@wailsio/runtime` auf die eigene Version der CLI fest; Entwicklungs-Builds der CLI greifen ersatzweise auf `latest` zurück.

## Durchgängiges Beispiel

| Datum | Ereignis | Tag | `go install ...@latest` wird aufgelöst zu |
| --- | --- | --- | --- |
| So., 25. Okt. | GA, manuelles Release | `v3.0.0` | `v3.0.0` |
| Mo., 26. bis Sa., 31. Okt. | Nightlies | `v3.1.0-nightly.20261026` ... `v3.1.0-nightly.20261031` | `v3.0.0` |
| So., 1. Nov., 20:00 Uhr Sydney | Minor-Release | `v3.1.0` | `v3.1.0` |
| Mo., 2. Nov. | Nightly (Vorschau auf das nächste zweiwöchentliche Release) | `v3.2.0-nightly.20261102` | `v3.1.0` |
| Mi., 4. Nov. | Hotfix, manuell, aus einem Release-Branch | `v3.1.1` | `v3.1.1` |
| So. 6. Dez. 20:00 Sydney | alle zwei Wochen (erstmals am `FORTNIGHTLY_ANCHOR_SYDNEY`) | `v3.2.0` | `v3.2.0` |
| So. 13. Dez. | Zwischenwoche: kein zweiwöchentliches Release, Nightly-Builds laufen weiter | | `v3.2.0` |
| So. 20. Dez. 20:00 Sydney | zweiwöchentlich | `v3.3.0` | `v3.3.0` |

Ein zweiwöchentliches Release wird immer über allen Nightlies mit derselben Nummer einsortiert, und ein Nightly wird nie zu `@latest`.

## Was Benutzer ausführen

| Ziel | Befehl |
| --- | --- |
| Neuestes Release (zweiwöchentlich oder Hotfix) | `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` oder `wails3 update cli` |
| **Reproduzierbar (empfohlen)** | einen exakten Tag festschreiben: `v3.1.0` in `go.mod`, CI und Dokumentation |
| Ein Nightly | dessen exakter Tag (`@v3.2.0-nightly.20261102`), `wails3 update cli -nightly` |
| Neuester Build beliebiger Art | `wails3 update cli -pre` |
| Runtime-npm-Paket | `@wailsio/runtime` (`latest` = zweiwöchentlich/Hotfix, `nightly` = Nightly) |

Warum dies funktioniert: Go löst `@latest` zum höchsten Tag **ohne Pre-Release-Suffix** auf und berücksichtigt Pre-Releases nur, wenn kein Release vorhanden ist. Das GitHub-Kontrollkästchen „pre-release“ ist für den Go-Proxy nicht sichtbar. Daher tragen Nightlies einen SemVer-Pre-Release-Suffix, statt sich darauf zu verlassen. Schreiben Sie Versionen in Produktionsumgebungen immer fest.

## Branches

| Branch | Zweck |
| --- | --- |
| `master` | Entwicklung und Nightlies. |
| `releases/**` | Kurzlebige Branches für einmalige Releases: das `v3.0.0`-GA-Release und Hotfixes. Es gelten dieselben erforderlichen CI-Prüfungen wie für `master`. |

Zweiwöchentliche Releases werden aus `master` erstellt, jedoch **nicht von dessen Spitze**: Der Workflow wählt den neuesten Commit seit dem vorherigen zweiwöchentlichen Release, dessen erforderliche Checks (`v3 Build Results`, `Run Go Tests`, `Bundled runtime matches source`) alle bestanden wurden, und taggt genau diesen Commit. Ist kein Commit grün, wird nichts veröffentlicht. Nightlies werden aus `master` erstellt und geben nur eine Warnung aus, wenn HEAD nicht grün ist.

## So erstellen Sie ein Release

Release-Rechte sind auf die Projektleitung beschränkt (siehe Governance-Dokument). Mitwirkende erstellen oder veröffentlichen niemals Tags; sie beschreiben benutzersichtbare Änderungen in PR-Titeln oder in einem Beschreibungsabschnitt `## Release notes`. Die Release-Automatisierung generiert Hinweise aus zusammengeführten PRs im exakt getesteten Commit-Bereich; `v3/UNRELEASED_CHANGELOG.md` wurde entfernt.

Alles läuft über **Nightly + Fortnightly Release v3** (`.github/workflows/nightly-release-v3.yml`):

- **Nightly (automatisch)** um 15:00 Uhr UTC. Wird übersprungen, wenn das Changelog für unveröffentlichte Änderungen leer ist.
- **Zweiwöchentlich (automatisch)** um 20:00 Ortszeit Sydney, jeden zweiten Sonntag. GitHub-Cron unterstützt nur UTC und kann „jede zweite Woche“ nicht ausdrücken. Deshalb laufen zwei Cron-Jobs (09:00 und 10:00 UTC) jeden Sonntag, und ein Guard-Job fährt nur fort, wenn es in Sydney 20:00 ist (unter Berücksichtigung der Sommerzeit) und der Sonntag ein ganzzahliges Vielfaches von zwei Wochen nach `FORTNIGHTLY_ANCHOR_SYDNEY` (6. Dezember 2026) liegt. Das zweiwöchentliche Release besteht das Release-Gate, wählt den neuesten grünen Commit aus, erhöht die Minor-Version, taggt diesen Commit, ohne das Changelog zu ändern, und aktualisiert anschließend nur die Versionsfelder auf `master` (`version.txt` und die Versionen der Runtime-Pakete). Dadurch bleiben Abhängigkeits- und Lockfile-Updates erhalten, die nach dem ausgewählten Commit gemergt wurden. npm veröffentlicht aus dem Tag, nicht aus `master`.
- **Manuell.** Führen Sie den Workflow mit `channel`, `dry_run` (standardmäßig aktiviert) und optional `release_version` aus. Ein Probelauf gibt Version, Art, GitHub-Flags, npm-Dist-Tag und Hinweise aus, ohne GitHub oder npm zu verändern.
- **GA oder Hotfix.** Lege `release_version` fest (`v3.0.0`, `v3.1.1`). Für einen Hotfix einer älteren Versionslinie kann zusätzlich `ref: releases/...` festgelegt werden; der zugehörige Release-Commit wird per Cherry-Pick zurück nach `master` übernommen.
- **`release_version` von `master`.** Setzen Sie außerdem `channel: fortnightly`. Die Version bestimmt die Release-Art und deren GitHub- und npm-Flags, der Kanal hingegen, wie das Release veröffentlicht wird: `fortnightly` taggt den getesteten Commit und synchronisiert anschließend die Versionsfelder nach `master`; `nightly`, der Standard, pusht zuerst einen Commit mit der Versionserhöhung nach `master` und taggt diesen.

Lokaler Probelauf: `cd v3/tasks/release && go run release.go --dry-run --channel fortnightly`; `go run release.go --print-policy v3.2.0-nightly.20261102` zeigt die abgeleiteten Flags.

### Sicherheitsmechanismen

- Eine automatisch ermittelte Version muss gemäß semantischer Versionsreihenfolge strikt größer sein als jedes vorhandene Tag (Vorabversion < Release-Version), andernfalls verweigert das Tool den Vorgang.
- Es wird jeweils nur ein Release-Job ausgeführt (gemeinsame Parallelitätsgruppe).
- Die Veröffentlichung auf npm wird durch das Release-**Tag** ausgelöst und baut den mit dem Tag versehenen Commit.
- Ein Probelauf endet vor jedem Commit, Push oder Tag und kann daher nicht zeigen, ob die Pushes eines echten Laufs akzeptiert werden.

**Pushes nach `master`.** `master` akzeptiert Änderungen nur über die Merge-Queue, daher wird jeder Push des Workflows dorthin abgelehnt:

- Bei `nightly` erfolgt der Push vor dem Tag, sodass der Lauf nach seiner CI fehlschlägt, ohne dass etwas getaggt wurde. Dies gilt auch für das automatische Nightly-Release.
- Bei `fortnightly` ist der Push der letzte Schritt, nach dem Tag und dem GitHub-Release. Bringen Sie die Versionssynchronisierung stattdessen als Pull Request ein: Führen Sie die Befehle aus dem Workflow-Schritt „Sync release commit back to master“ auf einem von `master` abgezweigten Branch aus und committen Sie mit der Nachricht `chore(v3): sync version to vX.Y.0`.

Solange der Workflow `master` nicht über die Merge-Queue aktualisieren kann, kann kein Nightly veröffentlicht werden, weder automatisch noch manuell. Ein manuelles Release von `master`, das `release_version` setzt, muss `channel: fortnightly` verwenden. Ohne `release_version` erhöht `fortnightly` die Minor-Version selbst. Verwenden Sie es daher nicht als Ersatz für ein Nightly.

## Release-Sperre

Das **zweiwöchentliche Release** (niemals das Nightly) verweigert das Taggen, solange einer der folgenden Punkte vorliegt:

1. offene Issues oder Pull Requests mit dem Label `P0` oder `release-blocker`;
2. offene Issues mit dem Label `regression`, die seit dem letzten zweiwöchentlichen Release erstellt wurden;
3. offene Dependabot-Warnungen mit kritischem oder hohem Schweregrad, offene Code-Scanning-Warnungen mit kritischem oder hohem Schweregrad sowie alle offenen Secret-Scanning-Warnungen, **nur für ausgelieferten Code**. Warnungen, die sich ausschließlich unter `v2/internal/staticanalysis/test/` (Fixtures für statische Analysen), `v3/examples/`, `v2/examples/`, `website/`, `docs/`, `.github/` oder in einem `examples/`-Verzeichnis befinden, werden ignoriert (`SHIPPED_ALERT_IGNORE` in `v3/tasks/releasegate/main.go`, **vom zuständigen Verantwortlichen zu prüfen**);
4. Sicherheitshinweise des Repositorys, die sich noch im Status `triage` befinden.

**Wer einen Blocker setzen kann.** Ein Label zählt nur, wenn sein neuestes `labeled`-Ereignis (ohne ein späteres `unlabeled`-Ereignis) von einem Mitglied des Teams `wailsapp/maintainers` oder von einem Mitwirkenden mit der Berechtigung `maintain`/`admin` stammt. Dasselbe von einer anderen Person angewendete Label wird ignoriert und protokolliert, sodass Außenstehende eine Veröffentlichung weder blockieren noch die Blockierung aufheben können. Das automatisch angewendete Label `high-priority` wird bewusst **nicht** verwendet. Bot-Konten wie `taliesin-ai` passieren die Zulassungsliste, wenn sie über `maintain` verfügen; dies ist beabsichtigt, und der Triage-Agent darf Blocker-Labels mit entsprechenden Nachweisen anwenden.

**Verhalten bei Fehlern.** Das Gate bleibt im Fehlerfall **geschlossen**: Wenn eine Alert-API oder die Allowlist nicht gelesen werden kann, wird das vierzehntägliche Release gestoppt. Bei einem Fehlschlag taggt es nichts, schreibt die Liste (mit Links) in die Job-Zusammenfassung und aktualisiert einen Kommentar im einzigen Issue „Fortnightly release status“, sofern die Repository-Variable `FORTNIGHTLY_STATUS_ISSUE` gesetzt ist.

**Einrichtung, die der Owner auf GitHub vornehmen muss** (nichts wird automatisch angelegt): die Labels `P0`, `release-blocker` und `regression` anlegen; das Issue „Fortnightly release status“ anlegen und `FORTNIGHTLY_STATUS_ISSUE` auf dessen Nummer setzen; `WAILS_REPO_TOKEN` Lesezugriff auf Issues, Pull requests, Administration (Collaborator-Berechtigung), Dependabot alerts, Code scanning alerts, Secret scanning alerts, Repository security advisories und Members der Organisation gewähren, dazu Schreibzugriff auf Issues für den Statuskommentar. Das standardmäßige `GITHUB_TOKEN` kann diese nicht lesen.

**Außerkraftsetzung.** `override_reason` (Workflow-Dispatch-Eingabe) überspringt die Sperre. Der Grund, der ausführende Akteur und jede übersprungene Sperre werden in die Zusammenfassung und das Status-Issue geschrieben. Nur der Release-Verantwortliche sollte diese Option verwenden. GitHub kann eine Eingabe nicht auf eine einzelne Person beschränken. Führe den Release-Job daher in einer Umgebung mit erforderlichen Prüfern aus (empfohlen), damit eine Außerkraftsetzung ausdrücklich genehmigt werden muss.

## Verwandte Themen

- [Tests und Continuous Integration](/contributing/testing-ci/)
- [Triage für Maintainer](/contributing/maintainer-triage/)
