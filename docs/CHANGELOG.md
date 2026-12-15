# Changelog

Shipped work, newest first. Roadmap and open ideas live in
[BACKLOG.md](BACKLOG.md); the code layout is described in
[../ARCHITECTURE.md](../ARCHITECTURE.md).

## Unreleased — Papercuts from a dev-client session

Five reports from an agent driving an Expo dev client on an AVD (0.24.4).

- **`adb-mcp update --check`** no longer installs. It prints current and latest
  and exits 0 (up to date), 1 (behind) or 2 (check failed or bad flag).
- **`doctor`** shows the latest release tag and whether you are behind; offline
  it falls back to the releases URL.
- **`launch_app`** returns one line (no launcher activity; try
  `launch_dev_client`) instead of monkey's argument dump.
- **`app_state`** reports `foreground_package` and notes when another package is
  in front, also when the queried app is not running. **`launch_dev_client`**
  warns when the package in front is not the one you named (two installs
  sharing a URL scheme).
- **`describe_ui` `compact`** drops rows with no text, desc or id that are not
  clickable or focused, and says how many it dropped.

## v0.25.0 — The server puts back what it changes and cancels what it starts

One new tool (`cancel_build`, 81 in all) and a hardening pass. The pass came from
listing what the server relied on without ever checking, and then making each of
those things checked, reported, or undone.

**New: `cancel_build`.** Stops a running background Gradle build. `build_status`
then reports it as failed with "cancelled by cancel_build". A running build is
also cancelled when the server exits, so a client that goes away no longer leaves
a Gradle wrapper behind. Only the newest 32 finished builds stay queryable.

**Changed: device state the server changes is recorded and put back.**
`set_battery`, `set_status_bar`, `stay_awake`, `set_dark_mode` and
`set_device_lock` change the device in ways that outlive the call. The server now
records each one, `doctor` lists anything still applied with the call that undoes
it, and on exit the server puts back battery, status bar demo mode, stay-awake
and dark mode. Stay-awake, dark mode and the demo-mode flag go back to the value
the server found (when it could read it); an emulator battery returns to AC on
and 100%, not to whatever it showed before. The lock is never undone, because the
old credential is unknown. If entering demo mode fails partway, it is rolled
back. A tool handler that panics now returns an error and the cleanup still runs.

**Fixed: arguments reach the device intact.** Text from `tap_on_text` and
`tap_element` with `via_accessibility`, the credential for `set_device_lock`,
URLs and package names were passed to `adb shell` unquoted, so a space, `&` or `$`
cut them short: a PIN containing `&` locked the device with the wrong PIN. They
are quoted now. Emulator console arguments reject control characters, so a newline
can no longer inject a second console command. `input_text` rejects `%s` and
non-ASCII text, which Android's `input text` cannot type, instead of reporting
success.

**Fixed: an exact accessibility tap was never exact.** The bridge click sent
`partial` as a string, and the bridge read it as a boolean, so `partial=false`
fell back to a partial match. It is sent as a boolean.

**Fixed: results are tied to the run that produced them.** Test and coverage
reports older than the build are ignored (a failed compile used to show the
previous run's failures), `build_and_run` installs the APK of the variant it
built and says so when none exists, and an up-to-date test task says it found no
fresh reports. Scaffolded projects pin Gradle 8.9, so they build with an older
system Gradle. A non-executable `gradlew` names the file and the fix. A hung child
process can no longer keep a build "running". Secret redaction covers spaces
around `=`, JSON, `Authorization` and `X-*-Key` headers and PEM blocks, and build
logs go in a private directory and are pruned after a day.

**Fixed: a failed check no longer reads as an answer.** `app_state` no longer says
"not installed" or "not running" when the probe itself failed, and with several
processes it says the bundle source is unknown. `last_crash` errors when it could
not read the crash log instead of reporting a clean device. The foreground-activity
and device-secure checks error instead of guessing. `boot_emulator` picks the
emulator it launched (not any new device), refuses to start a second emulator
beside one that is still unnamed, and waits for the package manager.
`stop_screen_record` on a sleeping display fails with the cause instead of saving
a 0-byte file, and `start_screen_record` warns at the start.

**Changed: annotations say what a tool can do.** Destructive tools go from 12 to
22. The Gradle tools that take `task` or `args` (`list_gradle_tasks`,
`list_gradle_variants`, `build_and_run`, `run_unit_tests` and the coverage tools),
`boot_emulator` (`wipe_data`), `start_logcat_capture` (it clears logcat),
`stop_screen_record` (it overwrites the file) and `cancel_build` are destructive;
`wait_for_text` and `render_stats` are no longer read-only; `rotate_screen` is no
longer idempotent. A test now fails when a read-only tool has a parameter that
deletes, overwrites or runs arbitrary work.

**Behaviour change: clients that ask before running destructive tools will now ask
for `build_and_run`, `run_unit_tests`, `list_gradle_tasks` and the others above.**

**Also.**
- `list_devices` honours its `serial` argument.
- More than thirty handlers reject a blank required argument before any adb call.
- A `run_sequence` tap or swipe step without coordinates is rejected, not sent to
  (0,0), and a sleep step is capped at 300 seconds like `wait`.
- `session_set_defaults` rejects a relative `project_dir` or one without a Gradle
  wrapper, and notes a serial that is not attached.
- An invalid `ANDROID_HOME` is replaced for Gradle with the SDK adb found, and
  `doctor` says so.
- The accessibility bridge takes its version from `VERSION`, and `doctor` shows the
  installed bridge next to the server. An older bridge you installed reports 1.0
  and keeps working; `adb-mcp bridge install` upgrades it.
- A Makefile version that fell back to nothing without git history now falls back
  to `VERSION`.
- Workflows run only on version tags (the push and pull-request workflow is gone),
  and the release runner is pinned to `ubuntu-24.04`.

## v0.24.6 — The plugin launcher reads nothing from the environment again

No new tools and no change to the server binary. One change to the Claude Code
plugin's launcher.

**Reverted: the environment allowlist from v0.24.5.** The Claude directory held
v0.24.5 for "Uses a credential from the user's machine" in `launcher/launch.js`
and "Update adds credential forward". The allowlist made the launcher read
`process.env` to filter it, and the directory's scan reads that as taking the
installer's credentials. `launch.js` is back to the v0.24.4 code: it never reads
the environment, and the server inherits it unchanged, as the standalone binary
and the Codex plugin do. Gradle builds started through the plugin see
`ORG_GRADLE_PROJECT_*` and other variables again.

## v0.24.5 — The Claude plugin hands its server only the environment it needs

No new tools and no change to the server binary. One change to the Claude Code
plugin's launcher.

**Changed: the launcher no longer passes its whole environment to the server.**
`launcher/launch.js` started the downloaded server with the installer's full
environment, so a token or API key exported in the user's shell reached a binary
fetched on first run. The Claude directory held v0.24.4 for this ("Uses a
credential from the user's machine"). The server now receives only `PATH`,
`HOME`, `USER`, locale and temp-dir variables, `ANDROID_*`, `JAVA_HOME`,
`GRADLE_USER_HOME`, `GRADLE_OPTS`, `JAVA_TOOL_OPTIONS`, the proxy variables and
the Windows system variables.

**Behaviour change: Gradle builds started through the plugin no longer see
credentials in the environment.** Variables such as `ORG_GRADLE_PROJECT_*` and
`NPM_TOKEN` are not on the list, so a build that reads a private-registry token
from the environment fails to resolve it when run through the plugin. The
standalone binary and the Codex plugin are unaffected: they inherit the
caller's environment as before.

## v0.24.4 — Every tool says what it can do, and the guides travel with the skills

No new tools. A batch of changes to what a model is told about the existing 80,
plus three fixes.

**Added: a title and safety hints on every tool.** All 80 tools carry an MCP
title and the read-only, destructive, idempotent and open-world hints, so a
client can ask before running one that destroys data. 22 tools only observe, 46
add state, 12 can destroy, and 12 reach outside the device.

**Added: `docs/stats.json`.** The version and the tool, guide and safety counts,
written by `make docs` from the code and compared by `make docs-check`, so the
project website can read them instead of matching a sentence in `TOOLS.md`.

**Changed: each plugin skill now contains its full guide.** They were one-line
pointers to an MCP resource, which Claude Desktop does not read. Tool
descriptions and the server instructions no longer send the model only to
resources.

**Fixed: credentials in more output.** `gradle wrapper` output and the failure
traces read from JUnit XML are now redacted like the rest of the Gradle output.

**Fixed: `boot_emulator` on an AVD that is already running.** It returned a
failure after its whole timeout for an emulator that worked. It now returns the
running emulator's serial at once. `no_snapshot` was true by default, which
also refused that call, so it is now unset unless given: unset means a cold boot
when launching and is ignored for a running emulator. An explicit
`no_snapshot: true` or `wipe_data: true` on a running AVD still errors and says
to stop it first.

## v0.24.3 — A plugin the directory can accept

v0.24.2 bundled six server binaries into the Claude plugin. The directory's
rules rule that out: a plugin file over 5 MiB stops validation (ours were 9 to
10 MB), a compiled executable is held for a reviewer, and a top-level `bin/`
folder stops claude.ai and Cowork from installing the plugin at all. v0.24.2's
code is unaffected; its plugin folder is what this release replaces.

**Changed: the plugin launcher downloads the server instead of carrying it.**
`.mcp.json` still runs `node ${CLAUDE_PLUGIN_ROOT}/launcher/launch.js`, a small
readable file. On first run it fetches the one build for the machine from the
GitHub release, checks its SHA-256 against `launcher/release.json`, keeps it under
`${CLAUDE_PLUGIN_DATA}`, and re-checks it on every start. A download that does not
match the pin is discarded and never run. The binaries are removed from the tree
(they stay in v0.24.2's history).

**Added: the release publishes the builds the launcher downloads.** Each release
now carries `adb-mcp_<tag>_<os>_<arch>[.exe].gz` for the six targets and
`plugin-checksums.txt`, the SHA-256 of each uncompressed build. After the release,
`make plugin-pin TAG=<tag>` writes those into `release.json`; the pin is its own
commit. `make plugin-pin-check` compares it to the
release. Until that commit lands the launcher has no pin and says so.

**Added: the listing details the directory reads**, all in `plugin.json`: a short
`description`, `icon`, `documentationUrl`, `supportUrl` and `privacyPolicyUrl`
(new [docs/PRIVACY.md](PRIVACY.md)), and a plugin README that says what the plugin
runs, downloads and sends.

## v0.24.2 — A plugin that carries its own server

The Claude directory held v0.24.1 under its policy: "MCP server command wasn't
read". The plugin's `.mcp.json` ran a bare `adb-mcp` from the user's `PATH`, and
the policy wants the server bundled in the plugin and started from a path under
`CLAUDE_PLUGIN_ROOT`. v0.23.0 stays live until a version passes.

**Changed: the Claude plugin bundles the server.** `plugin/adb-mcp/bin/` holds a
build for each of macOS, Linux and Windows on amd64 and arm64, and `.mcp.json`
now runs `node ${CLAUDE_PLUGIN_ROOT}/bin/launch.js`. The launcher picks the build
for the machine, checks it against `bin/checksums.txt`, and starts it with stdio
passed straight through, so the MCP stream never goes through Node. A binary that
does not match its checksum, or is not listed, is not run. Signals are forwarded
and the exit code is kept. Installing the plugin no longer needs `install.sh`; it
does need `node` on `PATH`. The Codex plugin is unchanged and still uses `adb-mcp`
from `PATH`.

**Added: a square PNG icon** at `plugin/adb-mcp/.claude-plugin/icon.png` (1024 px,
rendered from `assets/plugin-icon.svg`), which the directory requires and
does not accept as SVG.

**Added: release checks for the bundle.** `make plugin-bins` builds the six
binaries and `checksums.txt` with the release flags, and is run in the release
commit only, so the binaries enter history once per release. The release gate
(`scripts/check-plugin-bins.sh`) fails if any of the six is missing, not
executable, differs from `checksums.txt`, or if the one runnable on the CI machine
reports a version other than the tag. `make plugin-test` covers the launcher and
that check; CI runs it on every push.

## v0.24.1 — Builds an agent can wait on, and docs that match the code

A field report from a bare React Native test run said the
agent called two adb-mcp tools and did everything else through the shell. Checked
against the code, each reason was real: `gradle_build` held the call open for the
whole 4-5 minute build and answered with a bare tail, nothing could read the
`applicationId` out of a built APK, and only one tool redacted credentials from
Gradle's output. This release fixes those, then fixes the drift a review of every
tool description and guide found afterwards.

**Added: `gradle_build` returns a summary and a log path, and can run in the
background.** The result is now the build's status, duration, error count, the
first five errors and the APKs under `build/outputs` (newest first, so an APK
from an earlier build can be in the list), plus the path of the **full log**.
The error count includes Gradle's own failures, the line under `* What went
wrong:` ("Task not found", dependency resolution), which have no compiler line.
Pass `background: true` and the call returns a job id and log path at once; the
log fills as Gradle runs. The new **`build_status`** tool (tool 80) reports
`running` with elapsed time, or the final summary. Jobs live only as long as the
server process, and a background build is stopped after 60 minutes.
`build_and_run` shares the same build path, so a failed build there returns the
same summary and log path. It still blocks for the whole build. The test and
coverage tools remain foreground-only; for a long run, start the same task with
`gradle_build` and `background: true`.

**Added: `get_app_details` reads an APK.** Pass `apk_path` instead of `package`
to get the package id, version and launcher activity from a local APK with the
SDK's `aapt2`, with no device attached: the `applicationId` right after a build
without grepping `build.gradle`. `aapt2` is found under the SDK's `build-tools/`
(newest first) rather than on `PATH`.

**Fixed: only one tool redacted credentials from Gradle output.** A `--info`
build echoes properties from `~/.gradle/gradle.properties`, which is where
private Maven repository credentials live. The output of every Gradle run, and
the build log on disk, now masks credential-shaped assignments
(`*password*`, `*token*`, `*key*`, `*secret*`), bearer tokens and `user:pass@`
URLs. Not covered: the wrapper-generation output and the test-failure traces read
from JUnit XML.

**Fixed: text that told agents to make a call that does not exist.** Eleven
places said `adb_reverse tcp:8081`, but the tool takes an integer `device_port`.
Two tool descriptions, three runtime messages and a guide now say
`adb_reverse {device_port: 8081}`, and tests over the listed tool descriptions
and the guides fail if the shorthand returns.

**Fixed: descriptions and guides that no longer matched the code.** The
`build-and-test` guide describes the summary, background builds and `apk_path`.
`is_device_secure` and its guide sentence now match the implementation
(`locksettings verify` first, `get-disabled` as the fallback).
`list_gradle_tasks` no longer advertises the test runners' `json` flag. The two
coverage descriptions and `fingerprint_touch` are about a third of their old size,
with the detail left in the guides.

**Added: the plugin is installable from the repo.** A repo-root marketplace
manifest means `/plugin marketplace add iksnerd/adb-mcp` works today, alongside
the Codex plugin; the README documents both install paths and says the plugin
registers the server but does not install the binary.

**Changed: build and release tooling.** `go.mod` now names `toolchain go1.26.10`
(the `go 1.26` minimum is unchanged): `govulncheck` against go1.26.4 reported 16
standard library vulnerabilities, all fixed in 1.26.10, and the repo previously
named no patch, so a plain build used whatever Go it found. The release workflow
already built with the newest 1.26 patch, so earlier binaries were not affected.
`golang.org/x/sys` moves to v0.44.0 for a Windows-only integer overflow the code
does not call. `actions/checkout` and `actions/setup-go` move to v7,
`actions/setup-java` to v5 and `android-actions/setup-android` to v4.

**There is no v0.24.0 release.** That tag was pushed and its release run failed in
"Set up Android SDK" before building or publishing anything, because Google no
longer serves the `tools` package that `setup-android@v3` installs. The tag is
left in place rather than moved, so v0.24.1 is the first release with this
content. Nothing was published under v0.24.0: no GitHub Release, image or
registry entry.

80 tools, 6 guides.

## v0.23.0 — Guidance that reaches the agent, and the right Metro

Field round 11 (see [BACKLOG.md](BACKLOG.md)) opened with a finding that was not
about a tool at all: a reporter drove a device for an hour, worked several things
out the hard way, and read **zero** `android://guide/*` resources until a human
told them to. Resources are a pull channel and agents do not pull. So this
release moves the guidance that is expensive to miss into channels that land on
their own, and fixes the three tool gaps that were still producing confident
wrong answers.

**Added: the server now returns MCP `instructions`.** They arrive on
`initialize` and land in the model's system prompt before any tool is called —
the only channel here that does not depend on the agent choosing to read
something. Deliberately about fifteen lines, because they sit in every session's
context forever: `adb_reverse` before launching a dev client, `app_state` before
believing anything, absence-is-not-evidence, viewport-scoped reads,
`run_sequence` for timing, and the guide URIs. Everything else stays in tool
descriptions (read at the moment of use) and error messages (read at the moment
of being wrong).

**Fixed: `app_state` could not tell the RIGHT Metro from a WRONG one.** A dev
server left running from another checkout still holds port 8081, so a dev client
connects to it and every signal reads healthy — `bundle_source: metro`, an
established socket, no warning anywhere — while the JavaScript executing belongs
to a different branch. That is worse than the embedded-bundle case, which at
least looks wrong the moment you check it. `app_state` now identifies *which*
dev server, resolved host-side: port, URL, the listening pid and command, and
the **project root** that process is running in. The live-socket probe also runs
whenever the process could still be on a dev server rather than only when logcat
came back inconclusive, since it is the only thing that reports which port.
Where the host process cannot be identified (no `lsof`, or a server on another
machine) the response says so instead of implying certainty.

**Fixed: `source_path` staleness detection could silently produce nothing.**
Passed in exactly its documented scenario, it returned `source_mtime` and then
no marker, no comparison and no verdict, while the running JavaScript was
several commits behind. There is now a `stale_verdict` (`stale` / `current` /
`undetermined`) with a `stale_reason` on **every** path that takes a
`source_path` — not installed, not running, embedded bundle, wrong-checkout
Metro, no HMR marker logged yet, or a real timestamp comparison. `undetermined`
names why and what to do about it. Silently skipping a check a caller asked for
is the failure mode the whole field-feedback room exists to catch.

**Fixed: text matching missed on typographic punctuation.**
`tap_on_text("Don't allow")` found nothing on the runtime permission dialog,
whose label is `Don’t allow` with U+2019, and the error read as "the element is
absent". Curly quotes, en/em dashes, the ellipsis, the non-breaking-space family
and zero-width characters are now folded to ASCII on **both** sides of every
text match (`tap_on_text`, `tap_element`, `wait_for_text`, `enter_pin`,
`describe_ui {query}`), so the fold can never make a match narrower than a
literal comparison would.

**Added: `render_stats`** (tool 79). `describe_ui` is viewport-scoped at every
filter, including `all` — Android omits a `ScrollView`'s off-screen children
from the accessibility tree — which makes it the right instrument for "is X on
screen?" and the wrong one for "how many views did this list actually mount?".
`render_stats` reads `dumpsys gfxinfo`: total views, render-node kB, a
per-`ViewRootImpl` breakdown, jank percentage and frame-time percentiles, plus
the `Choreographer` skipped-frame tally scoped to the app's own pid. Those
numbers together are what argues an unvirtualised list, and they were three
separate shell-outs before. `reset: true` zeroes the frame counters after
reading so the next call measures one interaction. `describe_ui` now says out
loud that it stays viewport-scoped, and points here for counting.

**Added: `android://guide/rn-expo`** (guide 6). RN/Expo has produced the most
expensive papercuts in this project's history and that knowledge was spread
across two bullets in the driving guide and several tool descriptions. The new
guide leads with the ordered recipe, because the ordering is the part people get
wrong, and collects the traps that had no home: a stray Metro from another
checkout holding the port; `expo run:android` skipping prebuild when `android/`
already exists, so config-plugin manifest changes never apply and a runtime
permission request fails for no visible reason; `force-stop` plus `monkey`
landing on the Dev Launcher list; a non-default port having to move in two
places at once. Both plugins gained the matching thin skill.

**Changed: a failed `tap_on_text`/`tap_element` now teaches.** An agent reads an
error at the exact moment it is wrong, with full attention and a concrete goal —
no other channel has that property. The miss now names the focused window, lists
what IS on screen closest-first, and states the viewport rule, instead of "no
element matching X", which reads as "the element is absent" and sends people
debugging the app rather than their selector. `doctor` closes with an rn-expo
pointer and `list_devices` carries one, since both are near-universal session
openers; `wait` and `press_key` now name `run_sequence`, which the reporter only
discovered after the session despite it fitting their exact problem.

**Changed: two more versions stopped being typed by hand.** `scripts/docsync`
now writes `VERSION` into both plugin manifests, which nothing in the release
gate looks at and which would otherwise have stayed on whatever release first
wrote them. It also fails when a guide resource has no plugin skill wrapping it
— the drift that nearly shipped six guides with five skills.

Verified live on `emulator-5556` (API 37) over real stdio JSON-RPC:
`instructions` returned from `initialize`; `render_stats` against two packages,
including the `reset` path; `app_state` returning a `stale_verdict` where it
previously returned silence; an ASCII-hyphen `"Mobile, Wi-Fi, hotspot"`
exact-matching and tapping Settings' U+2011 `Wi‑Fi` label; the new miss error;
`resources/read` on the new guide; and the host-side dev-server resolution
against a real listener on 8081. **Not** verified: the full device-side Metro
identification, which needs an installed Expo dev build — no third-party package
was available on the test emulator. Its parsers are unit-tested and the host
half was exercised live; flagged in BACKLOG.md as unverified rather than done.

## v0.22.2 — Installable as a container

**Added: an OCI image, published to `ghcr.io` on every release.** The MCP
registry lists it as an install path, so a client can pull
`ghcr.io/iksnerd/adb-mcp` instead of building from source or fetching a binary.
The image carries the `io.modelcontextprotocol.server.name` label the registry
checks to prove ownership, and is built for `linux/amd64` and `linux/arm64` by
cross-compiling rather than emulating.

**Changed: `VERSION` is now the only place a version is typed by hand.**
`scripts/docsync` propagates it into `cmd/adb-mcp/main.go` and `server.json`,
including the tag on the OCI package, alongside the tool and guide counts. The
release gate still verifies each of them against the git tag independently.

## v0.22.1 — Gradle actually works out of the box

**Fixed: every Gradle tool failed with "SDK location not found" unless the
project had a hand-written `local.properties`.** The server resolves the SDK
itself — env vars first, then the conventional install path — but only ever
prepended its tool directories to `PATH`. The Android Gradle plugin does its own
lookup and knows nothing about that fallback, so Gradle was left to find an SDK
nobody had told it about. `ANDROID_HOME` is now exported to the subprocess when
the caller hasn't set it and the resolved root really is an SDK. An explicit
`ANDROID_HOME`/`ANDROID_SDK_ROOT` is never overridden.

**`--sdk /path/to/sdk`** for when the MCP client launches the server without
those variables set and its config has nowhere convenient to add them.

**`doctor` checks the host build toolchain, not just the device side.** It now
reports the JDK (Gradle needs one; without it Gradle fails with a startup error
that never mentions Java) and whether a system `gradle` is on PATH (needed only
so `scaffold_android_project` can generate a wrapper, so it's a warning rather
than a failure). It also flags an SDK path with no `platform-tools/` in it
instead of printing the guessed path as though it were fine and letting Gradle
fail later — the first release of that check was itself broken, reporting every
working SDK as "not an SDK install" because it tested a directory with a helper
that only matches files.

**`scaffold_android_project` generates the Gradle wrapper.** It previously left
a project no tool here could build — every Gradle tool drives `./gradlew` — and
told you to run `gradle wrapper` yourself. It now does that when a system
`gradle` is on PATH, and says so plainly when there isn't one. Together with the
fix above, scaffold → `gradle_build` now produces an APK with no manual steps
and nothing set in the environment.

**Fixed: coverage reporting missed the more common Android setup entirely.**
`get_coverage_report`/`get_file_coverage` only looked under
`build/reports/jacoco/`, which is where a hand-written `JacocoReport` task
writes. AGP's own `createDebugUnitTestCoverageReport` — the task you get from
`enableUnitTestCoverage = true`, with no `jacoco` plugin block anywhere —
writes the same JaCoCo XML to `build/reports/coverage/` instead. Pointing the
tool at that task ran the build successfully and then reported "no JaCoCo XML
report found… does this project apply the jacoco Gradle plugin", which is both
wrong and unactionable. Both locations are now read, and a module that has both
still contributes only its newest report so the same classes aren't counted
twice.

**`android://guide/build-and-test` — a fifth guide resource, for the Gradle
half of the server.** The four existing guides are all about driving a device;
the eleven Gradle tools had no guide at all. It covers mapping a multi-module
build before guessing a task name (the root project usually has no variants of
its own), variant selection, JVM vs on-device tests, and using coverage as a
funnel — worst-covered package, then the exact missed lines in a file, then the
test. Tool descriptions gained the same hard-won details: that
`jacocoTestReport` is not a task Android gives you and what to reach for when
it's absent, and that `test` runs *every* variant's unit tests unless you ask
for one.

## v0.22.0 — JaCoCo coverage reporting and session defaults

**`get_coverage_report`/`get_file_coverage` surface JVM unit-test coverage.**
`run_unit_tests` ran the tests but threw the coverage data away. These run the
JaCoCo report task (default `jacocoTestReport`, which runs the unit tests
first) and parse its XML: overall line/branch/method/class percentages plus a
per-package breakdown, worst-covered package first, and — scoped to one file —
collapsed missed/partial line ranges (`12-15,22`) with per-method detail.
`file` matches by suffix, so `Foo.kt` and `com/example/Foo.kt` both work; an
ambiguous bare name returns every match, and a miss lists the files that do
have coverage data. A multi-module build merges every module's report into one
set of totals rather than reporting whichever module Gradle wrote last, and
names the files it merged. Both need the project to already apply the jacoco
plugin with XML reporting on; without it the error says so. Scoped to JVM unit
tests — instrumented (on-device) coverage lives in AGP's `.ec` format and needs
execution data merged with class files, which is far more AGP-version-dependent,
so it was deliberately left out.

**`session_set_defaults`/`session_show_defaults`/`session_clear_defaults` pin
`project_dir` and `serial` for the rest of the session.** A multi-module or
multi-flavor project meant repeating `project_dir` on every Gradle call, and a
multi-device session meant repeating `serial` on every device call; pin either
once and later calls can omit it. Explicit arguments always win, and `serial`
resolution still falls back to the single-attached-device default. Pinning a
default *task*/variant was left out on purpose: "task" means something
different per tool (build target vs. test target vs. list-scope), and inferring
an AGP task name from a variant string risked silently running the wrong one.

**Fixed: `scaffold_android_project` generated a project that wouldn't compile.**
Found while verifying the coverage work. The generated Activity extends
`androidx.activity.ComponentActivity` but nothing declared the
`androidx.activity` dependency, so `compileDebugKotlin` failed on an
unresolved reference; and with no `compileOptions`/`kotlinOptions`, javac's
implicit 1.8 target collided with kotlinc's implicit 17 on any machine running
JDK 17 ("Inconsistent JVM-target compatibility"). The scaffold now declares
`activity-ktx` and pins both to 17 — a freshly scaffolded, unmodified project
builds an APK.

## v0.21.1 — concurrent device probes, and a `describe_ui`/`dumpsys` bug fix

**`doctor`, `app_state`, and `describe_ui` fan out their independent adb
probes concurrently instead of one after another.** Each already made
several adb shell-outs that didn't depend on each other's output — `doctor`'s
adb-version/AVD-list/device-list checks (plus one per-device accessibility
bridge probe), `app_state`'s foreground-activity/process-uptime/logcat reads,
`describe_ui`'s hierarchy-settle read and its focused-window probe. These now
run in parallel via a new shared primitive, `internal/concurrent`
(`RunAll`/`RunIndexed`), rather than every call site hand-rolling its own
`sync.WaitGroup`. `adb-mcp update` and `bridge install` got the same
treatment for their asset+checksum downloads. Verified live against a real
emulator (before/after timing, output unchanged) and covered by tests that
prove the fan-out is genuinely concurrent (elapsed time bounded, not
summed) and preserves result ordering — CI now runs the whole suite with
`-race` to keep it that way.

**Fixed: `describe_ui`'s reported focused window (`TopWindow`) came back
empty on some Android versions.** It read `dumpsys window windows`, whose
per-window detail dump doesn't carry an `mCurrentFocus=`/`mFocusedWindow=`
line on newer emulator images — found while live-verifying the change above.
Switched to plain `dumpsys window`, which `hasSecureWindow` was already
using correctly for the same reason.

## v0.21.0 — EXPERIMENTAL accessibility-click bridge for native views

**`tap_on_text`/`tap_element` gain `via_accessibility` — a real accessibility
click for views a coordinate tap can't reach.** `adb shell input tap` is a
raw touch-injection event; some native views (Compose/RN `NativeTabs` bars,
some overlays) only respond to a genuine
`AccessibilityNodeInfo.performAction(ACTION_CLICK)`, which is how Maestro's
`tapOn` and TalkBack both work. There is no adb-shell-only way to do this
(no `uiautomator` action subcommand, no `cmd accessibility` action verb, raw
`service call accessibility` binder calls are too fragile to maintain across
Android versions), so this ships a small companion app — a single plain
`AccessibilityService` (repo-root `bridge/`, not part of the Go module; see
[bridge/README.md](../bridge/README.md)), far lighter than Maestro's
two-APK `am instrument` gRPC server. One-time setup per device:
`adb-mcp bridge install` downloads, installs, and enables it; `doctor` now
reports its install/enable status per attached device. Verified live
end-to-end (built binary, real MCP stdio calls, text and resource_id
matching, no-match handling) on `emulator-5556`. **EXPERIMENTAL**: this
proves the mechanism works, not the specific "coordinate tap no-ops,
accessibility click succeeds" differential from the original field report
— that needs the reporter's actual `NativeTabs`
app, which wasn't available for this pass. Closes the round-6 BACKLOG item
open since v0.14.0.

## v0.20.1 — narrower Gradle args schemas

**`list_gradle_projects`/`list_gradle_variants` no longer advertise `json`/
`args` params they ignore.** Both previously bound to the shared
`gradleArgs` struct written for `gradle_build`/`run_unit_tests`/
`run_instrumented_tests`, so their MCP schema listed a `json` and `args`
field neither handler read or forwarded — noise for a model reading the
tool schema and expecting those params to do something. Each now has its
own narrow struct (`list_gradle_projects`: `project_dir` only;
`list_gradle_variants`: `project_dir` + `task`). No behavior change to the
other four tools still on `gradleArgs`. Contributed by @Ani07-05, fixes #2.

## v0.20.0 — renamed to adb-mcp, Gradle property redaction, module-scoped Gradle listing

**Project renamed `adb_mcp` → `adb-mcp`, including the Go module path.**
The CLI binary, `cmd/adb-mcp`, and every tool description already used the
hyphenated form; the module path and GitHub URLs were the odd ones out. The
GitHub repo itself is now `iksnerd/adb-mcp` (the old `adb_mcp` URL
redirects). **If you `go install`ed a previous version, re-run install with
the new path** — `go install github.com/iksnerd/adb-mcp/cmd/adb-mcp@latest` —
since a module's declared path must match the path it's fetched under, and
`v0.19.0` was tagged under the old name.

**`gradle_project_properties` redacts secret-shaped values by default.**
Gradle's stock `properties` task dumps a module's entire effective property
set, which routinely includes credentials injected via
`~/.gradle/gradle.properties` or env for private Maven repo auth —
indistinguishable in the raw output from harmless entries like
`compileSdkVersion`. Property values whose key matches
password/token/key/credential (case-insensitive) are now masked before the
tool returns them. From a field report.

**`list_gradle_variants` / `list_gradle_tasks` can now scope to a
submodule.** Both previously always ran against the Gradle root —
`list_gradle_tasks` silently ignored its own `task` parameter — so a
multi-module build where only a submodule applied the Android plugin got
"No build variants found" even though the submodule plainly had them. Both
now honor `task="<module>:tasks"` the same way `gradle_build`'s `task=`
already does.

**`wait_for_text`'s timeout message now points at the viewport caveat.**
Android's accessibility tree only covers the current viewport (see
`v0.19.0`'s `scroll` option below), but the timeout error still read as
unconditional absence. It now says so and suggests `scroll=true` when the
call didn't already use it.

## v0.19.0 — logcat redaction, dev-client scheme hints, describe_ui occlusion check, wait_for_text scroll

**`logcat` / `start_logcat_capture` / `stop_logcat_capture` get `redact:true`.**
Logcat output routinely gets copied into transcripts and bug reports, and
payment/auth SDKs log tokens, passwords, and API keys in plain text. Passing
`redact: true` masks common secret-shaped values (`token`, `password`,
`authorization`, `api_key`, `private_key`, `encryption_key`, and
`Authorization:`-style headers) before the lines leave the MCP response. Off
by default — opt in when driving a build that logs credentials.

**`launch_dev_client` reports registered URL schemes on failure.** A wrong
`scheme` argument previously just failed with `OpenURL`'s raw error or the
generic Metro-unreachable message, leaving the actual fix ("what scheme does
this app register?") as a manual `dumpsys` dig. Both failure paths now query
`dumpsys package` for the app's declared URL scheme(s) and fold them into the
error text when found.

**`describe_ui` gets an optional `package` ownership check.** The header
already named the focused `top window`; passing `package` now compares it
against the caller's expected package and adds an explicit warning line when
they don't match, instead of leaving a silent wrong-app read to be noticed by
eye.

**`wait_for_text` gets opt-in `scroll`.** Android's accessibility tree only
covers the current viewport, so waiting on text below the fold inside a
`ScrollView` could time out even though the text would appear on scroll. With
`scroll: true`, each poll also swipes upward through the screen to surface
off-screen rows. Default stays off, matching existing polling semantics.

## v0.18.0 — app_state foreground/staleness + scaffold_android_project + gradle_project_properties

Round 9 field feedback (2026-08-07 — a
timing-sensitive app-exit/reopen bug), plus the remaining XcodeBuildMCP parity
gaps. Every change here went through an independent code review before
shipping; six real bugs it found (three correctness, one injection risk, one
race, one dead-code no-op) were fixed and each has a regression test — see
below.

**`app_state` gets `foreground`/`top_activity`.** `running: true` was equally
true for a backgrounded process, so it couldn't answer the actual pass/fail
question behind a foreground/background bug ("is the app on screen, or did it
fall back to the launcher"). Now parses `dumpsys activity activities` for the
authoritative `topResumedActivity=` line (falling back to a per-stack
`mResumedActivity:` line on older Android versions that don't print it).

**`app_state` gets a Metro-staleness signal.** A live Metro connection doesn't
mean the running JS is current — Metro's file watcher misses `git stash`/`git
checkout` file replacement, so `bundle_source: metro` can be quietly stale and
produce confidently wrong conclusions. Pass `source_path` to compare the
newest host source mtime against the latest Metro/HMR marker timestamp; the
response gains `bundle_stale`, `source_mtime`, and `last_hmr_update`.

**`run_sequence` gets `assert_foreground` and per-step `elapsed_ms`.** A
timing-sensitive repro (a ~1-2s reproduction window) couldn't live entirely in
one sequence call without a foreground check, or report whether a slow run
blew the window instead of silently passing. Both now available as sequence
steps/fields.

**`launch_dev_client` detects the Metro-unreachable error screen.** Expo's dev
launcher returns success from `am start` even when it lands on
`DevLauncherErrorActivity` (Metro unreachable). The tool now checks the
settled foreground activity after launch and surfaces the on-screen error
text instead of a false "launched" report.

**New — `gradle_project_properties`** and **`scaffold_android_project`**
(the remaining XcodeBuildMCP parity gaps). The former dumps a module's
evaluated Gradle properties (namespace, SDK settings, build dir) via its
`:properties` task; the latter creates a minimal Kotlin Android project
(Gradle Kotlin DSL, manifest, launcher Activity, resources) in a new empty
directory — run `gradle wrapper` there before `gradle_build`.

**New — `prefer_pin`.** Best-effort nudge of a standard BiometricPrompt toward
its PIN/password fallback (an explicit system button, or BACK as the generic
path) — apps can suppress or rename the fallback, so confirm the result with
`describe_ui`.

**Fix — `describe_ui`'s `auto` filter now actually collapses single-child
wrapper chains.** The chain-collapse rule added for this (round 4) required
an empty resource id to fire, which made it redundant with the existing
fallback return — it never changed output. It no longer requires an empty
resource id, so label-less, non-clickable single-child wrappers collapse even
when they carry a resource id (Material's nested `navigation_bar_item_*`
containers, the original complaint).

**Code health.** Deduped the "is this package installed?" check
(`isPackageInstalled`, shared by `GetAppStateWithSource` and `GetAppDetails`)
and unified the logcat-capture/screen-recording session bookkeeping into one
generic `sessionRegistry[T]` in `internal/adb/capture.go`, replacing two
near-identical `map[string]*T` + mutex pairs.

**Bugs found and fixed during review, before any of this shipped:**
- `app_state`'s Metro-staleness check compared against the *oldest* HMR
  marker in the logcat window instead of the latest (logcat is chronological)
  — would have false-positived `bundle_stale` on a freshly-updated bundle.
- `scaffold_android_project`'s project name was interpolated unescaped into
  generated Kotlin build scripts that Gradle executes — a crafted name was a
  code-injection path. Names are now validated against a safe charset.
- A name whose first word started with a digit produced an invalid Kotlin
  class identifier (`123Activity`); now prefixed (`App123Activity`).
- `parseResumedActivity` preferred whichever of `topResumedActivity=`/
  `mResumedActivity:` appeared first in the raw dump, which could pick the
  wrong app's activity on split-screen/multi-display devices; now always
  prefers the authoritative global line.
- `launch_dev_client` checked the foreground activity immediately after
  firing the launch intent, racing the activity transition; now polls via a
  new `SettledResumedActivity` (mirrors the existing `describeSettled`
  settle-and-compare pattern) instead of a single immediate read.

## v0.17.1 — app_state bundle detection: live-socket fallback

Field report (2026-08-05): on modern Expo/RN builds, `app_state`'s
Metro-vs-embedded verdict relied on logcat markers (`HMRClient`/`Fast
Refresh`/`DevServerHelper`) that some current dev clients don't emit, leaving
the bundle source `unknown` even when the app was live-connected to Metro.

**Fix — a second, independent signal.** When logcat gives no verdict,
`app_state` now reads the app process' `/proc/<pid>/net/tcp[6]` for an
established connection to a conventional Metro/Expo dev-server port (8081,
8082, 19000–19002) and reports `metro` from that instead. The response gains
`bundle_signals` (`logcat` and/or `live_socket`) showing which evidence the
verdict is based on. Logcat stays the primary signal — a live socket proves a
dev-server connection but not that the app is React Native — so the fallback
only fires when logcat is inconclusive. Unit-tested against real
`/proc/net/tcp` line formats.

Also closed out several open TODO/BACKLOG items to reflect current state: the
Maestro integration question is decided (defer — `run_sequence` covers batching),
batch-tap is folded into `run_sequence`, and the accessibility-action-tap and
Expo-dev-client-verification items are reframed as known open gaps rather than
untouched backlog.

## v0.17.0 — screenshot decodes once + set_battery on real devices + list_gradle_projects

A performance fix and two backlog items.

**Perf — `screenshot` decodes the PNG once, not twice.** `CaptureScreen` decoded
each frame in `isMostlyBlack` and *again* in `downscalePNG` (and re-decoded on
every black-retry). Measured: **~85 ms + 18 MB per `png.Decode`** of a 2076×2152
frame. It now decodes once into an `image.Image` and shares it between the
black-check and the downscale — roughly halving the CPU/allocs of the
most-called tool (screenshot runs after every action in the driving loop). The
byte-in wrappers are kept for the tested undecodable-input path; verified live
that full-res and downscaled captures still decode correctly.

**`set_battery` works on physical devices** (closes the enhancement backlog).
The emulator path (`adb emu power`) is unchanged; a physical device now forces
the values through the framework (`dumpsys battery set level/ac`). Those persist
until you clear them, so a new `reset` option restores automatic reporting
(`dumpsys battery reset`) on either. Verified live that `set`/`reset` round-trip.

**New — `list_gradle_projects`** (XcodeBuildMCP parity — deeper project
discovery). Runs `gradlew projects` and returns the module paths of a
multi-module build (`:app`, `:core`, `:feature:login`) so you can point
`gradle_build`/`list_gradle_variants` at the right module or address a task with
`:module:task`. Complements `list_gradle_variants` (which lists a module's build
variants). Parser unit-tested against the standard `gradlew projects` tree.

## v0.16.0 — foldable screenshot fix + app_state + has_biometric_enrolled + run_sequence

Four field-feedback items, each reproduced and verified on a live emulator
(`emulator-5554`, including a `Pixel_10_Pro_Fold` AVD for the foldable case).

**Fix — `screenshot` on multi-display foldables.** On a device with more than one
physical display, `screencap -p` (no `-d`) prints a `[Warning] Multiple displays
were found …` line to **stdout ahead of the PNG**, shifting the header ~250–350
bytes so nothing can decode it — the capture came back as `0x0` / "dimensions
could not be read", indistinguishable from a blank or FLAG_SECURE frame. On a
foldable the tool was effectively 100% unusable. Fix: strip any leading bytes
before the PNG signature (`\x89PNG`) from every screencap — robust and
display-agnostic (harmless on single-display, where the signature is already at
offset 0). Also added an optional `display` param (`"inner"`/`"primary"`,
`"cover"`/`"outer"`, an HWC index, or a raw physical id) to grab a specific
panel. Note: `screencap -d` keys off the **physical** display id from
`dumpsys SurfaceFlinger --display-id`, *not* the logical id `0`/`1` (passing the
logical id makes screencap fail outright) — `ResolveDisplay` handles the
mapping. (From a field report.)

**New — `app_state`.** The most-requested gap: no way to tell a Metro-connected
dev process from one silently running its **embedded** bundle (which ignores
every JS edit), or to notice two live processes for one package (taps and log
reads hitting different pids). Reports installed?/running? + pid(s), main-process
uptime, first-install/last-update times, and a Metro-vs-embedded **bundle
source** heuristic over the app's recent logcat (HMRClient / Fast Refresh /
DevServer markers), with the evidence line it keyed on. Run it first when JS
edits seem to have no effect. (From a field report.)

**New — `has_biometric_enrolled`.** Reports whether any fingerprint is enrolled
(and how many) from `dumpsys fingerprint`. Check it before a biometric flow:
with nothing enrolled, `fingerprint_touch` can never satisfy a BiometricPrompt —
it just sits on "Touch the sensor". Design settled by earlier live probing
(round 7): the framework exposes only an enrolled **count**, never the finger id,
and a wrong `fingerprint_touch` id trips a HAL lockout — so this is a count
probe, not runtime id-discovery. Verified live: an empty AVD reports 0, and 1
after enrolling one fingerprint. (From a field report, reframed.)

**New — `run_sequence`** (resolves the round-4 DECISION). Runs several steps in
one call — `sleep`, `tap`, `tap_text`, `tap_element`, `key`, `text`, `swipe`,
`launch`, `stop`, `wait_text`, `describe_ui` — with `if_present`/`if_absent`
guards (the conditional-cancel idiom) and per-step `optional`. The point isn't
just fewer round-trips: for flows gated on native timing (a background-token
clear, a biometric prompt that auto-fires on resume) a per-step agent round-trip
perturbs the very timer being tested, so batching is the only faithful way to
reproduce them. Returns a per-step result (ok/skipped/error) plus the final
hierarchy; a non-optional step error stops the rest. Verified live end-to-end
(`home → launch → wait_text → guarded steps → describe_ui`). The larger Maestro
integration stays a separate open decision. (From a field report and its
addendum.)

**Docs & guides.** `driving` gains the foldable-capture note, an "edits not
showing up → check `app_state` for the embedded-bundle trap" gotcha, and a
`run_sequence` note for native-timer flows;
`pin-and-lock` leads the biometric section with `has_biometric_enrolled`; the
`fingerprint_touch` / `adb_reverse` / `reload_app` tool descriptions cross-link
the new tools.

## v0.15.0 — stay_awake + wakeup/sleep keys + enter_pin retry

Shipped from a live driving session on an Android 17 AVD — every item was
reproduced on the device first.

**New — `stay_awake`.** Keep the display from dozing during a driving session
(`svc power stayon true`). Fixes the case where `screenshot` keeps coming back
black with `screen_off:true` because a doze-happy emulator sleeps between steps —
`describe_ui` sees through it, but any screenshot/coordinate flow needs the screen
on. `enabled:false` restores the normal timeout.

**New — `wakeup` / `sleep` key names.** `press_key` gained `wakeup` (keycode 224,
turn the screen ON without toggling) and `sleep` (223). `power` toggles and can
sleep an already-awake screen; `wakeup` is the unambiguous "turn it on."

**Fix — `enter_pin` retries the hierarchy read.** The keyguard (system
lock-screen) PIN bouncer's digit buttons intermittently drop out of a
uiautomator dump — consecutive dumps of the same pad can disagree on whether a
key is present. `enter_pin` did a single settled read, and when it landed on an
empty moment it failed with a misleading *"the pad may be custom-drawn (RN/Skia)
and invisible"*. It now retries the read until the requested digits resolve
before giving up, and the error names the flaky-dump / covering-window cases too,
not just the canvas-pad one.

**Guides refreshed** (drift from v0.13–v0.14): `driving` now points at
`wakeup`/`stay_awake` for a black/sleeping frame; `getting-started` uses
`launch_dev_client` for RN/Expo dev builds; `pin-and-lock` notes the bouncer
dump-flicker and warns that a wrong `finger_id` counts toward the biometric HAL
lockout (so don't blind-sweep ids).

## v0.14.0 — list_gradle_variants + tap hit-test

**New — `list_gradle_variants`.** The Android analogue of XcodeBuildMCP's "list
schemes": parses the `assemble<Variant>` tasks out of `gradlew tasks` and returns
the buildable build variants (e.g. `freeDebug`, `paidRelease`). Each maps to an
`assemble<Variant>` / `install<Variant>` task, so the name feeds straight into
`gradle_build`/`build_and_run`'s `task=` arg to disambiguate a multi-flavor
project. Test-only APK tasks (`androidTest`/`unitTest`) are excluded. Closes the
"deeper project discovery" parity gap's variant half. Pure parsing, unit-tested.

**New — `tap` hit-test (`identify`).** From field feedback: a coordinate `tap` on a native `NativeTabs` bar returned success but
navigated nowhere, and nothing distinguished "the tap missed" from "it landed
but did nothing." `tap` now takes `identify: true`, which reports which element
the coordinate lands in — or that it hit a **non-clickable wrapper** or **no
reported element at all** (an unseen overlay). Pairs with the existing
`verify_change` (did the UI change?) to tell the failure modes apart. The `tap`
description now also notes that some native surfaces (Compose/RN NativeTabs)
don't respond to coordinate taps — use `tap_on_text`/`tap_element` there.

Still open: the underlying accessibility-`ACTION_CLICK` tap path (what Maestro's
`tapOn` uses to reach those native views) needs a live-emulator pass before
shipping — logged in BACKLOG.

## v0.13.0 — cellular / sensors console controls + Expo dev-client launch

**New — more Extended Controls (emulator console).** Two tools extend the
`adb emu` console surface started in v0.12.0; both emulator-only:

- **`cellular`** — shape the emulated radio: `data`/`voice` registration state
  (unregistered/home/roaming/searching/denied/off/on), `signal` strength (0-4),
  and mobile-data `network_speed`/`network_delay` (named profiles like `lte`/
  `edge`, or raw `<up>:<down>` kbps / `<min>:<max>` ms). Test offline, roaming,
  weak-signal, and slow-network behaviour deterministically. Every field is
  optional; set at least one.
- **`set_sensor`** — set a hardware sensor value (`adb emu sensor set`): pass
  `x`/`y`/`z` for a multi-axis sensor (acceleration, gyroscope, magnetic-field,
  orientation) or just `x` for a single-value one (light, proximity, temperature,
  pressure, humidity). Drives shake/tilt/rotation and ambient-light/proximity
  handlers.

**New — `launch_dev_client`.** Launch an Expo dev build straight at a Metro dev
server, skipping the Dev Launcher's server-picker screen. Builds the
`<scheme>://expo-development-client/?url=http://host:port` deep link (from the
app's `scheme`; host/port default to `localhost:8081`) and opens it via
ACTION_VIEW. Closes the field-feedback gap where `open_url` with an `exp://` URL
was the stopgap. Run `adb_reverse tcp:8081` first, or the dev client falls back
to its embedded bundle.

Still open: `biometric_auth` (enrolled-id discovery) needs a live-emulator pass
to verify the `dumpsys fingerprint` format before shipping — see BACKLOG.

## v0.12.0 — Extended Controls tools + adb.Client refactor

**New — Extended Controls (emulator console).** Six tools drive the emulator's
Extended Controls panel, which lives in the emulator process's own window and is
invisible to `describe_ui`/`tap`. All route through the `adb emu` console bridge
(the same one `fingerprint_touch`/`set_location` already used) and are
emulator-only:

- **`send_sms`** — deliver an incoming SMS (`from`, `text`): the standard way to
  drive OTP / 2FA flows without a second phone.
- **`phone_call`** — ring or transition an emulated voice call
  (`action`: call/accept/cancel/busy/hold).
- **`set_battery`** — set battery `level` (0-100) and/or `charging` state, for
  low-battery and charging-only UI.
- **`rotate_screen`** — rotate the emulator to its next orientation.
- **`avd_snapshot`** — `save`/`load`/`delete`/`list` AVD snapshots: reset to a
  known state faster than a cold `wipe_data` boot.
- **`finger_remove`** — lift the simulated finger off the sensor (complement to
  `fingerprint_touch`).

**Architecture — `adb.Client` + package split (internal, no behavior change).**
`internal/android` became four inward-pointing packages: `internal/sdk` (SDK
paths/env), `internal/uiauto` (the `Element` model + pure parsing),
`internal/adb` (an `adb.Client` whose methods are the device commands over an
injectable `Runner`), and `internal/gradle` (build/APKs/test reports).
`internal/tools` stays the thin MCP layer. The `Runner` seam means command
builders are now unit-tested by asserting exact adb argv with **no device**.

**Fixes — `tap_element` / `build_and_run`** (from a review of the v0.11 additions):

- `build_and_run` selected the installed APK lexicographically, so a stale
  `androidTest` or wrong-variant APK could be installed and launched. It now
  picks the newest-by-mtime non-test APK, and `FindAPKs` prunes
  `node_modules`/dot-dirs from its walk.
- `tap_element` searched an auto-filtered snapshot, which drops the unlabeled
  id-carrying wrapper nodes it exists to find; it now searches `filter=all`.
- An empty/whitespace `text`/`resource_id` no longer substring-matches (and taps)
  an arbitrary element.
- `install_app`/`build_and_run` now error on an adb `Failure [...]` printed with
  a zero exit code (older platform-tools), instead of reporting a phantom success.
- Both tap tools gained `verify_change`.

## v0.11.2 — biometric-loop fixes + doctor version reporting

Round-5 field feedback.

- **`enter_pin` blind-tap guard** — with `grid`/`coords` it happily tapped
  into a focused BiometricPrompt (no pad on screen). It now refuses when a
  biometric window has focus and says how to proceed (`fingerprint_touch`, or
  cancel to fall back to the PIN pad).
- **`doctor` leads with the serving binary's version** + an `adb-mcp update`
  pointer — a reporter concluded shipped params had "regressed" when their
  install was simply stale; now one call answers "is this install current?".
- **Fingerprint id troubleshooting** — `emu finger touch` reports OK even for
  an id that matches nothing enrolled. The `fingerprint_touch` description and
  `android://guide/pin-and-lock` now cover: re-enrollments increment the id
  (try 2..5), double-touch timing, and deterministic re-enrollment at session
  start.

## v0.11.1 — guides & descriptions caught up with v0.10–v0.11 reality

Doc-drift audit after the v0.11.0 visibility round; no behavior changes.

- **`android://guide/crash-triage` rewritten** — it still taught the pre-v0.10
  substring-only workflow. Now: `last_crash` first for crashes; isolate before
  reading (`since` window, `clear_logcat` → act → read, or the capture flow);
  filter by the right axis (`tags`/`priority`/substring); and "an empty result
  is only meaningful if you isolated".
- **`android://guide/getting-started`** — new "RN/Expo dev build? `adb_reverse`
  8081 first" section covering the silent embedded-bundle fallback.
- **`android://guide/driving`** — loop-economy note: `compact`/`query` for
  cheap re-observes, `verify_change` instead of a full re-observe,
  `wait` for elapsed-time conditions.
- **`enter_pin` description** — pad visibility is pad-specific: check
  `describe_ui` first; only canvas-drawn pads need `grid`/`coords`.
- **`reload_app` description** — states the `adb_reverse` prerequisite so a
  "successful" reload doesn't land back on the embedded bundle.

## v0.11.0 — visibility round: occlusion, trustworthy absence, biometrics, self-update

Driven by field-feedback rounds 3–4 (2026-07-17). Theme: the
tools reported what they *did* well and what they *couldn't see* poorly —
occluded windows, filtered nodes, no-op actions, rotated buffers all looked
identical to "nothing there". 49 → 53 tools.

- **`describe_ui` tells you what you're looking at.** The response header now
  states the focused **top window** (a systemui biometric prompt / permission
  dialog gets an explicit "the app underneath is occluded" warning) and how
  many nodes the filter hid. New params: `filter` (`auto`/`clickable`/`all` —
  `all` returns every bounded node, so absence finally *proves* an element
  isn't in the hierarchy), `query` (cheap "is X on screen?"), and `compact`
  (one line per element, ~10x fewer tokens). The `auto` filter also drops
  label-less wrappers whose bounds equal their parent's (Material's 5-deep
  `navigation_bar_item_*` chains), and the tool description no longer
  overpromises what is filtered.
- **`fingerprint_touch`** (new tool) — simulate a fingerprint touch on an
  emulator (`adb emu finger touch`), so agents can drive the real biometric
  unlock path (and enrollment) instead of cancelling into the PIN fallback
  every run. Enrollment workflow documented in `android://guide/pin-and-lock`.
- **`press_key`/`tap` `verify_change`** — opt-in `ui_changed: true/false`
  (hierarchy fingerprint before/after), so a key press silently consumed by an
  overlay no longer looks identical to one that worked.
- **`wait`** (new tool) — plain sleep for time-based conditions (backgrounding
  an app past a native auth timer) that `wait_for_text` can't express. Field
  report: this single gap pushed entire sessions into raw bash.
- **`logcat` `since`** — time-window dumps ("2m", "90s", device clock via
  `logcat -t '<time>'`), the right axis for "the user just hit an error";
  **`clear_logcat`** (new tool) — clear → act → read isolates what one action
  logged, killing the rotated-buffer false negative.
- **`adb_reverse`** (new tool) — device→host port forwarding; without
  `tcp:8081` an RN/Expo dev client silently falls back to its embedded bundle
  and ignores every edit (cost a reporter most of a session).
- **`adb-mcp update`** (new subcommand, plus `version`) — self-update from
  GitHub releases: resolves the latest tag, downloads the right OS/arch
  archive, verifies its SHA-256 against `checksums.txt`, and atomically
  replaces the running binary (old binary kept aside until the swap lands).
  Stdlib only; verified live 0.1.0 → 0.10.1. Pure parts unit-tested.
- **Guides corrected from the field:** PIN-pad visibility is pad-specific
  (native Kotlin pads ARE fully in the hierarchy — match by label; only
  canvas-drawn RN/Skia pads need `grid`/`coords`); system-window occlusion and
  the KEYCODE_HOME cold-start-instead-of-background trap added to
  `android://guide/driving`; biometrics-on-emulator section added to
  `android://guide/pin-and-lock`.

## v0.10.0 — last_crash, bounded capture, clearer launch_app

Clears the rest of the actionable field feedback.

- **`last_crash`** (new tool) — returns the most recent app crash from the
  system DropBox (`dumpsys dropbox --print`, JVM/RN and native), full header +
  stack in one call, optionally filtered to a package. Keeps the whole fatal
  together even after it's rotated out of the logcat ring buffer. DropBox
  parsing is pure/unit-tested; live-verified against a real recorded crash.
- **`stop_logcat_capture` output is bounded by default** — capped to the last
  500 lines (override with `tail`), so a long capture stops blowing the token
  budget and force-spilling to a file.
- **`launch_app` gives a clear failure** — a missing/uninstalled package or
  no-launcher-activity now returns a plain error instead of a raw `monkey`
  arg-dump, and on success echoes the resolved component.
- **`logcat` buffer-rotation hint** — an empty one-shot dump now points at
  `start_logcat_capture`/`stop_logcat_capture` or `last_crash` for a fatal that
  already scrolled off.
- **Driving guide** documents the `screenshot`/`describe_ui` state-skew during
  transitions and the black-screenshot → `describe_ui` fallback.

## v0.9.0 — screenshot black-frame detection & diagnosis

From field feedback: `screenshot` returned a bare black PNG in two
different situations with no hint why, causing repeated misdiagnosis.

- **`screenshot` now detects an all-black frame and says why.** It retries an
  all-black grab a couple of times (screencap intermittently returns black for
  a perfectly normal screen — the reported reliability bug), and if it stays
  black, diagnoses the likely cause: a `FLAG_SECURE` window (e.g. a native PIN
  pad, which the OS blanks to black) or a sleeping display. The result carries
  a compact status (`{all_black, secure_window, screen_off, attempts}`) and
  points the caller at `describe_ui`, which works even when a screenshot is
  blanked. Live-verified: normal screens aren't flagged; a screen-off frame is
  detected and labelled. Black detection (`isMostlyBlack`) is pure/unit-tested;
  the secure-window/screen-off probes are best-effort `dumpsys` reads.

## v0.8.0 — reload_app, open_dev_menu, richer log filtering

From real field feedback on two long real-world Expo dev-client debugging
sessions — the two items flagged as costing the most back-and-forth.

- **`reload_app`** — best-effort Metro/JS reload via the classic React Native
  `<package>.RELOAD_APP_ACTION` broadcast. Live-verified against a real Expo
  dev client (`com.example.devclient`): the broadcast triggered an actual
  reload attempt (it surfaced Metro's "couldn't load script" error, since
  Metro wasn't running in the test — confirming the receiver fired). Not
  guaranteed on newer bridgeless-mode RN architectures that don't register
  the receiver; falls back to `open_dev_menu`.
- **`open_dev_menu`** — opens the RN dev menu via `KEYCODE_MENU`, for driving
  Reload/Debug JS Remotely/etc. by hand (`tap_on_text`/`describe_ui`) when
  `reload_app`'s broadcast doesn't apply.
- **Richer log filtering** — `logcat` and `stop_logcat_capture` gained
  `priority` (V/D/I/W/E/F, keeps that level and more severe) and `tags`
  (case-insensitive, OR'd) filters alongside the existing substring filter,
  cutting down on the 89k–327k-char buffer spills the field feedback
  reported. Shared, unit-tested filtering logic (`LogFilter`) now backs both
  tools.

## v0.7.0 — richer status bar, deeper test-report insight, key-combo presets

- **`set_status_bar` — richer demo controls.** Added `network_type`
  (wifi/mobile/none) with `mobile_level`, `data_type` (lte/4g/5g/...), and
  `carrier` for mobile, plus `notifications_visible`/`notification_icon`.
  The `notification_icon` broadcast is best-effort — an obscure,
  version-dependent SystemUI internal that may silently no-op on some SDK
  images; the network/carrier/data-type controls are well-established demo
  mode commands and are the primary value here.
- **Deeper test-report insight.** `run_unit_tests`/`run_instrumented_tests`
  now report per-suite timing and full failure stack traces (previously only
  the first message line), and accept `json=true` for a structured summary.
  Fixed a related bug along the way: a `<testsuites>` wrapper's child suites
  were being flattened into one combined suite before aggregation, which is
  exactly what made per-suite timing impossible — each child suite now stays
  distinct.
- **`input_key_combo` presets.** Added named shortcuts (`select_all`, `copy`,
  `paste`, `cut`, `undo`, `redo`, `save`, `find`) via `preset=`, so callers
  don't need to know the underlying keycodes.

## v0.6.0 — renamed to adb_mcp

- **Renamed the project from `AndroidEmulatorMCP` to `adb_mcp`.** Google's
  [Android brand guidelines](https://developer.android.com/distribute/marketing-tools/brand-guidelines)
  don't allow "Android" (or anything confusingly similar) to lead a product
  name — it has to read as "X for Android," not "Android X." Go module path,
  all internal imports, the binary (`android-emulator-mcp` → `adb-mcp`), the
  MCP server identifier, `.mcp.json`, and the Makefile all moved together.
- Added a trademark-attribution line and brand-compliant tagline to the README
  ("an MCP server *for* Android," not "an Android MCP server").
- Set the Go module path to its public repo URL (`github.com/iksnerd/adb_mcp`)
  so the server is `go install`-able.

### Bug fixes

- **`open_url` with a package target was broken.** A bare package name was
  appended as a positional argument to `am start`, which `am` parses as the
  intent *data URI* — silently clobbering the `-d <url>` and opening the wrong
  thing. Now passed correctly as `-p <package>`.
- **`boot_emulator` could return the wrong serial.** If the pre-boot device
  listing errored, the "new device" snapshot was empty and any already-attached
  emulator was mistaken for the freshly-booted one. That error is now surfaced
  instead of silently driving the wrong device.
- **`swipe` schema now marks `x2`/`y2` as required** (they always were), so the
  calling model isn't misled into omitting the end point.
- **Test-report parsing no longer drops failing-test names** from a
  `<testsuites>` wrapper that also carries aggregate counts on its root element
  (regression test added).
- **The `logcat` "chatty" filter is now precise** — it only drops chatty dedup
  spam, not any line that merely contains the word "chatty" (an app tag,
  package name, or message).

### Repo / OSS readiness

- Added `LICENSE` (MIT), `CONTRIBUTING.md`, `SECURITY.md`, `CODEOWNERS`, and a
  tag-triggered GitHub Actions release workflow that gates on
  `gofmt`/`vet`/`test`, then cross-compiles binaries and publishes a Release.
- Removed a stale internal planning doc; replaced a private feedback-room
  reference with GitHub Issues; hardened `.gitignore`.

## v0.5.1 — clean process shutdown

- **Fix capture-session leak on client disconnect.** The server shut down via `log.Fatalf`, which `os.Exit`s and skips deferred cleanup — so on the normal stdin-EOF path (the MCP client closing), `StopAllCaptures()` never ran and a live `adb logcat`/`screenrecord` process plus its temp file leaked. Cleanup now runs explicitly on every exit path.
- **Exit cleanly on a normal disconnect.** A cancelled context (SIGINT/SIGTERM) or closed stdin now exits 0 quietly instead of logging a fatal "server error"; only genuinely unexpected errors are fatal (`isCleanShutdown` helper — the go-sdk folds `io.EOF` into a string with no exported sentinel).
- Verified live: the server exits when the client closes or is SIGKILL'd (no orphan), and capture sessions are torn down on both the EOF and signal paths. The `boot_emulator` emulator stays up by design (detached; stop it with `shutdown_emulator`).

## v0.5.0 — architecture split, bug-fix pass, gesture/status/report tools (46 tools)

**Refactor — domain-mirrored layout**
- Split the two monolith files (`tools/register.go` 997 lines, `android/device.go` 552 lines) into a domain-mirrored layout: each `tools/<domain>.go` adapter maps to an `android/<domain>.go` execution file, and `register.go` is now just the tool catalog. See [ARCHITECTURE.md](../ARCHITECTURE.md) and [architecture.mmd](architecture.mmd).

**Bug fixes (from code review)**
- `screenshot`: `max_dim:0` now actually disables downscaling (was silently remapped to the 760 default, making the documented full-res path unreachable). Arg is `*int`: omit → 760, `0`/negative → full resolution.
- `commandEnv`: match the `PATH` key case-insensitively and preserve its value — the old uppercase-only check appended a duplicate `PATH=` on Windows (case-insensitive keys), clobbering the system path.
- `boot_emulator`: honor the caller's `timeout_s` for the boot-wait phase instead of passing `WaitForBoot` a `<=0` remainder, which it silently treated as its own 120s default.
- `input_text`: single-quote the argument for the device shell so `$`, backtick, quotes, and other metacharacters type literally (the old escaper handled only a subset). Unit-tested.
- Capture sessions: `StopAllCaptures()` drains running logcat/screen-record sessions on shutdown so detached adb processes and temp files don't leak.
- `downscalePNG`: average/store in a consistent premultiplied color space (correctness for translucent PNGs; no change for opaque screenshots).

**New tools**
- `drag` — press-hold-move-release drag (`input draganddrop`, Android 11+), distinct from the fling of `swipe`.
- `input_key_combo` — chorded keys (`input keycombination`, Android 11+), e.g. `["ctrl","a"]`; added modifier + a-z key names.
- `set_status_bar` — SystemUI demo mode for clean doc screenshots (fixed clock, full signal, chosen battery, no notification icons).
- `run_unit_tests` / `run_instrumented_tests` now parse the JUnit XML and report a structured pass/fail/error/skipped summary with the failing tests — on both success and failure.

## v0.4.0 — backlog cleared

- `set_device_lock` optional `old_value` to change an existing lock in one call
- `connect_wireless` (`adb pair`/`connect`) for wireless-adb devices
- `get_app_details` (dumpsys package → version, launchable activity)
- `wait_for_text` (poll describe_ui until a label appears — kills manual sleep+screenshot)
- emulator factory reset — shipped as `boot_emulator {wipe_data:true}` (`-wipe-data`)

## v0.3.0 — XcodeBuildMCP-parity tool batches (40 tools total)

**Batch A — app-lifecycle & interaction completeness**
- `long_press` (input swipe same-point, long duration)
- `uninstall_app` (`adb uninstall`)
- `clear_app_data` (`pm clear`) — reset to clean state
- `grant_permission` / `revoke_permission` (`pm grant`/`revoke`) — skip runtime dialogs
- `open_url` (`am start -a android.intent.action.VIEW -d`) — deep links
- `push_file` / `pull_file` (`adb push`/`pull`) — test data & artifacts

**Batch B — build & test (true XcodeBuildMCP parity)**
- `gradle_build` (`./gradlew assembleDebug` → APK path)
- `run_unit_tests` (`./gradlew test`)
- `run_instrumented_tests` (`./gradlew connectedAndroidTest`)
- `list_gradle_tasks` (`./gradlew tasks`)

**Batch C — environment & session polish**
- `start_logcat_capture` / `stop_logcat_capture` (streaming session vs one-shot dump)
- `set_dark_mode` (`cmd uimode night yes/no`)
- `set_location` (`emu geo fix <lon> <lat>`)
- `start_screen_record` / `stop_screen_record` (`screenrecord` → mp4 pull)
- `doctor` (check adb/emulator/SDK/AVDs and report)

## v0.2.0 — fixes from live E2E feedback

- `boot_emulator`: launch emulator in its own session (`Setsid`) so it survives the server exit
- `enter_pin`: `grid`/`coords` fallback for canvas-drawn (RN/Skia) pads invisible to uiautomator
- `swipe`: accept `x`/`y` aliases for `x1`/`y1`; clearer missing-arg error
- `describe_ui`: dump-twice-and-settle guard against stale mid-refresh trees
- Guides: RN/Skia limitation + lock-then-restart + Google-Play-image notes
- Install: `rm` + ad-hoc `codesign` in Makefile (fixes macOS "Killed: 9" SIGKILL)
- Versioning: `-version` flag + build-time `-ldflags -X main.version` (git/VERSION)

## v0.1.0 — core driving (21 tools + 4 guide resources)

- Emulator mgmt: `list_avds`, `boot_emulator`, `list_devices`, `wait_for_boot`, `shutdown_emulator`
- Observe: `screenshot` (auto-downscale), `describe_ui` (true-pixel centers)
- Interact: `tap`, `tap_on_text`, `swipe`, `input_text`, `press_key`, `enter_pin`
- Device lock: `set_device_lock`, `clear_device_lock`, `is_device_secure`
- Logs: `logcat`
- App: `list_packages`, `install_app`, `launch_app`, `stop_app`
- Resources: `android://guide/{getting-started,driving,pin-and-lock,crash-triage}`
