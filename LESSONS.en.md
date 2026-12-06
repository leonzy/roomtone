# Development Lessons

## MCP-002: Held-lock history paths must use the locked inner implementation

On 2026-11-21, the first history-deduplication fix caused DLNA transfer timeouts on leonFN and piled up device and playback requests; goroutines fell from 271 to 43 after the fix. `MirrorReport` and `runDelegated` already held `Engine.mu` and self-deadlocked by calling the locking `markHistoryStarted`. Keep the locking wrapper for unlocked callers and call `markHistoryStartedLocked` on held-lock paths; a bounded-completion `MirrorReport` regression covers this. A healthy container or resumed playback alone does not validate a concurrency fix: rerun the original transfer and check for request pileups. Seen once.

## MCP-001: Listening-event deduplication must not reuse persisted queue progress

2026-11-21: Resuming a previously started queue on leonFN played and paused correctly but produced no listening event. Persisted queue started indices implement resume progress and may already be true. Deduplicate listening events with a process-local queue-occurrence key and reset it after stop. Seeks do not duplicate events, while replay after stop and another occurrence of the same song do. Regression coverage includes a pre-marked queue, same-item deduplication, duplicate-song advancement and replay after stop. The final leonFN image passed real resume, pause and history-query verification, restoring the original 15-item queue and volume 29 afterward. Seen once.

## AUDIO-001: Healthy service and readable source files do not establish browser playback

2026-11-20: The NAS service, mount and failing DSF sources were healthy. Range probes returned raw DSD because Lynx did not recognize DSD containers and omitted the transcode parameter. Do not infer a missing mount from adjacent lyric/audio 404 logs or browser decoding from source-file HTTP 200/206. Lynx now recognizes DSF/DFF/DSD/DSDIFF; the existing server MP3 path returns 206 audio/mpeg and its first 64 KiB decodes successfully from the same failing source. No speaker transport/play commands were sent. Seen 1×.

## HOME-001: Select playlist previews before counting their memberships

2026-11-14: Fetching 12 home playlists took ~1.1–1.3 seconds; the single radio playlist also took ~1 second. A global playlist_songs/songs aggregation ran before LIMIT. Select a bounded page first, then compute song/remote counts for those IDs using existing indexes. A real SQLite shadow view throws when unselected metadata is read: the old query fails, new ordinary/random previews pass, and selecting the poisoned page still fails. Random previews use one sample (max 200), soft previous-batch avoidance and hard exclusion; never offset-page random order or empty a small candidate pool. Keep UI cache invalidation compatible with playlist mutations. Seen 1×.

## API-001: Validate combined mode requests against the real handler

2026-11-14: Lynx submitted repeat/shuffle together with an empty action. Client mocks accepted that payload, but the real transport handler only supported explicit single-setting actions, returning HTTP 400 for queue shuffle. A mode-only patch now requires at least one setting and validates all fields before applying either, without transport commands or queue replacement. Real-handler regressions first reproduce four HTTP 400 failures, then verify every mode, unchanged song/cursor/position/transport/history, invalid-patch preservation and legacy explicit actions. Windows handler/app and queue-mode tests plus vet pass. Client mocks alone do not establish cross-repository API compatibility. Seen 1×.

## CPU-002: Skip expensive reads before doing them, and profile each background worker

2026-11-13/14: Despite unchanged-playlist logs, 83.16% of a production CPU sample came from AutoCreate because cover lookup/read/hash preceded its no-op check. Durable directory nanosecond timestamps and sorted metadata-manifest SHA-256 hashes now gate expensive work; scan stat results are shared and successful negative embedded-CUE detections are cached. Errors/cancellation never become successful checkpoints. Tests cover stable-parent in-place edits, rename/delete, missing artwork, configuration and forced reimport. A half-core isolated NAS snapshot verifies 5,343 warm playlists with zero cover lookups. Later profiling found 75.27% in per-source CUE cleanup: batch references once and explicitly satisfy the existing partial-index predicate instead of repeatedly scanning songs. Real-repository counting and failure/scope regressions cover that path.

After the main scan finished, 86.23% of a five-second CPU sample was labelled audiobook: its expired startup cache rebuilt about 58,000 chapters and traversed NAS thumbnail trees. The plugin now persists exact recursive metadata manifests, validates legacy chapter caches, reuses unchanged indexes and one traversal accumulator, and excludes NAS thumbnail/recycle/cache trees. Read failures preserve old books without accepting partial checkpoints. Ten regressions and a disabled-cache negative control cover reuse, in-place edits, additions/deletions/renames, metadata refresh and errors; the plugin's independent CI passes. Finishing one scan does not prove all background work has finished. Metadata checks remain necessary; this does not claim zero filesystem work. Seen 1×.

The real-library replica also exposed an FS bridge false positive: substring rejection of `..` blocked legitimate album directories containing ellipses and prevented successful checkpoints. Reject only complete parent components, checking both slash styles while retaining allowed-root containment. Tests exercise real batched directory reads of legitimate names and reject relative, absolute, music:// and Windows-style traversal.

## CPU-001: Automatic playlists must not load full song payloads or rewrite unchanged memberships

2026-11-11: Hourly scans on leonFN triggered AutoCreate; 97.6% of a 20-second CPU sample was in AutoCreate→SongRepository.List. Its default sort included fingerprints, lyrics and other large fields, saturating roughly one core (25% of a four-core host). Use an uncapped, purpose-specific lightweight query and compare descriptions, preserved covers and ordered memberships inside the transaction, updating changed playlists only. Real SQLite poisoned-column and write-audit regressions fail under the old implementation. A 79,703-song/5,343-playlist library snapshot synchronized twice in about 10 seconds with zero total_changes delta. Preserve scan/fingerprint settings and system page cache; a warm cache or post-restart low CPU alone is not optimization evidence. Audiobook startup scanning is another CPU source: reuse successful indexes, batch metadata and yield during directory traversal. Label plugin background goroutines in pprof rather than attributing all apparent idle CPU to one task. Seen 1×.

## MEM-001: Embedded-CUE discovery must not load complete artwork

2026-11-06: leonFN had about 42 MiB live Go heap and an 872 MiB process high-water mark; allocation profiling attributed about 66% of cumulative allocation to FLAC pictures read from processEmbeddedCueSheets. Use tag.ReadFLACCUESheet to parse STREAMINFO/binary CUESHEET and seek over pictures/comments/other blocks; retain normal cover extraction for actual CUE import. Do not clear system-wide page cache to improve a displayed metric. An 8 MiB artwork fixture drops to 1152 B/op; a read-only 32-file NAS comparison drops from 8,149,632 to 19,648 B with equal CUE/sample-rate results. The forbidden-payload regression fails under full reading. Tag tests and service scan/metadata tests pass. Seen 1×.

## NAS-002: A running container does not prove fnOS launcher registration

On 2026-11-06 the container and HTTP were healthy, but fnOS remained in start after Docker was unavailable during boot. Recovery/deployment called compose up before appcenter start, taking the already-running shortcut without restoring the launcher. Recreate with compose create while stopped, let appcenter start own startup/registration, and verify status=running. For a healthy binding stuck in requested-start for 90 seconds, the guard uses official stop/start; reboot resets grace and explicit stop/nostart stays stopped. Two ordering regressions fail before the fix; nine guard tests pass. Official stop/start restored running on the NAS. Deployment helpers now use create/start and verify fnOS state, beyond HTTP or launcher JSON. Seen 1× (2026-11-06).

## DLNA-001: Match renderer codecs and HTTP representations

- Same-day muted hardware test: DuerOS 135.29s to S12 136.13s and the actual WAV range passed; reverse DuerOS Seek timed out. New regressions expose a shared startup deadline consumed by Play/readiness, plus unobserved asynchronous errors leaving delegated UI playing. Bound complete startup separately from per-command timeouts, use verified WAV for nonzero DuerOS resumes too, and surface optional PlaybackErrorReporter failures in delegated playback. Both regressions fail before the fix; related packages and vet pass. Subsequent hardware results are recorded independently.

- 2026-11-05: DuerOS-Render 3150 and Xiaomi S12 lost positions during transfers. Logs identify the models and transfers; regressions fail on the old implementation for Play resetting a pre-seek and S12 compressed resume still selecting FLAC. DuerOS now seeks/verifies after Play; S12 nonzero resume requests byte-verifiable WAV, retaining native output at zero and rejecting explicit lack of WAV support. Transfer/seek logs identify track, cursor, and source/target positions instead of relying on HTTP 200. Windows player subtree, app and handlers, including real FFmpeg WAV/Range tests, pass. Muted hardware verification is recorded separately and is not implied by fake-renderer tests.

- Subsequent hardware correction: DLNA lacked Pause, leaving audio PLAYING after the UI paused. Add Pause/cancel delayed startup with Stop fallback. A muted HTTP proxy proved WAV seeks to 40/50s request bytes 7056044/8820044 with correct 206 responses, while RelTime falsely reports 9/14s. Do not mistake this for an ignored seek or repeatedly seek from that counter. Verify PCM WAV seeks using actual 206 byte offsets on the signed stream, mapping WAV data offset/byteRate to time. S12 WAV uses a post-seek clock estimate and skips RelTime feedback correction; calibrate member delay separately. Release stream observers on reload/stop/close. Remove duplicate control Seek after Engine.Seek has already rebuilt playback. Pause/broken-counter mutation regressions and the old duplicate-seek regression detect their intended failures. Acoustic alignment remains pending calibration confirmation.
- The user then confirmed audio on both outputs but study-room RAOP about one second ahead. S12 readiness/seek delay was not added to mixed-group start position, fractional seek time was discarded, and only push targets entered correction. Add presentation-clock start compensation and millisecond seek targets. Pull members use coarse correction (two consecutive same-direction reports ≥1.2s, 15s cooldown, track/readiness guards), not the push loop's 10ms deadband. Derive the reference from the current track's sample base, not the potentially early UI clock. Isolated removal of the loop/compensation fails new regressions for no alignment/zero target. Use one pull loop per session and cancel push correction when each track's distribution ends. Audible alignment still needs post-deployment validation; tests do not establish precise synchronization.
- Same-day hardware grouping: joining study-room RAOP to playing Xiaomi DLNA completed a handshake but produced no PCM, followed by SET_PARAMETER EOF/broken pipe. The engine chose delegated/decoded mode only at run entry; hot join merely called Open/Start. First-push join/last-push removal now rebuilds the loop at the current song/position while retaining its budget. New regressions fail on the old implementation for missing PCM and missing persisted DLNA reconnect volume, then pass after repair. Another regression caught S12 readiness queries bypassing the command lock; fixed. Muted hardware progress matched for about 11 seconds, then LAN Web-client volume requests overrode mute and testing stopped. Seek/auto-next and audible quality do not count as passed for this run.
- Further AirConnect comparison on 2026-11-01 added matching HTTP contentFeatures/DIDL conversion and byte-seek declarations, URLBase/embedded renderers, granted-lease renewal, serialized controls/polling, fractional/unavailable position handling, InstanceID=0/Master filtering and native volume ranges. Explicit L16/ADTS-only declarations now have matching outputs. L16 is big-endian stereo 44.1kHz; raw AAC ADTS must not masquerade as M4A, and required AAC-to-M4A uses copy remuxing. Real FFmpeg bytes/container, HEAD/Range and control regressions verify these paths. Scope and unverified items: [DLNA comparison](docs/dlna_output_compatibility.en.md). Audible quality was not evaluated.
- On 2026-11-01 the Xiaomi S12 GetProtocolInfo returned only a wildcard. Explicit codec lists constrain output; wildcard/missing capabilities preserve the original format rather than forcing FLAC. Convert only for explicit format incompatibility or requested processing such as normalization and CUE extraction. Complete necessary downloads/conversions before handing over the stream URI, and serve complete files with actual Content-Length, HEAD and byte Range support. Failed conversion must not silently serve an incompatible original.
- The real FFmpeg cold-conversion/HEAD/Range/broken-source regression fails against the old handler and passes after repair. Propagate artist/album metadata and bound transient Play retries; Stop/Close cancels delayed startup and retries. Ordinary Web playback retains the live path. Initial preparation can add startup latency; live sources retain their streaming path. Seen 1×.
- S12 hardware preflight read volume 1 after SetVolume(0), with GetMute still 0. Zero volume must send SetMute(1) first; a nonzero update sets target volume before unmuting. Hardware minimum volume is not proof of mute.
- Muted hardware playback advanced from 1 to 13 seconds and verified a complete 31,563,692-byte FLAC plus exact 206 byte ranges. It also exposed repeated reuse of ten-second-old position reports. PositionReporter now advances from each report timestamp between polls, freezes on pause and clamps to track duration.
- S12 Play/Seek acknowledgements do not mean its decoder is ready. A seek during stable playback reaches 30 seconds, but immediately after reloading it is ignored. The S12 profile waits for a moving device position before seeking. Reload must stop the old session, cancel its poller and reuse/renew the subscription; otherwise seeking/auto-next fails as already open or Close waits on leaked tasks. Deployed `e1dcf740` passed muted hardware seek to 30 seconds and auto-next into queue item two at 2.24 seconds. Testing stopped and restored the original empty queue and volume. Audible quality remains untested; other devices need individual validation.

## OUTPUT-010: Discovery records expire and AirPlay uses its protocol volume scale

- On 2026-11-01 AirConnect had stopped and disappeared from mDNS, but its speaker remained online. Two successful scans of the same protocol without an advertisement mark it offline. Failed/disabled protocol scans do not count. Management retains saved records while playback choices hide offline zones.
- RAOP used `20*log10(v)`, mapping 3% to -30.46 dB below the receiver's normal -30..0 dB range. Initial and live volume now share the linear protocol scale, with -144 reserved for zero/mute. Values 3/4 map to -29.1/-28.8 dB. Discovery, RTSP and zone-choice regressions cover this repair; listening needs device validation. Seen 1×.

## PLAY-009: Crossfade must return track ownership at the current track boundary

- Test correction on 2026-11-02: explicitly block the failed writer and acknowledge each healthy write instead of racing an unpaced 120-frame input against a 108-frame queue. Also assert actual bounded drops on the failed route. Twenty repetitions pass. Production fanout policy is unchanged; this follow-up does not increase the incident count.

- On 2026-10-31 leonFN had three-second crossfade enabled. The dining server state reported 415.37 seconds for a 246.77-second track while the user heard the next song. `crossfadeReader` emitted the entire remainder of the next song, delaying queue advancement until both ended. The old unit test incorrectly treated both tracks minus overlap as the length of one reader invocation. The constructor also interpreted sample frames as bytes: three seconds mixed only 0.75 seconds, but playback resumed at three seconds.
- Emit only the current track and overlap, then EOF; resume the next track at the actual consumed frame offset, handling short tracks and data returned with EOF. Test the real engine's song ID, queue cursor, resume offset and per-track PCM byte counts, not only the mix formula. Three regressions fail against the old implementation; all eight crossfade regressions, including actual FFmpeg decoding, pass after repair. Output is captured in memory without speaker playback. Seen 1×.
- Validation on 2026-11-01: capable outputs retain their Continue session after mixing, avoiding TEARDOWN loss of buffered audio. Full player and pipeline tests pass inside the leonFN image. Windows exhibits the existing scheduling-sensitive `TestStalledSinkDoesNotBlockOthers` failure (instant input fills its 108-frame queue); one serial rerun passed and another failed, so the full Windows suite is not claimed stable. That test does not call the changed mixing path. Logs: `crossfade-linux-final.log`, `crossfade-final-suite.log`.

## LYR-007: Verify enrichment separately and preserve evidence when repairing stored lyrics

On 2026-10-31 NAS song 52626 was labeled Cui Jian's “一无所有” but its stored manual LRC declared “错”. Logs showed a 0.98 fingerprint identification followed by a 0.42 enrichment and unrelated QQ lyric fallback. Updating lyric search alone cannot correct an existing authoritative payload. Both plugins now validate title/complete artist names and explicit downloaded LRC headers; missing artists cannot auto-adopt by title/duration, enrichment fallback requires matching identity and old unsafe enrichment cache is invalidated. Lyrics/tag plugins pass 27/52 tests. Public catalogs did not return the required performer version, so same-title covers were rejected. Local donor 37307 matched the target's two 40-second PCM segments at 0s and 180s with correlation 0.975253/0.983394 and stable ~0.6625s delay. After confirming the same performance, donor lyric timestamps were shifted +663ms. The complete DB record and original FLAC were backed up before API repair; file write and read-back succeeded. This evidence does not authorize title-only timing reuse for other recordings. Seen 1×.

## LYR-004: Lifecycle teardown must not disable a known search capability

On 2026-10-31 leonFN logs showed the lyrics plugin unregistering its provider from onDeinit during idle eviction at 20:23. Subsequent new-song requests at 20:47–20:48 returned 404 in about 1ms without external searches, although the tag scraper fetched QQ lyrics. The old wakeup test had an empty onDeinit and missed the installed plugin's cleanup behavior. Host unload now preserves known lyric/cover capabilities for lazy wakeup, while explicit runtime unregister and DisablePlugin still remove them. A real QuickJS register/cleanup fixture exercises HealthChecker eviction and search wakeup, repeated ten times, plus explicit off/reload/disable boundaries. Fresh-start network success does not verify lifecycle behavior. Seen 1×.

## MEDIA-001: Verify real media tools separately from portable fixtures

On 2026-10-31 the Windows test process did not inherit the installed FFmpeg directory, making HLS failure-path tests return “ffmpeg not configured” prematurely. Argument tests hardcoded `/bin/echo`; `sample.dsf` and `sample.DSF` overwrote each other on a case-insensitive filesystem. Windows now uses a compiled Go echo fixture copied/cleaned per test; DSF fixtures have distinct basenames and HLS reports missing dependencies explicitly. `scripts/test-media.ps1 -FFmpegBin <bin directory>` validates FFmpeg/ffprobe and temporarily sets PATH, restoring it afterwards; do not hide missing dependencies with Skip. Production code `72221554` in leonFN image `roomtone:leonfn-20261028` passed Linux seek, live transcode, normalization, HLS, DSF scan and actual whole/CUE/120-second/invalid/cancelled fingerprint tests, using temporary files without device playback. An initial offline run omitted an MP3 fixture, causing three failures; adding the fixture resolved them. Seen 1×.

## LYR-002: Preserve provider diagnostics through plugin, host and client

On 2026-10-31 provider errors/non-200 responses/no match were all collapsed to 404 and the client retained only loadFailed. Promotional metadata also polluted searches. Typed lyric errors and JSON detail now preserve per-source reasons; the client clears previous-song errors. Existing lyrics may be reused only for an exact complete fingerprint with duration within one second, never by title alone; explicit refresh bypasses reuse. Real SQLite and QuickJS regressions cover error propagation and safe reuse; 111 related client tests pass. Actual leonFN queries returned QQ and NetEase lyrics while independently reporting the LRCLIB network failure. No audio or tag writes were initiated.

Evidence-backed lessons for the parent and public host contracts; see the [AI workflow](docs/en/ai-development.md). Subsequent sessions read applicable entries before work. Client, plugin, and device lessons belong in their own repositories.

## Recording and Promotion

- Include rule, scope, failure/fix evidence, successful examples, and independent event dates. Use full repository references and commit SHAs/links.
- `Seen N×` counts distinct dates of independent events, not repeated reviews. Three distinct dates make promotion candidates; mark the authoritative destination. Existing hard rules and serious failures do not wait for three occurrences.
- Never invent counts, resolution status, or validation. Synchronize the [Chinese version](LESSONS.md) and redact sensitive information.

## Entries

### CI-002: Read ffprobe packet hashes by field rather than slicing CSV lines

- Scope: video-copy verification in `TestHLSTranscodeRealFFmpeg`; baseline `af5a4b3873ba72e9918ddf661da87ae563448d36`.
- Failure evidence: on 2026-10-27, [Quality](https://github.com/songloft-org/songloft/actions/runs/40443632206) reported `video packet 39 changed` on Ubuntu / FFmpeg 6.1.1; the same old test passed ten times locally with FFmpeg 5.1.7. Its CSV parser kept everything from `SHA256:` to the line end, including subsequent fields. Real source and first-segment packet 39 have the same hash, but the source packet carries an MPEG-TS Stream ID while the final segment packet does not. The [ffprobe 6.1.1 source](https://github.com/FFmpeg/FFmpeg/blob/n6.1.1/fftools/ffprobe.c) prints `data_hash` before side data, making the old comparison depend on output layout.
- Rule and fix: compare compressed payloads through JSON `packets[].data_hash`, preserving packet order, nonempty output, SHA-256 field validation, and equality for every packet. Changes in CSV side metadata do not establish video reencoding. Do not skip the check, relax equality, or change production FFmpeg arguments.
- Done right: Linux amd64 / Go 1.26.0 / FFmpeg 5.1.7; `CGO_ENABLED=0 go test -tags dev,lite ./...`, matching vet, 59 script tests, formatting, and diff checks pass. An isolated Go overlay replacing video copy with libx264 reencoding makes the updated test fail on packet 0 as expected, retaining detection of actual data changes. Logs, tool versions, and version-comparison evidence are under `/tmp/songloft-ci-hls-20261027/`; Ubuntu 6.1.1 and post-push CI results must be checked against the delivered SHA.
- Not run: Safari, real IPTV sources, or physical-device playback. This only corrects test parsing and does not change server playback behavior.
- Seen 1× (2026-10-27). Status: test-compatibility lesson, separate from missing FFmpeg dependencies in CI-001.

### CI-001: Install external tools explicitly in the quality job for media integration tests

- Scope: parent Release/Quality and HLS transcoding tests; songloft-org/songloft#541 and songloft-org/songloft#542.
- Failure evidence: on 2026-10-27, [Quality](https://github.com/songloft-org/songloft/actions/runs/40440501499) for gitlink commit `b4ceafab36c6d6ec6e29df260f95a081f8c0acd5` had no ffmpeg. HLS failure/cancellation/shutdown tests returned “ffmpeg not configured” before contacting the upstream; real media fixtures could not run either, and subsequent packaging jobs were skipped.
- Rule and fix: explicitly install ffmpeg/ffprobe and report both versions before tests using the real tools. Do not mask missing dependencies by adding skips or changing expected status codes. Quality in `release.yml` installs Ubuntu's ffmpeg package.
- Done right: Linux amd64 / Go 1.26.0 / FFmpeg 5.1.7; `CGO_ENABLED=0 go test -tags dev,lite ./...`, matching vet, 59 script tests and actionlint v1.7.12 pass. Go tests reuse the cache for unchanged sources. Logs: `/tmp/songloft-542-quality-{go,vet,scripts}.log` and `/tmp/songloft-542-actionlint.log`. Actual installation, test and packaging status follow GitHub records for the fix commit.
- Seen 1× (2026-10-27). Status: lesson; this change supplies CI dependencies without changing HLS behavior.

### HLS-001: Validate FFmpeg options against the actual input container; successful probing does not prove transcoding works

- Scope: remote video HLS transcoding, songloft-org/songloft#541; baseline `041d34d7e9387b60ed8126022071f731a7268aa6`.
- Failure evidence: on 2026-10-26, the initial implementation included the HLS demuxer option `-allowed_extensions ALL` in every input command. ffprobe successfully inspected a real H.264 + MP2 TS source, but ffmpeg failed before the first segment with `Option allowed_extensions not found`. Restoring this option through an isolated overlay made `TestHLSTranscodeRealFFmpeg` fail for the same reason in 0.41 seconds; log: `/tmp/songloft-541-negative-demux.log`.
- Rule and fix: keep demuxer-specific options out of shared input arguments. Preserve allowed media suffixes in gateway resource URLs and apply common protocol/container restrictions; ordinary TS input does not need HLS-specific options. Tests execute both direct TS and master-playlist → media-playlist → TS input paths.
- Done right: Linux amd64 / Go 1.26.0 / FFmpeg 5.1.7; unchanged per-packet video SHA-256 hashes, AAC-LC stereo 48kHz output, rolling windows, session reclamation, targeted race checks, and real backend HTTP verification passed. Log: `/tmp/songloft-541-race-complete.log`; actual child-process and temporary-directory reclamation: `/tmp/songloft-541-smoke-rln_xh54/result.json`. A second overlay removing session ownership checks failed as expected because another client could read the session; log: `/tmp/songloft-541-negative-owner.log`.
- Not run: iPhone Safari, the reporter's actual IPTV source, or physical devices on other systems. Backend/media checks do not replace device playback acceptance.
- Seen 1× (2026-10-26). Status: lesson; main-repository backend implementation and verification complete; release and Safari acceptance follow subsequent evidence on #541.

### PLAYLIST-001: Check built-in playlist display preferences separately from hidden-song semantics

- Scope: home favorites cards, client menus and server playlist visibility, songloft-org/songloft#532.
- Failure evidence: on 2026-10-21, the [initial reply](https://github.com/songloft-org/songloft/issues/532#issuecomment-6308512268) applied an ordinary playlist's hide action to built-in Favorites / Radio favorites. Actual Web screenshots showed only pinning in the Favorites menu; Flutter/Lynx menus and `/playlists/{id}/visibility` explicitly protect built-in playlists. A [correction with screenshots](https://github.com/songloft-org/songloft/issues/532#issuecomment-6309354674) was published.
- Rule: check object identity guards, the actual menu and backend restrictions before explaining an operation. An ordinary object's call path does not establish availability for built-in objects. Trace consumers of `hidden` when designing home display: song queries exclude songs in hidden playlists by default, so home-card visibility needs a separate preference.
- Done right: after user approval, both clients gained independent home display switches stored locally per server and account. Identification uses built-in IDs plus `built_in`; membership and labels do not change. Tests, actual browser checks and Not run items are recorded in [Flutter](clients/player/docs/en/issue-532.md) and [Lynx](clients/player-lynx/docs/en/project/issue-532.md), bound to their worktrees without claiming native-device or released-version validation.
- Seen 1× (2026-10-21). Status: lesson; implementation and validation complete. Commit, CI and version status follow the #532 reply and delivery validation record.

### JSPLUG-002: SDK methods can exist while the host transport remains unavailable

- Scope: Flutter / Lynx / iframe host bridges in shared `internal/jsplugin/assets/common.js`; no linked Issue, baseline `32ca05ccab18a68133ab1ccb776460610c835726`.
- Evidence: On 2026-10-20, the old availability/dispatch logic only recognized Flutter callHandler and iframe transport. A native top-level Lynx WebView therefore appeared hostless even with business dispatch implemented. Actual-script regressions against an isolated old asset failed 5 cases while the 2 Flutter/iframe cases passed.
- Rule and fix: Wire actual Android `LynxWebViewBridge`, iOS `webkit.messageHandlers.nativeApp` and HarmonyOS `LynxJSBridge` entry points, then verify correlated success/error replies, timeout cleanup and state unsubscription. Mocking dispatch alone cannot establish SDK availability; check native shells, shared assets and client dispatch separately.
- Done right: In the uncommitted tree, `node --test scripts/tests/plugin-client-bridge.test.mjs scripts/tests/plugin-theme-appearance.test.mjs` passes 9 tests; `go test ./internal/jsplugin` passes. Full Lynx interfaces, actual store-plugin checks and platform boundaries appear in its `docs/reference/plugin-client-sdk.md`. Only embedded native URLs carry the transport marker; external-browser URLs omit it.
- Not run: iOS/HarmonyOS compilation and native cookie-store acceptance on all three platforms; controlled message endpoints do not replace native-page acceptance.
- Seen 1× (2026-10-20). Status: lesson; not committed, pushed or released.

### JSPLUG-001: Never advance resident-plugin async chains on a fixed polling period

- Scope: the background timer goroutine in `internal/jsplugin` and the async wake channel in `internal/jsruntime`, affecting every resident JS plugin. Failure instance: [songloft-org/songloft-plugin-miot#119](https://github.com/songloft-org/songloft-plugin-miot/issues/119).
- Failure evidence: on 2026-10-20, `runTimerProcessor` at baseline `7c9f9f341865514d8e606bdb90e01ac92e148208` used a fixed 500ms ticker, so every await continuation in a chain detached from `ExecuteJS` waited for the next tick. The reporter's [log](https://github.com/songloft-org/songloft-plugin-miot/issues/119#issuecomment-6281088024) shows `first_content_ms=1022` but `speech_dispatch_ms=9499`. In the same round, real `doHTTPRequest` round-trips on the Go side were 848/294/103/245ms, while the matching JS-side observations landed at 43.652/44.151/47.145/47.644 — all on the 500ms grid. The new `TestTimerProcessor_BackgroundChainIsNotPumpBound` fails against the old implementation isolated through an overlay, advancing only 4 of 10 hops in 2 seconds.
- Rule and fix: wake the pump goroutine immediately on `asyncSignal`, otherwise sleep until `GetNextTimerDeadline`, and fall back to 500ms only when neither applies. A `minWakeInterval = 10ms` floor keeps expired timers from spinning while a long request holds the VM lock. `executeInEnv` must `signalAsync` on return: timers a plugin registers during that call (`onInit` starting a background poll, `onHTTPRequest` deferring work with `setTimeout(fn, 0)`) are invisible to a pump goroutine that is already asleep. When investigating plugin latency, align host-side network timestamps with JS-side observations first; a difference that lands on a fixed grid is the pump period, not a slow upstream.
- Done right: Linux amd64 / Go 1.26.0 / Node 26.5.0, baseline `7c9f9f341865514d8e606bdb90e01ac92e148208` plus this uncommitted worktree. `make check` (gofmt, `go vet`, full Go tests) passes; the new regression passes at `-count=20` and at `-race -count=5`; restoring the fixed-ticker implementation through `go test -overlay` fails as expected (4 of 10 hops in 2 seconds). Logs: `/tmp/songloft-119-20261020/go-{before,after,race}.log`. Do not invoke the plugin while the regression waits: `InvokeHTTP` runs through `ExecuteJS`, whose own event loop would drain the chain on the pump goroutine's behalf and mask the regression. Bound elapsed time against a fraction of the old polling grid rather than the VM's actual speed, which is what keeps the assertion stable under `-race`.
- Not run: real speakers and long-running behavior; the end-to-end latency gain is inferred from logs and was not re-measured on a device. The plugin-side companion change is MIOT-011 in the submodule.
- Seen 1× (2026-10-20). Status: lesson; real-device confirmation and release verified separately.

### DOCKER-001: Select upgrades for the running architecture and reject execution failures before replacement

- Scope: Docker online/upload upgrades and base-image recovery at startup, songloft-org/songloft; no associated Issue.
- Failure evidence: on 2026-10-19, baseline `341b49695b3a7763c2ead5e5b43f228d0dcbd3de` hardcodes the download suffix to `linux-amd64`, selecting the wrong asset for ARM images. `TestBinary` / `ValidateBinary` ignore every execution error except timeouts. Regressions against the isolated old implementation fail for wrong architecture, HTML, truncation, nonzero exit and missing version output. Linux amd64 Docker reproduces the failure with a local file whose ELF machine was changed: the upgrade reports success, replaces the executable, then enters a restart loop. Under `set -e`, printing the broken executable's version exits the entrypoint before its unknown-version recovery branch.
- Rule and fix: use the running program's `runtime.GOOS/GOARCH` to match Release asset names `linux-amd64/linux-arm64/linux-armv7`, retaining the base image's full/lite selection. Before replacement, check ELF machine/class and require a successful `-version` command containing a Songloft version. Online and confirmed upload upgrades share validation; failed validation does not back up, replace or restart. The entrypoint distrusts failed version commands and allows recovery to continue after diagnostic failures.
- Done right: this uncommitted worktree, Linux amd64 / Go 1.26.0; `CGO_ENABLED=0 go test -tags dev,lite ./...`, `go vet ./...` with the same tags, focused `CGO_ENABLED=1 go test -race` and all 52 `node --test scripts/tests/*.test.mjs` checks pass. Service tests cross-compile for arm64 and armv7. Actual Docker checks reject wrong-architecture/HTML files with the old executable's hash unchanged and zero restarts, complete valid lite upgrades both as root and with PUID/PGID=1000, verify the new process version, and recover a broken executable from the base image. Docker Chrome signs in and clicks Settings → About & Updates → Upgrade; the full server restarts once, reports the target commit, and its executable SHA-256 matches the candidate. Reloading shows Up to date.
- Evidence: `regression-{before,after}.log`, `entrypoint-{before,after}.log`, `backend-tests.log`, `vet.log`, `race.log`, `scripts.log`, `docker-results.json`, `browser-result.json`, `browser-upgrade.png` and `validation.json` under `/tmp/songloft-docker-upgrade-20261019/`. The old entrypoint fails two new recovery checks; the fixed version passes. Downloads use a local GitHub proxy fixture, not production release assets.
- Not run: physical ARM devices, running ARM containers, formal release or remote CI; suffix coverage and cross-compilation do not replace actual ARM upgrades. Existing broken instances can stop the container, preserve the database, rename the data volume's `songloft` executable as a backup, and start again to initialize from the image's base binary.
- Seen 1× (2026-10-19). Status: lesson; formal release and physical ARM acceptance are tracked separately.

### WEB-001: A SharedArrayBuffer dependency does not prove that the page requires cross-origin isolation

- Scope: evaluating embedded Lynx Web for the full server build, songloft-org/songloft and songloft-org/songloft-player-lynx; no associated Issue.
- Evidence: on 2026-10-16, parent `d59b12e373525e5dea546ba6531931a01af42c8e`, Lynx `9ced2b895376dfc829895100db70530bf8ac4426`. The initial investigation followed deployment documentation and CORP comments, incorrectly treating the RPC library's synchronous SAB branch as a startup requirement. All 33 internal endpoints in web-core 0.23.1 are asynchronous. Docker Chrome 121 completes login, real media playback/seek/pause/track changes, backend favorite persistence and session restoration on reload over LAN HTTP, localhost subpath and HTTPS without COOP/COEP; SAB is undefined in the document and both Workers.
- Done right: inspect actual endpoint calls and exercise real browser actions without a secure context, isolation headers or SAB. Combine screenshots with media time and backend state rather than deriving deployment requirements from dependency symbols. HTTPS certificate errors were ignored only within the test browser session; the test CA separately verifies the TLS chain. System trust was unchanged. Evidence: `rpc-audit.json`, `logs/*-final.json` and `screenshots/` under `/home/hanxi/work/songloft-review/lynx-full-20261016/`.
- Not run: Firefox, real Safari, either plugin engine and long background operation. Core-flow acceptance does not prove every browser/plugin is independent of SAB. Clipboard and Wake Lock secure-context requirements remain separate.
- Follow-up: after accepting the preview, the user authorized the default switch, commits and pushes. The build separates parent/client tags, SHAs and metadata, explicitly applies engine patches, rejects test-bridge artifacts and precompresses bundles/WASM. Embedded HTML gains a Go-replaceable base tag; the old script fails the new regression. Local checks pass 3543 Lynx tests, 84 release checks, the full backend suite and 42 script checks, plus 19 real root/subpath actions and legacy-bookmark startup. Evidence: `/home/hanxi/work/songloft-review/lynx-default-20261016/`. Final commits, CI and dev artifacts require acceptance for the same SHA.
- CI follow-up: the client archive verifier mistook the base tag for an asset. Actual package/archive/verifier regressions and HTMLParser fix pass 87 release checks. Only the parent enables the base through `--go-embed`, preserving subdirectory deployment for raw embedded static archives. See [Lynx WEB-001](clients/player-lynx/LESSONS.en.md). Old builds are cancelled and acceptance follows the latest gitlink; cancellation is not success.
- Seen 1× (2026-10-16). Status: lesson; the same incident does not increment Seen. No stable tag.

### SORT-001: Generate shared pinyin keys before playlist pagination

- Scope: playlist song pages, playback-position ID lists and permanent name sorting, songloft-org/songloft#524.
- Failure evidence: on 2026-10-15, baseline `cffffe39a05f32df6651e3e47acefb4692b8b533` ordered text directly in SQLite's binary order, producing jumps between Chinese initials and grouping English by case. New title/artist/album regressions fail in both directions on the old implementation. An isolated overlay of the old filters.go also fails the permanent name_asc/name_desc regressions. Logs: `/tmp/songloft-524/{before,permanent-before}.log`.
- Fix: this working tree registers a deterministic SQLite pinyin-key function that preserves non-Chinese characters and ignores case and surrounding whitespace. The shared order builder uses it before LIMIT/OFFSET, retaining same-direction position ties. Polyphones use dictionary default readings, without contextual phrase recognition. Both clients rename the playlist “Title” menu to “Song name”.
- Done right: real in-memory Repository regressions cover mixed simplified/traditional Chinese and English, case/homophone ties, four concatenated pages, search, numeric/custom order; two file-database connections verify function registration. Full backend tests/vet, focused race tests and eight real HTTP scenarios pass. A single local sample of 30,000 synthetic songs takes about 344ms for a middle page and 263ms for all IDs, with matching order; this is not a performance guarantee. Evidence: `/tmp/songloft-524/{backend-focused,race,perf}.log`, `api-result.json`.
- Seen 1× (2026-10-15). Status: lesson; Android hardware acceptance and release status require separate verification.

Both clients pass Chinese/English 390px browser checks for name order in both directions, artist sorting, backend preference persistence and re-entry restoration, with no page exceptions. Evidence: `/tmp/songloft-524/{flutter-browser,lynx-browser,validation}.json`. Browser checks do not replace Android hardware acceptance.

### PLUG-001: Check version comparison at every plugin update entry

- Scope: plugin manifest validation, server update checks/install, Flutter/Lynx catalogs, and GitHub discovery.
- Evidence: on 2026-10-14, preparing a patch for [songloft-org/songloft#495](https://github.com/songloft-org/songloft/issues/495), checking only the builder and host led to a proposed `v2026.10.14.1`. The user's request to inspect the complete update chain exposed inconsistent entry rules. At parent `6b050ff34c52f8140063e373319692814b030ec0`, builder/host manifest patterns accept four components and `CompareVersion` compares each component. Real Repository + HTTP fixture checks successfully install `2026.10.14 → 2026.10.14.1` through `CheckUpdate` and non-forced `DownloadUpdate`. Published server v2.13.1 uses the same comparison implementation.
- Limitation: Flutter `a0b2ae17194dd0a1acdaa7c0050ca4681e119c07` and Lynx `9a92929f5f33efdefecc1a01632cb8270ebdc59b` catalog comparisons recognize a fourth component, but GitHub discovery uses `comparePluginVersions` / `compareStableVersions`, which strictly accept three. Four-component comparisons return unknown and omit update prompts. This does not mean every plugin update fails or that every entry supports the format. Tags may start with `v`; manifest `version` must omit it.
- Done right: execute actual Go manifest/check/download/install paths and both clients' source comparison functions. Three-component `2026.10.15` is recognized as newer by these entries and is used for this release without changing native application update protocols. Evidence: `/tmp/songloft-495-20261014/version-upgrade-probe.log`, `version-probe_test.go`, and `client-version-probe.dart`. The temporary Go test is removed; product code is unchanged.
- Rule: check every relevant update entry before introducing a version format. Distinguish accepted packages from UI update prompts; date/semver wording is not actual validation. Do not relax native application update protocols merely to change plugin comparison.
- Follow-up fix: the user requested automatic four-component date releases. Flutter/Lynx GitHub discovery now uses plugin-specific three/four-component comparisons; native application and minimum-host comparisons remain restricted to three components. Regressions cover `.9 → .10`, day rollover, three components equaling `.0`, update buttons, and matching package installation requests. The old Lynx discovery page shows Reinstall in the new interaction test; the fix displays the update version.
- Migration rule: existing `2026.10.15` equals `2026.10.15.0`, so migration begins at `.1`. Retain that prefix until the Beijing date catches up; the next new date begins at `.0`. Builder/Go support does not automatically update discovery behavior in older clients.
- Not run: the complete historical client release matrix and physical-device installation. Interaction regressions do not prove installed older clients prompt for four-component updates.
- Seen 1× (2026-10-14). Status: lesson; current source comparisons for four-component plugins are unified, with historical-client boundaries retained.

### FLOW-001: Proactively deliver an Issue reply draft for approval after pushing its fix

- Scope: development delivery and Issue communication in the parent and child repositories.
- Failure: on 2026-10-13, the fix for songloft-org/songloft#495, [songloft-org/songloft-plugin-miot@1cb1b52](https://github.com/songloft-org/songloft-plugin-miot/commit/1cb1b5214612e9fe611e8d8c61bfa47d5fc2f579), was pushed, v2026.10.14 was published, and the parent was updated at [540bf0c](https://github.com/songloft-org/songloft/commit/540bf0c76f87f08ba54dec1573cf9922126ad68c). Delivery omitted a prepared, visible Issue reply draft. Only after the user asked was the reply explicitly arranged, causing extra exchanges.
- Fix: the current uncommitted workflow update requires AGENTS, AI workflow, and dev-flow to proactively show the complete draft, target Issue, and specific comment approval action after pushing; existing applicable comment authorization permits direct posting. Update drafts as CI/release results change, with separate authorization for comments and closure.
- Done right: after the user explicitly requested the reply, the release update was [posted and read back](https://github.com/songloft-org/songloft/issues/495#issuecomment-6147071915), stating the available version, actual validation, and device/duration acceptance limits. Subsequent practical validation of the new “proactive draft → approval → posting” workflow remains pending; the late reply does not establish that complete flow.
- Seen 1× (2026-10-13). Status: incorporated immediately at the user's explicit request into [Linked Issue Replies](docs/en/ai-development.md#linked-issue-replies), without waiting for the occurrence threshold.

### TEST-001: Check background file writes when temporary directory cleanup fails

- Scope: Go plugin lifecycle, asynchronous bytecode caching, and test temporary directories.
- Rule: do not dismiss `TempDir RemoveAll: directory not empty` as an environment problem or hide it with a delay. Check the ordering of test completion and background disk writes. A successful rerun establishes that attempt's result, not a lifecycle-race fix.
- Failure: on 2026-10-14, the parent gitlink commit [`405e8a0`](https://github.com/songloft-org/songloft/commit/405e8a0f2697bac53c3311567fdca025256335df) for songloft-org/songloft#518 failed during `TestManager_ReloadPlugin` cleanup in the [first CI attempt](https://github.com/songloft-org/songloft/actions/runs/38526078645/attempts/1). Logs show manager closure before `bytecode cached`. This batch changed client gitlinks without changing Go source.
- Investigation and handling: `JSService.Load` compiles and writes bytecode asynchronously, and shutdown does not join that disk write. Evidence points to a race between background writes and temporary directory cleanup. At the same SHA, local `CGO_ENABLED=0 go test -tags dev,lite ./internal/jsplugin -run '^TestManager_ReloadPlugin$' -count=30` passed; rerunning failed jobs passed Quality. Logs are in `/tmp/songloft-518-{parent-ci-failed,reload-repeat}.log`. This batch does not fix that background-task lifecycle; a deterministic regression and shutdown wait remain follow-up work.
- Done right: retain the first failure, actual SHA, and rerun result. A lifecycle fix should verify that no cache writes occur after shutdown returns, then clean the temporary directory. Do not treat one successful rerun as proof of repair.
- Follow-up evidence: v2.13.2 at `c2ecbf9f924528b75106daa56f1cfe087f91377f` failed in `TestManager_ReloadPlugin` on the [first Release attempt](https://github.com/songloft-org/songloft/actions/runs/38605138465/attempts/1) and `TestIdleWakeup_HTTPRequestReloadsEvictedPlugin` on the [second attempt](https://github.com/songloft-org/songloft/actions/runs/38605138465/attempts/2). Both logs show `bytecode cached` after shutdown and temporary directory cleanup failure. Investigation on 2026-10-15 confirmed that this SHA still compiles and writes the cache in an unjoined goroutine in `JSService.Load`; neither `Stop` nor `Manager.Close` waits for the cache task. This is further evidence of the same unresolved lifecycle problem, not another independent occurrence. Logs: `/tmp/songloft-run-38605138465-{attempt1-failed,failed}.log`. This investigation did not implement a fix or rerun CI.
- Fix and validation (2026-10-15): this change registers a cache-completion channel under the `JSService.Load` lock and closes it when the background task exits. `Stop` waits without holding that lock for compilation and disk writes before lifecycle cleanup, so unloading, reloading, and manager shutdown also wait. `TestBytecodeCache_ShutdownWaitsForCompletion` blocks the real cache task with a logging barrier and covers stop/unload/close. Loading the old `service.go` through an isolated Go overlay makes all three cases fail because shutdown returns early; the fix passes all three. Linux amd64 / Go 1.26.0 / Node 22.17.1, baseline `3bbea95fa9eba7519eed1e4e000123923d78e3b4` plus this working-tree change: `CGO_ENABLED=0 go vet -tags dev,lite ./...`, `CGO_ENABLED=0 go test -tags dev,lite ./...`, and `node --test scripts/tests/*.test.mjs` all pass. The new regression and the two previously failing tests pass 30 repetitions, and the same group passes with `CGO_ENABLED=1 go test -race -tags dev,lite`. Evidence: `/tmp/songloft-cache-{before,regression,repeat,all-tests,vet,scripts,race}.log`. Not run: native-device validation; no client or API changes in this fix.
- Seen 1× (2026-10-14). Status: lesson; this commit fixes the cache-task shutdown wait. Verify remote builds separately at the same SHA.

### TEST-002: Synchronize request readiness and callback completion in concurrent-event regressions

- Scope: Go / QuickJS integration tests for inbound WebSocket events during suspended HTTP requests.
- Failure: on 2026-10-15, the pointer commit `8252cb762e8363283a860c3a091748a0aadb4b02` for songloft-org/songloft#520 returned an empty event list in `TestInboundWebSocketHostEventDeliveredDuringHTTPRequest` on the [first CI attempt](https://github.com/songloft-org/songloft/actions/runs/38670932842/attempts/1), without runtime changes in this batch. Local `CGO_ENABLED=0 go test -tags dev,lite ./internal/jsplugin -run '^TestInboundWebSocketHostEventDeliveredDuringHTTPRequest$' -count=30` reproduced the same failure. A fixed 100ms sleep assumed the HTTP handler had reset its list, followed by a 500ms response timer; neither actual request start nor the close callback was synchronized.
- Rule and fix: establish ordering through WebSocket `socket-ready` / `http-started` messages, then resolve the HTTP Promise after the close callback records its event. Go read/request deadlines bound failures; delays do not provide synchronization. Only the test changes, not runtime code.
- Done right: the corrected test passes 30 repetitions, `CGO_ENABLED=0 go test -tags dev,lite ./...` and `go vet -tags dev,lite ./...` pass. An isolated Go overlay removing close-event recording makes the test fail as expected with only `message:ping`. Baseline `9b5ffd96cdd156cfd12b170a6df02eff5aa0f5f1` plus this test working tree, Linux amd64 / Go 1.26.0; logs: `/tmp/songloft-520-followup/parent-{ci-failed,websocket-repeat,websocket-fixed,websocket-negative,tests-fixed,vet-fixed}.log`. Check the final commit and CI separately at the corresponding SHA.
- Seen 1× (2026-10-15). Status: lesson.

### DOCS-001: Fix the automatic sidebar scan root and explicitly exclude dependencies

- Scope: automatic sidebars and LLM documentation indexes configured in `docs/.vitepress/config.mts`.
- Evidence: on 2026-10-15, baseline `8252cb762e8363283a860c3a091748a0aadb4b02` used `path: '.'`; starting from the repository root included submodules and dependencies, returning 7,497,742 bytes from the live `/@siteData` endpoint. Building from `docs` also emitted `No matching file found for sidebar link` because `node_modules` was not excluded by default.
- Rule and fix: plugin 1.7.0 uses `join(process.cwd(), path)`, not `resolve`, so an absolute path cannot be passed directly. Locate docs through the config's `import.meta.url`, then make that path relative to the current directory. Recursion only uses the explicit `ignoreList`, so include dependency, build, static-resource, and original default exclusions instead of suppressing warnings.
- Done right: `node docs/node_modules/vitepress/bin/vitepress.js build docs` from the repository root produces zero missing-sidebar-link warnings; starting dev from `docs` reduces site data to 95,743 bytes. Docker Chrome exercised Chinese/English sidebars, language links, and the mobile menu against both dev and built output; all 66 captured sidebar links returned HTTP 200. Evidence: build logs, runtime data, browser records, and screenshots in `/tmp/songloft-sidebar-WVrz5I/`.
- Limits: the chunk-size warning remains. Config edits triggered a plugin hot-restart failure with duplicate MiniSearch indexes; cold-start verification passed, and this change does not fix hot restart. Not run: unit tests and type checks; validation used builds and actual runtime behavior.
- Seen 1× (2026-10-15). Status: lesson; scan-scope fix is in this uncommitted worktree.

### RELEASE-001: Cross-repo releases must push child tags first, land gitlinks second, and release the parent last

- Scope: `scripts/release-all.sh`, the unified `bump-version.sh` contract across three repos, and parent gitlink commits.
- Rule: the parent bump script requires a clean worktree, so both submodule pointers must land in a dedicated commit first; that commit must be pathspec-limited (`git commit -m ... -- clients/player clients/player-lynx`) or staged/unrelated changes get swept in. Chain parsing depends on the fixed contract "last stdout line = v<version>, logs on stderr".
- Evidence: on 2026-10-15, baseline `9d008b8`. The three legacy scripts differed (Flutter allowed tag overwrite, the parent had no preflight) and could not be orchestrated safely. After aligning all three to the Lynx strict contract, `scripts/tests/release-all.test.mjs` (local bare remotes + stubs) locks the ordering, dirty-tree abort, stop-on-failure, dry-run zero writes, and gitlink isolation; `scripts/tests/bump-version.test.mjs` covers preflight and the `--no-push` local path. Lynx's existing `pnpm run test:release` passes 77 tests.
- Done right: real-repo `--dry-run` verified all three plan outputs and the preflight (a dirty submodule is rejected before any release script runs). Pushing tags triggers each CI and is a separate release action; this entry does not establish the real publication chain.
- Same-day interaction evidence: the orchestrator at `190c32c1768a88678edea3de5b1b94c40108c95d` captures stdout, while Lynx `0de993ff272ee29df96c8401b46df56256646438` wrote plans/prompts there and returned 0 on Enter cancellation, allowing later steps to proceed. All 5 new Lynx stream/cancellation checks and 9 orchestrator version-output checks failed against the original implementations. This worktree moves Lynx prompts to stderr, returns 1 on cancellation, and validates all three returned versions. All 31 parent script tests and 81 Lynx release-tool tests pass; a PTY with actual command substitution verifies Enter cancellation and yes creating only a local release. Logs: `/tmp/songloft-release-{all-before,lynx-before,parent-suite,lynx-suite}.log`; terminal evidence: `/tmp/songloft-release-terminal-result.json`. Same-day Seen remains unchanged. No actual release was run in this task.
- Seen 1× (2026-10-15). Status: lesson.

### RELEASE-002: Base changelogs on the previous published stable release, not merely a tag

- Scope: the parent Release workflow's comparison range, `CHANGELOG.md`, and GitHub Release notes.
- Failure evidence: on 2026-10-15, v2.13.2's [Release](https://github.com/songloft-org/songloft/actions/runs/38605138465) failed Quality but left its tag. The [successful v2.13.3 release](https://github.com/songloft-org/songloft/actions/runs/38693348336) still selected v2.13.2 as its baseline, omitting all 66 eligible commits in v2.13.1..v2.13.2 (another 5 non-conventional commits were filtered by configuration). The code was already included in v2.13.3; the omissions affected the repository changelog and online notes.
- Rule and fix: this worktree paginates the Releases API and selects the highest reachable three-component version that is published, non-draft, and non-prerelease, excluding the current tag and tags pointing to HEAD. API failures abort; only the absence of an eligible stable release permits falling back to the first commit. Restore the omissions under v2.13.3 and correct its comparison to v2.13.1...v2.13.3 without presenting the failed v2.13.2 as published.
- Done right: baseline `c31806ad51483d7e3c67b6016ed3dd463ecef501` plus this worktree, Linux amd64 / Node 22.17.1. The original implementation fails 6 of 7 actual-workflow-step regressions, with the first explicitly selecting v2.13.2 incorrectly. The fix passes all 7 and the full 38 script tests, actionlint v1.7.12, Prettier, and `git diff --check`. Real read-only queries return v2.13.1 for v2.13.3 and v2.13.3 for dev. Commit-set comparison confirms exactly 80 entries without duplicates or omissions. Logs: `/tmp/songloft-changelog-{regression-before,regression-after,scripts,actionlint}.log`.
- Not run: full backend tests, platform builds, and remote workflow execution; this task changes only release scripts and documentation, and the worktree remains uncommitted/unpushed.
- Seen 1× (2026-10-15). Status: lesson.

### TEST-001: Two existing tests fail on macOS for platform reasons; do not treat them as regressions

- Scope: the scan/UDP cases in `internal/services` and `internal/jsplugin`; how to read `go test -tags lite ./...` on this machine (Darwin/APFS).
- Failure evidence: 2026-10-25, baseline `b094c0a` (working tree has no Go source changes), full run: `TestScanAndImportDSFWithDefaultConfig` reports `imported 1 songs, want both .dsf and .DSF` — the case writes `sample.dsf` and `sample.DSF` into one `t.TempDir()`, and default APFS on macOS is **case-insensitive**, so both names are the same file (`ls -li` shows a single inode); `TestNetUDPBind_ReuseAddress` reports `listen udp4 127.0.0.1:PORT: bind: address already in use` — reusing one UDP port works on Linux via `SO_REUSEADDR`, but macOS needs `SO_REUSEPORT`, which Go's `ListenConfig` does not add automatically.
- Rule: when judging "does the full suite pass" locally on macOS, exclude these two as **known environment failures** before looking for real regressions; only touch them when the task actually changes scanning or UDP code.
- Done right: this round used `go test -tags lite ./internal/player ./internal/database ./internal/handlers` (all green) plus `make check-playback` (all green) as the playback criterion, and recorded both cases explicitly as `Not run / environment failure`.
- Boundary: CI runs Linux, where both cases are expected to pass; not re-verified on Linux this round.
- Seen 1× (2026-10-25). Status: lesson.

## Entry Format

```text
## Stable ID: one-sentence rule
Scope: repository/module/platform
Failure: owner/repo#number, commit SHA, date, behavior and impact
Fix: commit SHA, validation object and observed outcome
Done right: successful example and evidence; pending if unavailable
Seen N× (YYYY-MM-DD, YYYY-MM-DD)
Status: lesson / promotion candidate / promoted (authoritative destination)
```

### AIRPLAY-001: A 200 response and playback state do not prove audible output

- Scope: legacy RAOP output, baseline `708ec132` plus uncommitted working tree; no issue.
- Evidence: on 2026-10-26 EDIFIER 9EC4 advertised et=0,1 without pk. Clear ANNOUNCE returned an empty 200 without CSeq; the UI reported playback while the user repeatedly confirmed silence. Legacy public RSA wrapping of the AES session and unpadded CBC tails produced user-confirmed audible Roomtone playback.
- Rule: select handshakes from protocol capabilities, not the presence of pk. Validate CSeq and propagate Open/Start failures. Audible acceptance is independent of protocol state. Pausing push output must end its session, and resume timelines must subtract elapsed track time.
- Validation and limits: [local record](docs/airplay-local-validation-20261026.en.md). Targeted backend regressions passed. Only the stated 9EC4 playback was audibly confirmed; other speakers and multiroom sync remain separate acceptance items.
- Seen 1x (2026-10-26). Status: local fix, not committed, pushed or released.

### AIRPLAY-002: Decoding and first audible output do not prove stream reliability

- Scope: RAOP framing, retransmission, control sessions and zone-volume state; baseline `708ec132` plus uncommitted tree.
- Evidence (2026-10-27): the user reported stuttering and missing-device errors after transfer. The old sender split 882 samples into 352/352/178 despite negotiating 352 and had no retransmission handler. An overlay restoring old packetization failed the new regression on short packet 3. UI logs showed PATCH to former 9EC4 after transfer to 9764 (404).
- Fix: buffer complete 352-sample frames, cache/retransmit original encrypted packets, keep RTSP alive; reset volume state/pending edits on zone/member changes and guard asynchronous generations. A 441-packet encrypted stream passed loopback, decryption and actual FFmpeg decoding with byte-identical PCM.
- Evidence and limits: [stream validation](docs/en/airplay-stream-validation-20261027.md). The user requested no further playback tests; this turn used offline/fake receivers only. Actual network loss and final audible behavior are unconfirmed. Passing tests must not be reported as fully resolved hardware stuttering.
- Seen 1x (2026-10-27). Status: local uncommitted fix, not pushed or released.

### AIRPLAY-003: Timing replies must not wait on the RTSP handshake mutex

- Scope: RAOP / Cocoon Portable, baseline `708ec132` plus uncommitted tree.
- Evidence (2026-10-27): Open held s.mu while the timing reader replied once then blocked on that same mutex. The old-code regression timed out on reply 2. Hardware logs completed SETUP/first timing without audio, followed by 453/OPTIONS timeouts.
- Fix: independent timing locking with connection identity, teardown of acknowledged owned sessions on failure, and no green success path for failed connections. A fake receiver gates RECORD on four timing exchanges; handshake and failure-cleanup regressions passed 10 repetitions.
- Hardware evidence: [Cocoon validation](docs/en/cocoon-validation-20261027.md). After authorizing playback, the user confirmed audible continuous sound. Pause/resume reconnected successfully; the test ended paused. Long playback, format matrices and multiroom remain unverified.
- Seen 1x (2026-10-27). Status: local uncommitted fix, not pushed or released.


### AIRPLAY-004: Validate new protocol wiring and locks against wire contracts

- On 2026-10-27, b34daad review found V2 timing/resend/sync/Digest violations of the existing V1 contract, lost discovery metadata, screen requests holding the audio lock, and RAAT remote callbacks blocking their own response reader.
- Fix: complete transport identity, byte-level loopback assertions, snapshot-only audio locks, an ordered control worker and future-start scheduling. Nine old-code regressions fail and pass after fixes; key tests passed ten repeats. See [review](docs/en/playback-feature-review-20261027.md).
- Seen 1× (2026-10-27). Status: uncommitted local fixes; new hardware protocols/precise synchronization Not run; platform test limits retained.


### PLAYBACK-005: Replacing a busy zone must terminate its old session

- 2026-10-28: Load replaced the queue while startLocked returned on running, leaving the target on its previous song. Stop the old run before loading and isolate stale failure/progress/completion callbacks by run context. Old-code regression timed out; the fix passed five repeats. See the playback feature review. Seen 1×.

### AIRPLAY-005: mDNS query entries are not automatically audio outputs

- 2026-10-28: iPad companion-link pairing entries leaked into an AirPlay 2 query and became speakers with escaped service names. Validate service type, audio capability and MAC identity; decode display names separately from stable identity. Exclude historical false entries on restore without deleting their database rows.
- Service/identity regressions fail against old code; additional cases cover UTF-8 names, resolved IPs and V1/V2 port merging. Playback module tests pass, and the actual device list excludes pairing services. No playback was started, as requested. Seen 1×; lesson.

### DEPLOY-001: Validate actual decoding capabilities when migrating playback

- 2026-10-28, leonFN's inherited slim ffmpeg lacked the s16le muxer despite healthy HTTP, successful database migrations and AirPlay negotiation. Decoding exited 234 with zero samples. Executable availability/version and HTTP 200 do not establish runtime capability.
- Full ffmpeg silently decodes one second of the actual FLAC into 176400 bytes of stereo 44.1kHz PCM. Verify the deployed executable and served scripts; listening remains subject to user confirmation. Resolve FN Compose variables from the original container. This package reads container_name from Compose in cmd/main, so the container may be renamed consistently; use appcenter-cli stop/start to update application-manager state instead of assuming force-recreate preserves launcher registration. On 2026-10-28, container roomtone, image roomtone:leonfn-20261028 and manager state running were verified; desktop-icon visibility was not directly rechecked after browser automation stopped. Seen 1×; lesson.

### STATS-001: Server playback must reach existing plugin events

- Scope: Roomtone speaker playback and Lynx statistics, 2026-10-29.
- Evidence: the statistics plugin records only `finish`; neither the PCM/delegated engine nor Lynx local playback emitted completion, despite successful audio playback.
- Fix: natural engine completion broadcasts the existing plugin `finish` contract through a dependency callback shared by group and party engines. Lynx reports local completion after actual playback starts; server-owned sessions report from the engine. Cancellation, errors and manual skips are not completions.
- Validation: `internal/player/completion_test.go` covers two-device groups, automatic advance, final tracks, errors, cancellation and delegated playback. Lynx queue/API tests cover duplicate completion and request parameters. Fixtures do not replace speaker acceptance; no speaker playback was started during this work.
- Seen 1× (2026-10-29).

### NAS-001: Host file availability does not prove the container binding is current

- Scope: leonFN external music disk, container playback and logs, 2026-10-31.
- Evidence: the song existed on the host while `/app/music` inside Docker was empty. AirPlay negotiated successfully but sent zero samples; FFmpeg reported a missing file. Recreating the binding restored silent decoding of the same song. Later broken-pipe errors were secondary symptoms.
- Fix: `scripts/leonfn/music_mount_guard.py` compares host/container device and inode identities and rebinds after the actual disk is mounted. It pauses on disk loss to protect library records and resumes only guard-paused instances, preserving manual stops. A boot-enabled systemd timer checks every 30 seconds. Playback failure closes sessions and cancels metadata updates.
- Logs: retain the 20 MiB per-file and seven-day policies while adding a 100 MiB aggregate limit, evicting chronological archives without unlinking active handles or unrelated files. Docker capture is separately limited to three 10 MiB files.
- Validation: six guard policy tests plus logging/player regressions; site verification used binding checks and silent decoding only, with no initiated audio playback.
- Seen 1× (2026-10-31).

### MIX-002: Apply member delay to audio and dispatch controls concurrently

- Scope: Xiaomi DLNA plus study RAOP group, 2026-11-01.
- Evidence: both paused, but study still led by 0.5–1s. Start timestamps alone did not change PCM; pull Pause waited for push teardown.
- Rule: prepare every member before starting; dispatch Pause/Stop concurrently. Positive push delay inserts PCM silence and shifts timestamps; negative delay skips PCM and compresses timestamps. Carry offsets across gapless tracks without repeating the prefix. Remove inserted offsets from RAOP synthetic position feedback to prevent repeated correction.
- Validation: actual PCM-delay and parallel-Pause tests failed before the fix and pass afterward; preparation-order and gapless-offset tests added. StartedAt-only assertions were insufficient and now inspect the first non-silent PCM frame. Software and muted hardware tests do not prove acoustic synchronization.
- Seen 1× (2026-11-01).

### CAL-001: Distinguish persistence from live application

- Scope: group calibration, 2026-11-01. UpdateMember ignored SaveMember failures, allowing false success and loss on restart.
- Rule: return persistence failures without changing live values; report saved-but-not-applied failures explicitly. Pull outputs apply calibration at their next start, and feedback uses active offsets rather than pending settings.
- Evidence: new tests inject disk failure, assert unchanged memory, restore a Manager from the same store, and verify control start timestamps and calibration-aware feedback.
- Seen 1× (2026-11-01).

### CAL-002: Separate device characteristics from contextual compensation

- Scope: DLNA/AirPlay calibration design, 2026-11-01. The user noted study needs no delay alone; per-group/per-AirPlay calibration complicated grouping.
- Rule: store relative lag on DLNA devices, calculate group compensation automatically, add none for solo playback, and do not stack legacy offsets. Retain settings across rediscovery and regrouping.
- Evidence: solo/exact/mixed/multiple-DLNA/default/standby policy tests plus failure/rediscovery/restore tests passed. Millisecond inputs and unit tests do not prove acoustic accuracy.
- Seen 1× (2026-11-01).

### WAV-001: Inspect both metadata chunks before assuming Unicode is lost

- Scope: WAV tag reading, 2026-11-01. LIST/INFO contained literal ASCII question marks, while lowercase id3 retained correct UTF-16 Chinese labels. The reader accepted uppercase ID3 only.
- Rule: accept established chunk spellings and recover display from existing file tags rather than masking a parser bug with online scraping. Database refresh and audio-file tag writing are separate operations.
- Evidence: dual-tag regression failed before the fix and passed afterward; tag suite and services/handlers/app tests passed. Read-only NAS parsing recovered the original tags. Targeted recovery verifies SHA-256 and avoids a whole-library reimport.
- Dependency: keep module github.com/hanxi/tag; the Git submodule uses leonzy/tag's compatibility fix, retaining upstream as a remote.
- Seen 1× (2026-11-01).

## DSP-002: Persist manual attenuation separately from EQ headroom

- 2026-11-01: The study speaker's low hardware volume steps were too coarse. The editable Lynx preamp field was overwritten on save, while server PCM EQ still used stored bands with EQ disabled.
- Store attenuation_db (0..24 dB) per push speaker; derive total preamp from clipping headroom minus manual attenuation. Disabling EQ zeros the effective bands but retains attenuation. Presets, band reset and legacy requests preserve attenuation. Failed persistence leaves live settings unchanged. Reject unsupported DLNA pull/local outputs instead of reporting ineffective changes as saved.
- Two regressions failed against the old implementation. Tests cover actual PCM gain, speaker isolation, repeated saves, legacy HTTP requests, combined headroom, signal path and persistence failure. Full Linux player/pipeline suites passed. Windows encountered the pre-existing scheduling-sensitive TestStalledSinkDoesNotBlockOthers failure recorded in PLAY-009; unrelated distributor code was left unchanged. Speaker listening validation was not performed. Seen 1×.


### DTS-001: Validate real multichannel decoding, not only routing tables

2026-11-02: A real DTS-ES 6.1 sample exposed stereo `aformat` constraints propagating through `asplit` into the shared decode, discarding discrete channels. A 7.1 constant-PCM routing fixture did not reveal it. Isolate stereo conversion with explicit `aresample`, compare all seven channels against independent native PCM sample by sample, keep missing channels silent and preserve FFmpeg's normal stereo mix. Carry the internal bus width through framing, crossfade and prefetch format checks without changing the negotiated speaker format. Seen 1×.

### JS-TEST-001: Assert asynchronous registration after observing registry state

2026-11-02: Release checks exposed an immediate post-reload registration assertion. Public lyrics/covers helpers dispatch bridge calls without returning the Promise; plugin load or HTTP completion is not a side-effect barrier. Lifecycle tests should wait within a bounded deadline for both real provider states while retaining registration, unregister, reload and disable assertions. Do not replace the assertions with fixed sleeps. Twenty repetitions pass on Windows and in the Linux container; plugin runtime code is unchanged. Seen 1×.

### OUTPUT-CHANNEL-002: Verify actual channel representations for pull outputs

2026-11-22: Mixed-group routing originally exposed choices only for push outputs; DLNA/Web pull streams bypass the PCM distributor. Fix the complete member setting, load command/signed URL, route-isolated cache and HTTP Range path, rather than only removing UI/API restrictions. Verify distinct multichannel sample values, silent absent channels and unchanged stereo; Web must bypass existing stereo offline caches. Signed delay calibration requires coordinated database/UI/API changes and nonnegative group compensation while preserving uncompensated solo playback. Seen 1×.

### CUE-PLAYBACK-001: Carry CUE bounds through server-side decoding

2026-12-06: Dining-room AirPlay reported song 75922 (288.53 seconds) beyond 3100 seconds while the queue remained at index zero. SongService retained CUE timing, but TrackResolver and the PCM decoder dropped it, playing the entire CDImage without changing metadata. Carry segment identity and source bounds into Track, seek to source start plus track-relative resume, and limit output to the segment remainder. A final segment without an end uses its scanned duration; out-of-range resume returns EOF. Ordinary files must not be truncated by approximate metadata duration. Real PCM fixtures cover first/second/resumed/final/out-of-range segments and ordinary files; a real FFmpeg engine with an in-memory fake sink verifies three track transitions and callbacks. No physical-speaker playback tests. Seen 1×.
