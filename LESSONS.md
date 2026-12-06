# 开发经验

## MCP-002：持锁路径调用历史记录必须复用内层实现

2026-11-21：leonFN 首次修复历史去重后，DLNA 转移请求超时，设备列表和播放状态请求随之堆积，goroutine 从 271 降至修复后的 43。`MirrorReport` 和 `runDelegated` 已持有 `Engine.mu`，再调用带锁的 `markHistoryStarted` 形成自死锁。锁包装只供未持锁调用方使用，持锁路径调用 `markHistoryStartedLocked`；新增 `MirrorReport` 有界完成回归。不能只凭容器健康或播放恢复判断并发修复完成，还要复测原转移请求并检查请求是否积压。Seen 1×。

English: On 2026-11-21, the first history-deduplication fix caused DLNA transfer timeouts on leonFN and piled up device and playback requests; goroutines fell from 271 to 43 after the fix. `MirrorReport` and `runDelegated` already held `Engine.mu` and self-deadlocked by calling the locking `markHistoryStarted`. Keep the locking wrapper for unlocked callers and call `markHistoryStartedLocked` on held-lock paths; a bounded-completion `MirrorReport` regression covers this. A healthy container or resumed playback alone does not validate a concurrency fix: rerun the original transfer and check for request pileups. Seen once.

## MCP-001：收听事件去重不能复用持久化队列进度

2026-11-21：leonFN 实际恢复一个历史上已标记 started 的队列时，播放和暂停正常，但新增 listening_events 没有记录。队列 started_indices 用于跨重启续播，可能早已为 true；新收听事件必须在当前进程内按队列出现位置独立去重，并在停止后重置，不能用持久化标记兼任会话事件闸门。同一曲目 seek/恢复不重复记录，停止后重播及重复歌曲的另一队列出现仍记录。回归覆盖预标记 started、同项去重、重复歌曲下一项和停止后重播；leonFN 最终镜像实测恢复播放、暂停与历史查询通过，测试后恢复原 15 项队列及音量 29。Seen 1×。

English: On 2026-11-21, resuming a previously started queue on leonFN played and paused correctly but produced no listening event. Persisted queue started indices implement resume progress and may already be true; listening-event deduplication must use a process-local queue-occurrence key, reset after stop. Seeks do not duplicate an event, while replay after stop and another occurrence of the same song do. Regression coverage includes a pre-marked queue, same-item deduplication, duplicate-song advancement and replay after stop. Hardware verification is recorded separately. Seen once.

## AUDIO-001：服务健康和源文件可读不等于浏览器可播放

2026-11-20：leonFN 播放 DSF 出错，服务、挂载和源文件均正常。对失败歌曲67059/67063的范围读取返回206和 DSD 原始头；客户端未识别 DSF，未请求转码。不要仅凭音频/歌词404日志推断音乐盘丢失，也不能把原文件200/206当成浏览器解码成功。Lynx补齐DSF/DFF/DSD/DSDIFF判定；服务已有format=mp3链路不改。对同一DSF取得206 audio/mpeg，前64KiB实际解码成功。只读取/解码，不向音箱发送transport/play命令。

English: On 2026-11-20 the NAS service, music mount and failing DSF files were healthy. Range probes returned raw DSD bytes because Lynx did not recognize DSD containers and omitted the transcode parameter. Neither adjacent lyric/audio 404 logs nor successful source-file HTTP responses establish the root cause or browser decoding. The client now recognizes DSF/DFF/DSD/DSDIFF; the existing server MP3 path produces a decodable 206 audio/mpeg probe from the same file. No speaker transport/play commands were sent. Seen 1×.

## HOME-001：歌单预览必须先分页再统计成员

2026-11-14：首页只取 12 张歌单也要约 1.1–1.3 秒，只有一个电台歌单的查询同样接近 1 秒。List 的 LEFT JOIN 先对整库 playlist_songs JOIN songs 聚合，再 LIMIT。改为先选择有界歌单子查询，再对选中的 ID 计算 song_count/remote_count，复用现有索引。真实 SQLite 临时 songs 视图在访问未选中歌单歌曲时抛错，旧 GROUP BY 必然失败，新普通/随机预览通过；偏移到故意污染的目标仍会失败，证明不是绕开了计数。随机预览一次抽样、上限200，avoid_ids 只软避让上一批，exclude_ids 真排除；不能按随机排序续页，候选不足也不能返回空。界面批次和失效键需跟现有歌单编辑契约一致。

English: Returning 12 home playlists cost ~1.1–1.3 seconds because List grouped all library memberships before LIMIT; even the single radio playlist paid that cost. Select a bounded page first, then compute metadata for those IDs using existing indexes. A real SQLite shadow view throws when unselected song metadata is read: the old aggregation fails, both new page modes pass, and selecting a poisoned page still fails. Random previews are one bounded sample (max 200), with soft previous-batch avoidance and hard exclusion; never offset-page random order or empty a small pool. Preserve existing playlist cache invalidation. Seen 1×.

## API-001：组合模式请求必须通过真实 handler 验证

2026-11-14：Lynx 以空 action 同时提交 repeat/shuffle，客户端 mock 接受并断言这个载荷，真实 Transport handler 却只接受带 action 的单项修改，队列乱序按钮返回“不支持的 action”。新增组合模式补丁兼容，至少提供一项模式、先校验所有字段再修改，不调用播放/停止/跳转或替换队列。真实 HTTP handler 回归先复现四种模式全部 400，再验证模式生效且歌曲、游标、进度、传输状态及起播记录不变；非法 repeat 或 shuffle 类型不允许部分更新，旧显式 action 继续兼容。Windows handlers/app 与队列模式测试及 vet 通过；不将客户端 mock 正确当作跨仓 API 兼容证据。Seen 1×。

English: Lynx submitted repeat/shuffle together with an empty action, accepted by its mock but rejected by the real transport handler. The handler now validates the entire mode-only patch before applying it, without transport commands or queue replacement. Real-handler regressions first reproduce four HTTP 400 failures, then verify all modes, unchanged playback/queue/history, invalid-patch preservation and legacy explicit actions. Client mocks alone do not establish cross-repository API compatibility. Seen once.

## CPU-002：跳过判断必须位于内容读取之前

2026-11-13：leonFN 自动扫描结束时仍占满一核。20 秒 CPU 采样的 83.16% 为 AutoCreate，其中外部封面读取/哈希占主要开销；日志连续多轮 changed=0、unchanged=5343。旧 CPU-001 只避免了歌单行重写，pickDirCover 却在 unchanged 判断之前执行，不能用零 SQL 写入证明没有昂贵 I/O。

修复使用目录纳秒时间与排序清单 SHA-256（文件名、类型、大小、文件纳秒时间及链接目标），不每轮对音频/图片内容计算哈希。扫描取得的文件 stat 和目录签名供导入/歌单阶段复用；持久化歌单检查点同时验证配置、成员、描述和封面状态。成功的无内嵌 CUE 结果也按目录签名缓存；失败/取消不标记成功，强制重新导入绕过缓存。父目录时间相同不代表子文件未变。

生产扫描的后续采样另发现 75.27% CPU 花在 cleanStaleCueRecords→ListCueAudioPaths：每个 CUE 来源各查一遍 songs，而 `cue_source_path=?` 不足以让 SQLite 使用 `WHERE cue_source_path!=''` 的部分索引。改为一次批量读取来源/音频映射，复用文件存在性检查；单来源查询也显式加非空条件。真实仓储包装计数回归断言一次批量、零逐来源查询，查询失败不清理记录，定向扫描不清作用域外数据。

验证包括纳秒/大小/改名/删除、重启复用、配置变化、封面缓存丢失、读取失败和 CUE 强制导入。禁用提前跳过的破坏检查在“不变目录重复查找封面”断言失败。NAS 真实曲库副本在半核限制的独立容器验证，79,536 个分组输入/5,343 歌单，第二轮目录全跳过、cover_lookups=0；音乐和既有封面只读挂载，生产库不参与写入。Windows 相关 Go 全套、vet/sqlc vet 和 Linux 针对性测试通过。不是零文件系统检查：发现同目录文件改写仍需轻量元数据清单校验。Seen 1×。

English: On 2026-11-13, 83.16% of a live CPU sample came from AutoCreate despite repeated changed=0 logs. Cover lookup/read/hash happened before the SQL no-op check. CPU-001's zero-row-write proof did not cover expensive I/O. Directory nanosecond timestamps plus sorted metadata-manifest hashes now gate work before content reads; scanner stat results are reused. Durable playlist checkpoints validate configuration, membership and artwork; successful negative embedded-CUE detections are cached, while failures/cancellation are not and forced import bypasses them. Tests cover in-place changes under stable parent timestamps, size, rename/delete, restart, configuration, missing cached artwork and errors. The disabled-fast-path mutant fails its cover-lookup assertion. A half-core isolated NAS copy with read-only music/artwork verifies 79,536 grouping inputs and 5,343 unchanged playlists with zero warm cover lookups. Metadata checks remain necessary; this does not claim zero filesystem work. Seen once.

Follow-up production profiling found another 75.27% hotspot in per-source CUE cleanup queries. SQLite cannot infer the nonempty predicate required by its partial cue_source_path index from a parameter equality alone. Cleanup now batches all references once and reuses filesystem checks; the single-source query explicitly includes the index predicate. Regression coverage counts one bulk lookup and zero per-source queries against a real repository, preserving out-of-scope records and all records on lookup failure.

同一排查的插件后续：主扫描结束后的 5 秒 CPU 采样有 86.23% 标记为 audiobook。该插件一小时缓存到期后重建约 5.8 万章节，且进入 `@eaDir` 缩略图树。插件新增精确递归元数据清单，持久化后跨重启复用索引；旧缓存逐文件校验后迁移。共享递归统计表、按书计算一次 ID，并排除明确的 NAS 缓存树。读取失败保留旧索引且不发布检查点。10 项回归和禁用缓存的破坏检查覆盖复用、原地修改、增删改名、元数据刷新与失败保护；插件独立 CI 通过。不把主扫描结束误当成所有后台工作已结束。

实库副本还发现 FS 桥接用 `strings.Contains(path, "..")` 错拒“最好的...金选集”等合法目录，导致整本书不能建立成功检查点。只拒绝独立的 `..` 路径段，同时检查两种分隔符并保留允许根目录边界校验。回归验证合法名称的实际批量目录读取，以及相对、绝对、music://、Windows 分隔符的越界拒绝。

## CPU-001：自动歌单不能全量读取歌曲载荷并无条件重写

2026-11-11：leonFN 每小时扫描后自动生成歌单；20 秒 CPU 采样的 97.6% 落在 AutoCreate→SongRepository.List，默认排序携带指纹、歌词等大字段，约占满一核（4 核整机约 25%）。改用无分页上限的专用轻量查询，并在事务内比较歌单描述、保留封面与有序成员，只更新有变化的歌单。毒化无关列的真实 SQLite 视图与写入审计回归在旧实现分别失败；曲库副本 79,703 首/5,343 歌单两次同步约 10 秒且 total_changes 增量为零。未关闭用户的扫描或指纹配置，不清系统文件缓存，不以缓存热度或重启后的低 CPU 冒充优化证据。有声书插件的启动扫描也会占用 CPU：应复用成功索引、批量获取元数据并为目录遍历让出执行时间；插件后台 goroutine 加入 pprof plugin 标签，避免把所有空闲高 CPU 归给同一任务。Seen 1×。

## MEM-001：内嵌 CUE 探测不能使用完整封面读取接口

2026-11-06：leonFN 当前 Go 堆约 42 MiB，进程峰值约 872 MiB；分配剖析将约 66% 累计分配归到 processEmbeddedCueSheets 的 FLAC 图片读取。改为 tag.ReadFLACCUESheet，只解析 STREAMINFO 和二进制 CUESHEET，seek 跳过图片、评论及其他块；仅在真正导入 CUE 时按原路径提取封面。禁止为了降低显示值清空整机页缓存。8 MiB 封面夹具检测分配约 8 MiB→1152 B，NAS 32 首只读抽查 8,149,632→19,648 B，CUE/采样率一致；图片载荷读取禁用回归在完整读取模式失败。子模块测试及服务扫描/元数据测试通过。Seen 1×。

## NAS-002：容器正常不代表飞牛入口已登记

2026-11-06：启动时 Docker 未就绪，应用状态留在 start；恢复脚本先 compose up 后 appcenter start 又触发 already running 快捷路径，桌面入口未恢复。先停止应用，compose create（不启动）重建绑定，再由 appcenter start 完成启动和登记，并核对 status=running。守护程序对正确绑定但 start 持续 90 秒的实例通过官方停/启恢复登记；重启重置等待，用户 stop/nostart 不自动启动。旧顺序两项回归失败，新 9 项测试通过；现场官方停/启后已为 running。部署辅助脚本同步改为 create/start，并验证飞牛状态，不能只验证端口或入口 JSON。Seen 1×（2026-11-06）。

## DLNA-001：拉流格式与 HTTP 表示必须匹配接收器

- 同日静音硬件验证：小度 135.29 秒 → 小爱 136.13 秒及真实 WAV Range 通过，反向小度 Seek 超时。新回归证实 Start 的同一个 10 秒上下文被 Play/就绪消耗，后续 Seek 没有独立预算；同时异步错误没有被委派循环读取，UI 仍显示 playing。改为有界完整启动预算及逐命令上限，DuerOS 非零续播也使用可验证 WAV，委派循环消费可选 PlaybackErrorReporter 并暴露错误。两项新回归旧实现失败，相关整包及 vet 通过；后续实机结果以独立记录为准。

- 2026-11-05，小度 3150（DuerOS-Render）和小爱 S12 互转丢进度。设备日志确认目标型号及两次转移；模拟 Play 重置预定位、S12 压缩续播仍选 FLAC 的两个回归在旧实现失败。DuerOS 改为 Play 后定位并校验；S12 非零位置续播约束为可验证 HTTP 字节位置的 WAV，普通零位置播放仍保留原格式，显式不支持 WAV 时返回错误。转移及定位日志记录曲目、队列游标与来源/目标位置，避免只看 HTTP 200。Windows player 全树、app、handlers（含真实 FFmpeg WAV/Range）通过；静音实机验证另记，不将模拟器结果算设备验收。

- 后续真机纠正：暂停入口缺少 DLNA Pause，界面暂停后音箱仍 PLAYING；补 Pause 与取消延迟起播，不支持时回退 Stop。静音 HTTP 代理实测 WAV 定位 40/50 秒分别请求 `bytes=7056044-`/`8820044-`，206 完全正确，而 RelTime 误报 9/14 秒；不能误判为定位未执行，更不能据此反复 Seek。使用签名流对应的实际 206 字节起点验证 PCM WAV 定位，按 WAV 数据偏移/byteRate 换算时间；S12 WAV 采用定位后时钟估算并退出基于 RelTime 的反馈校正，单独校准成员延迟。流观察器在重载/停止/关闭释放。另删去 Engine.Seek 重建播放后对旧控制会话的重复 Seek。暂停/坏计数器隔离破坏回归及重复 Seek 旧实现回归均能抓到目标失败。真实听感仍待校准后确认。
- 用户随后确认两边出声，但书房约提前 1 秒。S12 Play 后就绪/定位等待没有补入混合组目标时间，Seek 还丢弃小数秒；混合组仅 targets 进入校正环，拉流 controls 被遗漏。加入共同呈现时间下的起播耗时补偿与毫秒定位；拉流采用独立粗校正（连续两次同向 ≥1.2 秒、15 秒冷却、曲目/就绪检查），不能套用推流的 10ms 阈值。参考按当前曲目 sample base 映射，不用可能领先缓冲的 UI 进度。新回归在隔离关闭校正循环/补偿时分别因无校正/目标仍为零而失败。每个会话只建一个拉流校正任务，推流校正任务在每曲分发结束时取消。听感仍须部署后实测，不能将测试通过当作精确同步。
- 同日实机分组：小爱 DLNA 播放中加入书房 RAOP 后，握手建立但没有 PCM，随后 SET_PARAMETER EOF/broken pipe。引擎仅在 run 入口选择委派/解码模式，热加入只 Open/Start，旧委派循环永不解码。首个推流成员加入或最后一个移除时按当前曲目/进度重建循环，保留预算槽；新回归在旧实现因零 PCM、未应用 DLNA 重连音量失败，修复后通过。另一个并发回归抓到 S12 定位就绪查询绕过控制锁，已纳入串行控制。静音实测约 11 秒设备与服务端进度一致，之后被局域网网页客户端音量请求覆盖，立即停止，不能将定位/下一首或听感算作本轮通过。
- 2026-11-01 再对照 AirConnect：补上 HTTP contentFeatures 与 DIDL 的转换/字节定位声明、URLBase/内嵌 renderer、按实际租期续订、串行控制与轮询、分数秒和无效进度过滤、InstanceID=0/Master 事件筛选、原生音量范围。显式仅支持 L16/ADTS 的设备增加对应输出；L16 必须大端 44.1kHz 双声道，AAC ADTS 不可冒充 M4A，必要的 AAC→M4A 使用 copy 重新封装。真实 FFmpeg 字节/容器、HEAD/Range 和控制回归验证。范围及未验收项见 [DLNA 对照](docs/dlna_output_compatibility.md)。本次无听感验收。
- 2026-11-01，小爱 S12 的 GetProtocolInfo 只返回通配符。显式能力列表应限制输出格式；通配符或缺失能力时优先原格式直放，不得仅因能力未知而自动转成 FLAC。只有明确格式不兼容或启用音量归一化、CUE 提取等处理时才准备转换。流地址下发前完成必要的下载/转换，HTTP 播放路径使用完整文件提供真实 Content-Length、HEAD 和字节 Range；禁止转码失败后悄悄返回不兼容原文件。
- 冷转码、HEAD、Range、损坏源错误的真实 FFmpeg 回归对旧 handler 失败，对新路径通过。曲目信息传递歌手和专辑；临时 Play 失败有限重试，Stop/Close 取消延迟起播与重试。普通网页仍走原有实时路径。首次转换可能增加等待时间；直播仍使用直播路径。Seen 1×。
- S12 实机静音预检发现 `SetVolume(0)` 回读为 1，`GetMute` 仍为 0。零音量必须先发 `SetMute(1)`，恢复非零时设置目标音量后再解除静音，不能把硬件最小音量当作已静音。
- 静音实机播放验证了音箱进度 1→13 秒、完整 FLAC 长度 31,563,692 字节及准确 206 Range；同时发现服务端反复使用十秒前的设备位置。PositionReporter 现在根据报告时间在两次轮询间推进，暂停时冻结，并以曲目时长钳制。
- S12 接受 Play/Seek 的响应不代表解码器已就绪。稳定播放时直接 Seek 能到 30 秒，但新装载后立即 Seek 会被忽略；S12 配置等待设备进度开始移动再定位。重载须 Stop 旧会话、取消旧轮询并复用/更新订阅，否则 Seek/自动下一首会报“已经 Open”或关闭时等待泄漏任务。部署 `e1dcf740` 后静音实测定位 30 秒、曲尾自动进入队列第二项且进度为 2.24 秒，通过后停止测试并恢复原空队列和音量。实际听感未测试，其他设备需分别验证。

## OUTPUT-010：发现记录必须过期，AirPlay 音量必须使用协议刻度

- 2026-11-01，AirConnect 已停且 mDNS 无广播，旧音箱仍标在线。两个成功的同协议扫描连续缺席后将其标为离线，扫描失败和未启用协议不计缺席，设备管理保留记录，播放选择隐藏离线区域。
- 原 RAOP 用 `20*log10(v)` 将 3% 换算为 -30.46 dB，越过接收器普通 -30..0 dB 范围。初始和实时音量统一线性映射该协议范围，0 独立使用 -144 静音，3/4 分别为 -29.1/-28.8 dB。发现与 RTSP 回归、区域选择回归验证，听感需设备试听。Seen 1×。

## PLAY-009：交叉淡化必须在当前曲结束时归还曲目控制权

- 2026-11-02 测试修正：隔离故障设备的用例改为显式阻塞其 writer，并逐帧等待健康设备确认，避免无节流的 120 帧输入竞争 108 帧队列而制造误报；同时断言故障路真实发生有界丢帧。重复运行 20 次通过；不修改生产分发策略，不增加同一事故 Seen 计数。

- 2026-10-31，leonFN 开启 3 秒交叉淡化，餐厅的服务端状态停在《明明很爱你》415.37 秒，而该曲时长 246.77 秒，用户已经听到下一首。`crossfadeReader` 将下一曲整个余段继续输出，引擎直到两曲都结束才推进队列；旧单测还把“两曲相加减淡化窗”错误地视为单次 reader 的正确长度。另外，构造器将传入的采样帧当字节，3 秒实际上只混入 0.75 秒，却按 3 秒续播。
- 读取器只负责当前曲与重叠部分，然后 EOF；引擎按实际消耗帧数接续下一曲，处理短曲与同次返回数据和 EOF。必须验证真实引擎的曲目 ID、队列游标、接续位置及每曲 PCM 字节数，不能只测混音公式。旧实现三个回归失败，修复后含真实 FFmpeg 的八项回归通过；测试输出到内存，未向音箱播放。Seen 1×。
- 2026-11-01 验证：支持 Continue 的输出在淡化后保持会话，防止 TEARDOWN 丢弃尚未播放的混合音频。leonFN 镜像中的完整 player 与 pipeline 测试通过；Windows 全套出现既有 `TestStalledSinkDoesNotBlockOthers` 的调度敏感失败（快速输入把 108 帧队列塞满），一次串行重跑通过、另一次失败，不能宣称 Windows 全套稳定通过。该测试与本次混音路径无调用关系。日志 `crossfade-linux-final.log`、`crossfade-final-suite.log`。

## LYR-007：识别结果与补充歌词必须分别核对，修复旧记录要保留证据

- 2026-10-31，leonFN 歌曲 52626 的标签是崔健《一无所有》，已保存的 manual 歌词却标注《错》。标签插件日志显示声纹识别 0.98 后，富化取了 0.42 候选并借用 QQ 另一首歌词；只修歌词搜索插件不能清理已保存的权威来源。
- 两个插件分别校验标题、完整歌手名及下载文本的明确标题/歌手头；缺歌手不再按标题和相近时长自动采用，富化及兜底仅允许同一身份的候选，旧富化缓存失效。歌词插件 27 项、标签插件 52 项测试通过。
- 网络目录未返回合适的崔健版本，不能退而采用同名翻唱。本地歌曲 37307 与目标在 0 秒、180 秒处的各 40 秒单声道 PCM 比对相关度 0.975253、0.983394，延迟均约 0.6625 秒，确认同一演唱录音后，将本地歌词时间轴后移 663ms。先备份完整歌曲记录及原始 FLAC，再通过歌词 API 修复 52626，文件写入与接口回读均成功。禁止把此个案推广成按标题复用其他录音的时间轴。Seen 1×。

## LYR-004：休眠回收不能执行能力注销的产品语义

- 2026-10-31，leonFN 日志显示歌词插件 20:23 空闲回收时 onDeinit 注销了歌词提供者；20:47–20:48 新歌请求约 1ms 返回 404，未发生外部搜索，标签刮削却能从 QQ 取得歌词。
- 原有空闲唤醒测试的 onDeinit 为空，没有覆盖已安装插件的清理行为。宿主在卸载期间保留已知歌词/封面来源，允许下一次查询懒加载；运行中的主动 unregister 和 DisablePlugin 仍撤销来源。用实际 QuickJS 注册/清理钩子及 HealthChecker 空闲回收路径回归，重复 10 轮通过，并检查主动关闭、重载和禁用边界。不能以刚重启后的网络查询通过代替生命周期验收。Seen 1×。

## MEDIA-001：媒体测试必须分别验证真实工具和跨平台夹具

- 2026-10-31，Windows 测试进程未继承本机 FFmpeg 所在目录，HLS 失败路径提前返回“ffmpeg 未配置”；定位/转码参数测试硬编码 `/bin/echo`，DSF 夹具 `sample.dsf` 与 `sample.DSF` 在大小写不敏感文件系统互相覆盖。
- 参数夹具在 Windows 使用 Go 编译的独立 echo 程序，逐测试复制并清理；DSF 使用不同基础名，HLS 缺依赖明确失败。`scripts/test-media.ps1 -FFmpegBin <bin目录>` 临时设置 PATH 并验证真实 FFmpeg/ffprobe，结束恢复环境，禁止用 Skip 掩盖缺失依赖。
- 生产代码 `72221554` 对应 leonFN 的 `roomtone:leonfn-20261028` 镜像：Linux 定位、实时转码、均衡、HLS、DSF 扫描、真实指纹全段/CUE/120 秒上限/损坏文件/取消均通过；全部使用临时文件，未向设备播放。首次离线测试遗漏 MP3 夹具导致三个失败，补齐后通过，不能误判为转码器故障。Seen 1×。

## LYR-002：歌词源错误必须穿过插件、宿主和客户端完整保留

- 2026-10-31：插件请求失败、HTTP 非 200 与无匹配最终全部被主程序压成 404，客户端只保留 loadFailed。曲库中推广歌手/专辑标签又直接进入查询。
- 修复为可分类的 LyricSearchError 与 JSON detail，客户端清除旧歌错误并显示分来源说明；本地歌词先于网络，同指纹和相差不超过一秒的音频可复用已有歌词，禁止仅按同名套用。手动刷新跳过复用缓存。
- 定向 Go 回归使用真实 SQLite 和实际 QuickJS 提供者，覆盖 404/502 区分和跨层错误；客户端 111 项相关测试通过。新歌词插件在 leonFN 真实查询中 QQ、网易云均返回歌词，LRCLIB 独立报告网络错误。未播放或改写标签。

保存主仓库与公共宿主契约的证据型经验；执行见 [AI 开发流程](docs/ai-development.md)。后续会话在相关任务前读取适用条目。客户端、插件和设备经验放所属子仓库。

## 记录与升级

- 每条含规则、范围、失败/修复证据、正确示例和独立事件日期；使用完整仓库引用与 commit SHA/链接。
- `Seen N×` 统计独立事件的不同日期，同一事故反复复盘不递增；三天后提出规范升级并标记权威位置。已有铁律、严重问题不等待三次。
- 不编造次数、修复状态或验证结果，与 [英文版](LESSONS.en.md) 同步，敏感信息脱敏。

## 条目

### CI-002：ffprobe 包哈希必须按字段读取，不能截取整段 CSV

- 范围：`TestHLSTranscodeRealFFmpeg` 的视频复制校验；基线 `af5a4b3873ba72e9918ddf661da87ae563448d36`。
- 失败证据：2026-10-27，[Quality](https://github.com/songloft-org/songloft/actions/runs/40443632206) 在 Ubuntu / FFmpeg 6.1.1 报 `video packet 39 changed`；同一旧测试在本地 FFmpeg 5.1.7 重复十次通过。旧解析器从 CSV 的 `SHA256:` 截到行末，混入后续字段。真实源文件与首分片的第 39 包哈希相同，但源文件该包带 MPEG-TS Stream ID，分片末包不带；[ffprobe 6.1.1 源码](https://github.com/FFmpeg/FFmpeg/blob/n6.1.1/fftools/ffprobe.c)先输出 `data_hash` 再输出 side data，旧比较因此依赖输出布局。
- 规则与修复：用 JSON 的 `packets[].data_hash` 比较压缩载荷，保留包顺序、非空输出、SHA-256 字段有效性及逐包相等校验。CSV 附加元数据变化不能当成视频重编码证据；不跳过检查、不放宽比较，也不改 FFmpeg 业务参数。
- Done right：Linux amd64 / Go 1.26.0 / FFmpeg 5.1.7，`CGO_ENABLED=0 go test -tags dev,lite ./...`、同标签 vet、59 项脚本测试、格式及 diff 检查通过。隔离 Go overlay 将视频复制改为 libx264 重编码，新测试按预期因第 0 包哈希变化失败，证明仍能检测真实数据变化。日志、工具版本和版本对照证据位于 `/tmp/songloft-ci-hls-20261027/`；Ubuntu 6.1.1 及推送后同一 SHA 的 CI 结果按交付记录核对。
- Not run：Safari、真实 IPTV 源及真机播放；本次仅修正测试解析，未改变服务端播放行为。
- Seen 1× (2026-10-27)。状态：测试兼容性经验，与缺少 FFmpeg 依赖的 CI-001 分开记录。

### CI-001：媒体集成测试的外部工具必须在质量作业显式安装

- 范围：主仓库 Release/Quality、HLS 转码测试；songloft-org/songloft#541、songloft-org/songloft#542。
- 失败证据：2026-10-27，指针提交 `b4ceafab36c6d6ec6e29df260f95a081f8c0acd5` 的 [Quality](https://github.com/songloft-org/songloft/actions/runs/40440501499) 未安装 ffmpeg，HLS 失败/取消/关闭测试在探测上游前返回「ffmpeg 未配置」，真实媒体夹具也无法运行，后续打包全部跳过。
- 规则与修复：涉及真实 ffmpeg/ffprobe 的测试，CI 在运行测试前显式安装并输出两者版本；不能用扩充 Skip 或改预期状态码掩盖缺失依赖。`release.yml` 的 Quality 统一安装 Ubuntu ffmpeg 包。
- Done right：Linux amd64 / Go 1.26.0 / FFmpeg 5.1.7，`CGO_ENABLED=0 go test -tags dev,lite ./...`、对应 vet、59 项脚本测试及 actionlint v1.7.12 通过；Go 测试复用同源缓存。日志 `/tmp/songloft-542-quality-{go,vet,scripts}.log`、`/tmp/songloft-542-actionlint.log`。CI 新运行的实际安装、测试与打包状态以修复提交的 GitHub 记录为准。
- Seen 1× (2026-10-27)。状态：经验；本次只补 CI 依赖，不改 HLS 业务行为。

### HLS-001：按真实输入容器验证 FFmpeg 参数，探测成功不代表转码命令可用

- 范围：远程视频 HLS 转码，songloft-org/songloft#541；基线 `041d34d7e9387b60ed8126022071f731a7268aa6`。
- 失败证据：2026-10-26，初版将 HLS demuxer 的 `-allowed_extensions ALL` 放到所有输入命令；ffprobe 对真实 H.264 + MP2 TS 源探测成功，ffmpeg 却在生成首片前报 `Option allowed_extensions not found`。隔离 overlay 恢复此参数，`TestHLSTranscodeRealFFmpeg` 在 0.41 秒按同样原因失败，日志 `/tmp/songloft-541-negative-demux.log`。
- 规则与修复：不要把特定 demuxer 的选项放进共用输入参数；网关给改写资源保留允许的媒体后缀，使用通用协议/容器限制，普通 TS 输入无需 HLS 专属参数。测试分别覆盖直接 TS 与主列表→子列表→TS 分片的完整执行链。
- Done right：Linux amd64 / Go 1.26.0 / FFmpeg 5.1.7，真实视频包 SHA-256 逐包不变、输出 AAC-LC 双声道 48kHz、滚动窗口、会话回收、定向 race 和实际后端 HTTP 验证通过。日志 `/tmp/songloft-541-race-complete.log`，实际进程与目录回收证据 `/tmp/songloft-541-smoke-rln_xh54/result.json`。另一个 overlay 去掉会话归属判断时，回归按预期因跨客户端读取成功而失败，日志 `/tmp/songloft-541-negative-owner.log`。
- Not run：iPhone Safari、报告人的实际 IPTV 源及其他系统真机；后端/媒体验证不替代设备播放验收。
- Seen 1× (2026-10-26)。状态：经验；主仓库后端实现与验证完成，发布及 Safari 实测以 #541 后续证据为准。

### PLAYLIST-001：内置歌单的展示偏好与隐藏歌曲语义必须分开核对

- 范围：首页收藏展示、客户端菜单及服务端歌单可见性，songloft-org/songloft#532。
- 失败证据：2026-10-21，[初次回复](https://github.com/songloft-org/songloft/issues/532#issuecomment-6308512268)将普通歌单的隐藏操作套用于内置「收藏／电台收藏」。实际 Web 截图显示内置「收藏」菜单只有置顶；Flutter/Lynx 菜单与后端 `/playlists/{id}/visibility` 均明确限制内置歌单。[更正及截图](https://github.com/songloft-org/songloft/issues/532#issuecomment-6309354674)已发布。
- 规则：解释操作前核对目标对象的身份条件、实际菜单和后端限制，不能仅从普通对象的调用链推断内置对象可用。设计首页展示时同时追踪 `hidden` 标签的消费者：歌曲列表默认排除隐藏歌单内的歌曲，因此首页卡片显示偏好必须独立保存。
- Done right：本次经用户确认，在两客户端新增独立、按服务器与账号保存在本机的首页显示开关；按内置 ID 与 `built_in` 识别，不改收藏成员或标签。测试、实际浏览器及未跑项分别记录在 [Flutter](clients/player/docs/cn/issue-532.md) 与 [Lynx](clients/player-lynx/docs/project/issue-532.md)，最终结果绑定各自工作树，不外推为原生设备或已发布版本。
- Seen 1× (2026-10-21)。状态：经验；实现与验证完成，提交、CI 与版本状态以 #532 后续回复及交付验证记录为准。

### JSPLUG-002：客户端 SDK 的方法存在不等于宿主传输可用

- 范围：公共资源 `internal/jsplugin/assets/common.js` 的 Flutter / Lynx / iframe 宿主桥；无关联 Issue，基线 `32ca05ccab18a68133ab1ccb776460610c835726`。
- 证据：2026-10-20，旧 `isHostAvailable/invokeHost` 只识别 Flutter callHandler 与 iframe，Lynx 原生顶层 WebView 即使已有业务分发器，仍判定为无宿主。新真实脚本回归在隔离旧资源下失败 5 项、保留 Flutter/iframe 2 项通过。
- 规则与修复：按宿主实际入口分别接 Android `LynxWebViewBridge`、iOS `webkit.messageHandlers.nativeApp`、HarmonyOS `LynxJSBridge`，再验证带请求 ID 的成功/错误回执、超时清理和状态退订。不能只 mock 分发器便宣称 SDK 可用；原生壳、公共资源与客户端分发器分别核对。
- Done right：未提交工作树下 `node --test scripts/tests/plugin-client-bridge.test.mjs scripts/tests/plugin-theme-appearance.test.mjs` 9 项通过，`go test ./internal/jsplugin` 通过。Lynx 的完整接口、实际商店插件和平台验收记录见子仓库 `docs/reference/plugin-client-sdk.md`；原生 URL 参数只由嵌入页添加，外部浏览器入口不带该标记。
- Not run：iOS/HarmonyOS 编译及三端原生设备 Cookie store；受控消息入口不替代原生页面验收。
- Seen 1× (2026-10-20)。状态：经验；未提交、推送或发布。

### JSPLUG-001：常驻插件的后台 pump 不能用固定周期轮询推进异步链

- 范围：`internal/jsplugin` 的后台定时器协程与 `internal/jsruntime` 的异步唤醒通道，影响所有常驻 JS 插件；失败实例为 [songloft-org/songloft-plugin-miot#119](https://github.com/songloft-org/songloft-plugin-miot/issues/119)。
- 失败证据：2026-10-20，基线 `7c9f9f341865514d8e606bdb90e01ac92e148208` 的 `runTimerProcessor` 用固定 500ms ticker，脱离 `ExecuteJS` 的后台异步链每个 await 续作都要等下一个 tick。报告人[日志](https://github.com/songloft-org/songloft-plugin-miot/issues/119#issuecomment-6281088024)显示模型首字 `first_content_ms=1022`，播报下发却到 `speech_dispatch_ms=9499`；同一轮里 Go 侧 `doHTTPRequest` 的真实 RTT 为 848/294/103/245ms，而 JS 侧观测到的对应时刻是 43.652/44.151/47.145/47.644，全部落在 500ms 网格上。新增的 `TestTimerProcessor_BackgroundChainIsNotPumpBound` 在 overlay 隔离的旧实现下，10 跳链 2 秒只推进 4 跳而失败。
- 规则与修复：pump 协程由 `asyncSignal` 即时唤醒，否则睡到 `GetNextTimerDeadline`，两者都没有才退回 500ms 兜底；下限 `minWakeInterval = 10ms`，避免已到期定时器在 VM 锁被长请求占用期间空转。`executeInEnv` 返回时 `signalAsync` 一次——插件在本次调用里新注册的定时器（`onInit` 起后台轮询、`onHTTPRequest` 用 `setTimeout(fn, 0)` 把任务甩到后台）对已经睡下的 pump 协程不可见。排查插件延迟时先把宿主侧网络时间戳与 JS 侧观测时刻对齐，差值落在固定网格上就是 pump 周期，不是上游慢。
- Done right：Linux amd64 / Go 1.26.0 / Node 26.5.0，基线 `7c9f9f341865514d8e606bdb90e01ac92e148208` + 本次未提交工作树。`make check`（含 gofmt、`go vet`、全量 Go 测试）通过；新回归普通模式 `-count=20`、`-race -count=5` 均通过；用 `go test -overlay` 装回固定 ticker 的旧实现时按预期失败（2 秒 4/10 跳）。日志 `/tmp/songloft-119-20261020/go-{before,after,race}.log`。写回归时不能在等待期间调用插件：`InvokeHTTP` 走的 `ExecuteJS` 自带事件循环，会替 pump 协程把链推完，从而掩盖回归；耗时上限也不要绑死在 VM 实际速度上，按旧轮询网格的几分之一取值才在 `-race` 下稳定。
- Not run：真实音箱与长期运行；端到端延迟收益来自日志推断，未在设备上复测。插件侧的配套改动见子仓库 MIOT-011。
- Seen 1× (2026-10-20)。状态：经验；真机复验与发布另行核对。

### DOCKER-001：在线升级必须按运行架构选包，并在替换前拒绝执行失败

- 范围：Docker 在线/上传升级和启动时底包恢复，songloft-org/songloft；无关联 Issue。
- 失败证据：2026-10-19，基线 `341b49695b3a7763c2ead5e5b43f228d0dcbd3de` 的下载后缀写死 `linux-amd64`，ARM 镜像因此选错包；`TestBinary` / `ValidateBinary` 忽略除超时外的所有执行错误。隔离旧实现后，错架构、HTML、截断、非零退出和无版本输出的回归均失败。Linux amd64 Docker 用修改 ELF machine 的本地文件复现：显示升级完成、文件被替换，随后重启循环；启动脚本在打印坏文件版本时受 `set -e` 影响，尚未进入 unknown 恢复分支就退出。
- 规则与修复：用运行程序的 `runtime.GOOS/GOARCH` 对齐 Release 的 `linux-amd64/linux-arm64/linux-armv7` 命名，保留底包 full/lite 选择；替换前检查 ELF machine/class，并要求 `-version` 成功退出且含 Songloft 版本。在线和上传确认共用校验，失败不备份、不替换、不重启。启动脚本不信任失败的版本命令，诊断输出失败不阻断底包恢复。
- Done right：本次未提交工作树，Linux amd64 / Go 1.26.0；`CGO_ENABLED=0 go test -tags dev,lite ./...`、同标签 `go vet ./...`、定向 `CGO_ENABLED=1 go test -race` 与 52 项 `node --test scripts/tests/*.test.mjs` 通过；arm64、armv7 的服务测试交叉编译通过。真实 Docker 验证坏架构/HTML 被拒绝且旧文件哈希不变、零重启，lite 正常升级和 PUID/PGID=1000 升级后进程版本正确，以及坏文件恢复底包。Docker Chrome 实际登录、点击设置→关于与更新→升级，full 服务重启一次后返回目标 commit，落盘文件 SHA-256 与候选一致，刷新后显示已是最新。
- 证据：`/tmp/songloft-docker-upgrade-20261019/` 中的 `regression-{before,after}.log`、`entrypoint-{before,after}.log`、`backend-tests.log`、`vet.log`、`race.log`、`scripts.log`、`docker-results.json`、`browser-result.json`、`browser-upgrade.png` 和 `validation.json`。旧启动脚本在新增恢复回归中失败 2 项，修复后通过；下载通过本地 GitHub 代理夹具提供，非线上发布包验收。
- Not run：ARM 真机、ARM 容器实际运行和正式发布/远端 CI；后缀矩阵及交叉编译不替代 ARM 实机升级。既有故障实例可先停止容器，保留数据库并将 data 卷的 `songloft` 可执行文件改名备份，再启动从镜像底包初始化。
- Seen 1× (2026-10-19)。状态：经验；正式发布与 ARM 实机验收另行核对。

### WEB-001：依赖中存在 SharedArrayBuffer 不等于页面必须启用跨源隔离

- 范围：完整版嵌入 Lynx Web 的部署评估，songloft-org/songloft 与 songloft-org/songloft-player-lynx；无关联 Issue。
- 证据：2026-10-16，父仓库 `d59b12e373525e5dea546ba6531931a01af42c8e`、Lynx `9ced2b895376dfc829895100db70530bf8ac4426`。初次调查沿用部署文档和 CORP 注释，将 RPC 库中的 SAB 同步分支误判为启动硬依赖。实际 `web-core 0.23.1` 的 33 个内部端点全部为异步；Docker Chrome 121 在无 COOP/COEP 的局域网 HTTP、localhost 子路径及 HTTPS 中，页面与两个 Worker 的 SAB 均为 `undefined`，仍完成登录、真实媒体播放/seek/暂停/切歌、收藏后端持久化和刷新会话恢复。
- Done right：核对实际调用端点，并在无安全上下文、无隔离头、无 SAB 的真实浏览器中验证关键动作；用媒体时间与后端状态辅助截图，不从依赖库符号存在推导部署门槛。HTTPS 场景仅在本次浏览器会话忽略测试证书错误，另用测试 CA 验证 TLS 链；未修改系统信任。证据位于 `/home/hanxi/work/songloft-review/lynx-full-20261016/` 的 `rpc-audit.json`、`logs/*-final.json` 与 `screenshots/`。
- Not run：Firefox、真实 Safari、插件双引擎和长后台；不将已验收的核心流程外推为所有浏览器/插件均无 SAB 需求。HTTPS 对剪贴板、Wake Lock 等能力的要求独立存在。
- 后续落地：用户验收预览后授权默认切换及提交推送。构建脚本分离父/子仓库 tag、SHA 和元数据，显式执行引擎补丁、拒绝测试桥产物并预压缩 bundle/WASM；嵌入页增加 Go 可替换的 base 标签，旧脚本在新回归中失败。本地 Lynx 3543 项、84 项发布检查、后端全量及 42 项脚本检查通过，根/子路径 19 项实际动作及旧书签启动通过。证据 `/home/hanxi/work/songloft-review/lynx-default-20261016/`；最终提交、CI 与 dev 产物另按同一 SHA 验收。
- CI 后续：子仓库归档检查将 base 标签误当作资源，已补实际打包→归档→校验回归及 HTMLParser 修复；base 仅由父仓库通过 `--go-embed` 启用，保留普通 embedded 静态包的子目录部署，最终 87 项发布检查通过。见 [Lynx WEB-001](clients/player-lynx/LESSONS.md)。旧构建取消后重新按最新 gitlink 验收，不将取消视为通过。
- Seen 1× (2026-10-16)。状态：经验；同一事故不递增，不打正式版 tag。

### SORT-001：歌单文字排序必须在分页前统一生成拼音键

- 范围：歌单歌曲分页、播放定位 ID 列表及永久名称排序，songloft-org/songloft#524。
- 失败证据：2026-10-15，基线 `cffffe39a05f32df6651e3e47acefb4692b8b533` 的 `applyPlaylistSongOrder` 直接按 SQLite 文本编码排列，中文首字母跳动、英文大小写分组；新回归在旧实现下的 title/artist/album 双方向均失败。隔离旧 filters.go 后，永久 name_asc/name_desc 回归也因错误顺序失败，日志 `/tmp/songloft-524/{before,permanent-before}.log`。
- 修复：本次工作树注册确定性 SQLite 拼音键函数，保留非中文字符、忽略大小写及首尾空白，由同一个排序构造器在 LIMIT/OFFSET 前使用；等值键继续按 position 同方向排序。多音字使用字典默认读音，不承诺词组语境识别。两个客户端将「标题」菜单明确为「歌曲名称」。
- Done right：真实内存 Repository 回归覆盖简繁中文/英文混排、大小写与同音等值、四页拼接、搜索、数字/自定义顺序；文件数据库双连接验证函数注册。后端完整测试/vet、定向 race 和 8 组真实 HTTP 场景通过；30,000 首合成曲目的中间页约 344ms、完整 ID 约 263ms，二者顺序一致（单次本机采样，非性能保证）。证据 `/tmp/songloft-524/{backend-focused,race,perf}.log`、`api-result.json`。
- Seen 1× (2026-10-15)。状态：经验；Android 原机验收与发布状态另行核对。

双客户端中英文 390px 浏览器实测名称升降序、艺术家排序、后端偏好保存及重新进入恢复通过，页面异常为零；证据 `/tmp/songloft-524/{flutter-browser,lynx-browser,validation}.json`。浏览器验证不替代 Android 真机验收。

### PLUG-001：插件版本兼容性需要核对更新入口的比较规则

- 范围：插件清单校验、服务端更新检查与安装、Flutter/Lynx 插件商店及 GitHub 发现页。
- 证据：2026-10-14，为 [songloft-org/songloft#495](https://github.com/songloft-org/songloft/issues/495) 准备补丁版时，先核对构建器与服务端便拟使用 `v2026.10.14.1`；用户要求继续核对完整升级链路后，发现各入口并不统一。主仓库 `6b050ff34c52f8140063e373319692814b030ec0` 的构建器/宿主清单正则接受四段，`CompareVersion` 逐段比较，真实 Repository + HTTP fixture 的 `CheckUpdate`/非强制 `DownloadUpdate` 完成 `2026.10.14 → 2026.10.14.1` 安装；已发布 v2.13.1 的服务端比较实现相同。
- 限制：Flutter `a0b2ae17194dd0a1acdaa7c0050ca4681e119c07`、Lynx `9a92929f5f33efdefecc1a01632cb8270ebdc59b` 的普通插件源比较可识别第四段，但 GitHub 发现页分别调用 `comparePluginVersions` / `compareStableVersions`，严格只接受三段，四段比较返回未知，不显示更新提示。这不是所有插件升级都失败，也不能宣称所有入口均兼容。tag 可带 `v`，清单中的 `version` 必须不带。
- Done right：实际执行 Go 清单/更新/下载/安装链路和两客户端的源码比较函数；三段 `2026.10.15` 在这些比较入口均识别为新版本，本次发布采用该版本，不修改客户端原生升级协议。证据在 `/tmp/songloft-495-20261014/version-upgrade-probe.log`、`version-probe_test.go`、`client-version-probe.dart`。临时 Go 测试已清理，未修改产品代码。
- 规则：发布新版本格式前核对所有相关入口，区分打包/安装可接受与 UI 能否提示更新；不以日期/semver 文案代替实际校验。不能为插件比较直接放宽客户端原生应用升级协议。
- 后续修复：按用户要求改为自动四段日期版本发布，Flutter/Lynx GitHub 发现页采用插件专用三/四段比较，原生应用与最低宿主版本比较仍只接受三段。回归覆盖 `.9 → .10`、跨日、三段与 `.0` 相等，以及更新按钮和对应包安装请求；旧 Lynx 发现页在新增交互用例中显示 Reinstall，修复后显示更新版本。
- 迁移规则：既有 `2026.10.15` 与 `2026.10.15.0` 数值相等，首次迁移从 `.1` 开始；北京时间日期追上前沿用该前缀，下一新日期从 `.0` 开始。构建器、Go 安装链路接受四段不代表旧客户端发现页自动获得该能力。
- Not run：各历史客户端发布包的完整矩阵、真机安装；交互回归不证明已安装旧客户端能提示四段更新。
- Seen 1× (2026-10-14)。状态：经验，当前源码的四段插件比较已统一；历史客户端边界保留。

### FLOW-001：关联 Issue 的修复推送后，主动交付待确认的回复草稿

- 范围：主仓库与子仓库的开发交付及 Issue 沟通。
- 失败：2026-10-13，songloft-org/songloft#495 的修复 [songloft-org/songloft-plugin-miot@1cb1b52](https://github.com/songloft-org/songloft-plugin-miot/commit/1cb1b5214612e9fe611e8d8c61bfa47d5fc2f579) 已推送，v2026.10.14 已发布并同步主仓库 [540bf0c](https://github.com/songloft-org/songloft/commit/540bf0c76f87f08ba54dec1573cf9922126ad68c)，交付却未准备并展示 Issue 回复草稿。用户追问后才明确安排回复，造成额外往返。
- 修复：当前未提交的流程更新，在 AGENTS、AI 流程及 dev-flow 中要求推送后主动展示完整草稿、目标 Issue 和具体评论确认动作；已有适用评论授权直接执行。草稿跟随 CI/发布结果更新，评论与关闭分别授权。
- Done right：用户明确要求回复后，发布说明已[发表并回读验证](https://github.com/songloft-org/songloft/issues/495#issuecomment-6147071915)，说明可用版本、实际验证和真机/时长差异的验收边界。新增「主动草稿 → 确认 → 发表」流程的后续实用验证待补，不能把本次补发视为已验证该完整流程。
- Seen 1× (2026-10-13)。状态：按用户明确要求立即纳入 [关联 Issue 回复](docs/ai-development.md#关联-issue-回复)，不等待经验次数门槛。

### TEST-001：临时目录清理失败要核对后台文件写入

- 范围：Go 插件生命周期、异步字节码缓存与测试临时目录。
- 规则：`TempDir RemoveAll: directory not empty` 不能直接归为环境问题或用延时掩盖；检查测试结束和后台写盘的先后顺序。重跑通过只证明该次检查通过，不代表生命周期竞态已修复。
- 失败：2026-10-14，songloft-org/songloft#518 的父指针提交 [`405e8a0`](https://github.com/songloft-org/songloft/commit/405e8a0f2697bac53c3311567fdca025256335df) 在 [CI 首轮](https://github.com/songloft-org/songloft/actions/runs/38526078645/attempts/1) 的 `TestManager_ReloadPlugin` 清理阶段报错。日志先出现管理器关闭，再出现 `bytecode cached`；本批只改客户端指针，未改 Go 源码。
- 调查与处理：`JSService.Load` 异步执行字节码编译及缓存写入，关闭流程未等待该写盘；证据指向后台写盘与临时目录清理竞态。同一 SHA 本地 `CGO_ENABLED=0 go test -tags dev,lite ./internal/jsplugin -run '^TestManager_ReloadPlugin$' -count=30` 通过；失败作业重跑后 Quality 通过。日志在 `/tmp/songloft-518-{parent-ci-failed,reload-repeat}.log`。本批未修复该后台任务生命周期，后续应补确定性回归与退出等待。
- Done right：保留首轮失败、实际 SHA 与重跑结果；若修复生命周期，验证关闭返回后不再写缓存，再清理临时目录，不把单次重跑当成修复证明。
- 后续证据：v2.13.2 的 `c2ecbf9f924528b75106daa56f1cfe087f91377f` 在 [Release 首轮](https://github.com/songloft-org/songloft/actions/runs/38605138465/attempts/1) 的 `TestManager_ReloadPlugin`、[第二轮](https://github.com/songloft-org/songloft/actions/runs/38605138465/attempts/2) 的 `TestIdleWakeup_HTTPRequestReloadsEvictedPlugin` 均出现关闭后 `bytecode cached` 与临时目录清理失败。2026-10-15 排查确认该 SHA 的 `JSService.Load` 仍用未等待的 goroutine 编译并写缓存，`Stop` / `Manager.Close` 未等待缓存任务；属于同一未修复生命周期问题的后续证据，不增加独立事件次数。日志在 `/tmp/songloft-run-38605138465-{attempt1-failed,failed}.log`；本次只调查，未修复或重跑 CI。
- 修复与验证（2026-10-15）：本次修复在 `JSService.Load` 持锁登记缓存完成信号，后台任务退出时关闭；`Stop` 在无锁等待整个编译及写盘完成后才执行生命周期清理，因此卸载、重载和管理器关闭也会等待。新增 `TestBytecodeCache_ShutdownWaitsForCompletion`，通过日志屏障阻塞真实缓存任务，覆盖 stop/unload/close；用 Go overlay 隔离加载旧 `service.go` 时三项均因提前返回失败，修复后三项通过。Linux amd64 / Go 1.26.0 / Node 22.17.1，基线 `3bbea95fa9eba7519eed1e4e000123923d78e3b4` + 本次工作树：`CGO_ENABLED=0 go vet -tags dev,lite ./...`、`CGO_ENABLED=0 go test -tags dev,lite ./...`、`node --test scripts/tests/*.test.mjs` 全通过；新回归与上述两项原失败测试重复 30 轮通过，同组 `CGO_ENABLED=1 go test -race -tags dev,lite` 通过。证据在 `/tmp/songloft-cache-{before,regression,repeat,all-tests,vet,scripts,race}.log`。Not run：各原生平台实机验证；本次未修改客户端或 API。
- Seen 1× (2026-10-14)。状态：经验，本次提交修复缓存任务的停止等待；远端构建结果另行核对同一 SHA。

### TEST-002：并发事件回归必须同步请求就绪与回调完成

- 范围：Go / QuickJS 入站 WebSocket 与挂起 HTTP 请求的集成测试。
- 失败：2026-10-15，songloft-org/songloft#520 的指针提交 `8252cb762e8363283a860c3a091748a0aadb4b02` 在 [CI 首轮](https://github.com/songloft-org/songloft/actions/runs/38670932842/attempts/1) 的 `TestInboundWebSocketHostEventDeliveredDuringHTTPRequest` 返回空事件列表；本批没有修改运行时代码。本地 `CGO_ENABLED=0 go test -tags dev,lite ./internal/jsplugin -run '^TestInboundWebSocketHostEventDeliveredDuringHTTPRequest$' -count=30` 也复现同一失败。测试用固定 100ms 推断 HTTP 已清空列表，再以 500ms 定时器返回，未同步真正的请求开始与 close 回调。
- 规则与修复：使用 WebSocket `socket-ready` / `http-started` 消息建立先后顺序，HTTP Promise 由 close 回调记录事件后完成；Go 侧设置读与请求截止时间，只用于失败收敛，不把延时当同步。仅调整测试，未改运行时。
- Done right：修复后目标用例重复 30 轮、`CGO_ENABLED=0 go test -tags dev,lite ./...` 和 `go vet -tags dev,lite ./...` 通过；Go overlay 隔离删去 close 事件记录后，用例按预期因只收到 `message:ping` 而失败。基线 `9b5ffd96cdd156cfd12b170a6df02eff5aa0f5f1` + 本次测试工作树，Linux amd64 / Go 1.26.0，日志 `/tmp/songloft-520-followup/parent-{ci-failed,websocket-repeat,websocket-fixed,websocket-negative,tests-fixed,vet-fixed}.log`。最终提交与 CI 另按对应 SHA 核对。
- Seen 1× (2026-10-15)。状态：经验。

### DOCS-001：自动侧栏必须固定扫描根并显式排除依赖目录

- 范围：`docs/.vitepress/config.mts` 的自动侧栏及 LLM 文档索引。
- 证据：2026-10-15，基线 `8252cb762e8363283a860c3a091748a0aadb4b02` 的 `path: '.'` 从仓库根启动时混入子模块与依赖，运行中的 `/@siteData` 返回 7,497,742 字节；从 `docs` 构建也会因 `node_modules` 未被默认排除产生 `No matching file found for sidebar link`。
- 规则与修复：插件 1.7.0 用 `join(process.cwd(), path)`，不是 `resolve`，不能直接传绝对路径；用配置文件的 `import.meta.url` 定位 docs，再转为当前目录相对路径。递归仅使用显式 `ignoreList`，因此同时列出依赖、构建、静态资源及插件原有排除目录，不屏蔽告警。
- Done right：根目录执行 `node docs/node_modules/vitepress/bin/vitepress.js build docs`，缺失侧栏链接警告归零；在 `docs` 启动 dev 后站点数据降至 95,743 字节。Docker Chrome 实际点击开发版及构建产物的中英文侧栏、语言链接和移动菜单，采集到的 66 个侧栏链接经 HTTP 均返回 200。证据：`/tmp/songloft-sidebar-WVrz5I/` 中的构建日志、运行时数据、浏览器记录及截图。
- 边界：构建包体积警告仍存在；编辑配置触发插件热重启时遇到 MiniSearch 重复索引，冷启动验证正常，本次未修复热重启。Not run：单元测试和类型检查，本次采用构建及真实运行验证。
- Seen 1× (2026-10-15)。状态：经验；扫描范围修复在本次未提交工作树。

### RELEASE-001：跨仓库发布必须按「子仓库 tag 先推送、gitlink 后落地、父仓库最后」的顺序

- 范围：`scripts/release-all.sh`、三个仓库的 `bump-version.sh` 统一契约、父仓库 gitlink 提交。
- 规则：父仓库 bump 脚本要求干净工作树，因此两个子模块指针必须先用独立 commit 落地；gitlink commit 必须用 pathspec 限定（`git commit -m ... -- clients/player clients/player-lynx`），否则 staged/无关改动会被裹带。链式解析依赖「stdout 末行 = v<版本>、日志走 stderr」的固定契约。
- 证据：2026-10-15，基线 `9d008b8`。旧版三个脚本参数与行为各异（Flutter tag 冲突可覆盖、父仓库无预检），无法安全编排；统一为 Lynx 严格契约后由 `scripts/tests/release-all.test.mjs` 夹具（本地 bare remote + stub）锁定顺序、脏树中止、失败即停、dry-run 零写入与 gitlink 隔离；`scripts/tests/bump-version.test.mjs` 覆盖预检与 `--no-push` 本地路径。Lynx 既有 `pnpm run test:release` 77 项通过。
- Done right：真实仓库 `--dry-run` 验证三脚本计划输出与预检（脏子模块在调用任何发布脚本前被拦截）。推送 tag 触发各 CI 属发布动作，另行授权；本条不证明真实发布链路。
- 同日交互补证：`190c32c1768a88678edea3de5b1b94c40108c95d` 编排捕获 stdout，而 Lynx `0de993ff272ee29df96c8401b46df56256646438` 将计划/提示写到 stdout，空回车取消还退出 0，导致误跳过继续。旧实现下新增的 5 项 Lynx 流/取消回归和 9 项编排版本输出回归均失败；本次修复把 Lynx 提示移至 stderr、取消退出 1，并在编排端校验三个版本结果。主仓库 31 项脚本测试与 Lynx 81 项发布工具测试通过，PTY 在真实命令替换下验证回车中止与 yes 本地发布。日志 `/tmp/songloft-release-{all-before,lynx-before,parent-suite,lynx-suite}.log`、终端证据 `/tmp/songloft-release-terminal-result.json`；不增加同日 Seen。本次未运行真实发布。
- Seen 1× (2026-10-15)。状态：经验。

### RELEASE-002：更新日志必须以上一个已发布正式版为起点，不能只看 tag

- 范围：主仓库 Release 工作流的变更范围、`CHANGELOG.md` 与 GitHub Release 说明。
- 失败证据：2026-10-15，v2.13.2 的 [Release](https://github.com/songloft-org/songloft/actions/runs/38605138465) 在 Quality 失败后遗留 tag；v2.13.3 的 [成功发布](https://github.com/songloft-org/songloft/actions/runs/38693348336) 仍选择 v2.13.2 为起点，导致 v2.13.1..v2.13.2 的 66 条符合现有规则的提交全部漏记（另 5 条非规范提交被配置过滤）。代码已包含在 v2.13.3，遗漏发生在仓库日志与线上说明。
- 规则与修复：本次工作树通过分页 Releases API，仅从非 draft、非 prerelease 且已有发布时间的三段版本中选择当前历史可达的最高版本，排除当前 tag 与 HEAD 同 SHA 的 tag；API 失败直接中止，仅无适用正式版时回退首提交。把遗漏补入 v2.13.3，比较范围修正为 v2.13.1...v2.13.3，不把失败的 v2.13.2 写成已发布版本。
- Done right：基线 `c31806ad51483d7e3c67b6016ed3dd463ecef501` + 本次工作树，Linux amd64 / Node 22.17.1；7 项实际工作流步骤回归中旧实现失败 6 项，首项明确误选 v2.13.2；修复后 7 项及全套 38 项脚本测试通过，actionlint v1.7.12、Prettier 与 `git diff --check` 通过。真实只读查询对 v2.13.3 返回 v2.13.1，对 dev 返回 v2.13.3；提交集合核对确认 80 条、无重复、无遗漏。日志 `/tmp/songloft-changelog-{regression-before,regression-after,scripts,actionlint}.log`。
- Not run：完整后端测试、平台打包及远端工作流运行，本次仅修改发布脚本与文档，工作树尚未提交/推送。
- Seen 1× (2026-10-15)。状态：经验。

### TEST-001：macOS 上有两个与平台绑定的既有测试失败，不得当成回归

- 范围：`internal/services` 与 `internal/jsplugin` 的扫描/UDP 用例；本机（Darwin/APFS）跑 `go test -tags lite ./...` 的判读。
- 失败证据：2026-10-25，基线 `b094c0a`（工作树无 Go 源码改动）跑全量：`TestScanAndImportDSFWithDefaultConfig` 报 `imported 1 songs, want both .dsf and .DSF`——该用例把 `sample.dsf` 与 `sample.DSF` 写进同一 `t.TempDir()`，macOS 默认 APFS **大小写不敏感**，两个名字是同一个文件（实测 `ls -li` 只剩一个 inode）；`TestNetUDPBind_ReuseAddress` 报 `listen udp4 127.0.0.1:PORT: bind: address already in use`——复用同一 UDP 端口在 Linux 靠 `SO_REUSEADDR` 即可，macOS 需要 `SO_REUSEPORT`，Go 的 `ListenConfig` 不会自动加。
- 规则：在 macOS 本地判定"全量测试是否通过"时，先把这两条作为**环境已知失败**排除，再判断有没有真回归；改动扫描或 UDP 相关代码时才需要处理它们，其余任务不要顺手改测试。
- Done right：本轮验证以 `go test -tags lite ./internal/player ./internal/database ./internal/handlers`（全绿）+ `make check-playback`（全绿）作为播放子系统的判据，并显式记录这两条 `Not run/环境失败`。
- 边界：CI 跑 Linux，两条用例预期通过；本轮未在 Linux 复跑确认。
- Seen 1× (2026-10-25)。状态：经验。

## 条目格式

```text
## 稳定编号：一句话规则
范围：仓库/模块/平台
失败：owner/repo#编号、commit SHA、日期、行为与后果
修复：commit SHA、验证对象与实际结果
Done right：正确示例及证据；没有时写待补
Seen N× (YYYY-MM-DD, YYYY-MM-DD)
状态：经验 / 升级候选 / 已升级（规范位置）
```

### AIRPLAY-001：握手 200 与播放状态不等于真实出声

- 范围：旧版 RAOP 输出；基线 `708ec132` 加未提交工作树，无关联 Issue。
- 证据：2026-10-26，EDIFIER 9EC4 广播 et=0,1 且无 pk。明文 ANNOUNCE 返回无 CSeq 的空 200，界面显示播放而用户多次确认无声。采用旧版公共 RSA 密钥封装 AES 会话、修正 CBC 尾部不填充后，用户明确确认 Roomtone 出声。
- 规则：按协议能力选择握手，不将缺少 pk 当作无需加密；校验响应 CSeq，传播 Open/Start 错误。听感验收必须独立于协议状态。暂停推送输出要结束其会话，恢复时间轴必须扣除已播放位置。
- 正确验证与边界：[本机记录](docs/airplay-local-validation-20261026.md)。定向后端回归通过；仅 9EC4 指定播放经用户确认，其他设备与多房间同步不能外推。
- Seen 1× (2026-10-26)。状态：本地修正，未提交、推送或发布。

### AIRPLAY-002：能解码与首次出声不等于连续流可靠

- 范围：RAOP 分包、重传、控制会话与前端区域音量状态；基线 `708ec132` 加未提交工作树。
- 证据（2026-10-27）：用户报告断续与转移后的设备不存在。旧发送端把 882 采样切成 352/352/178，与协商帧长不一致；未处理重传。恢复旧分包的 overlay 在新回归下按预期报第 3 包短包。前端日志是转至 9764 后仍 PATCH 原 9EC4 成员（404）。
- 修正：跨帧攒满 352、原始加密包缓存与重传、RTSP 保活；区域/成员变化清理音量状态与待提交拖动，异步回执检查代次。连续 441 包经回环、解密和 FFmpeg 解码逐字节还原输入。
- 验证与边界：[流验证记录](docs/airplay-stream-validation-20261027.md)。用户要求不再测试播放，本轮仅离线与假接收端验证；未确认真实网络丢包或最终听感，不能把测试通过写成卡顿已完全消失。
- Seen 1× (2026-10-27)。状态：本机未提交修正，未推送或发布。

### AIRPLAY-003：校时响应不能等待握手锁

- 范围：RAOP / Cocoon Portable，基线 `708ec132` 加未提交工作树。
- 证据：2026-10-27，Open 持有 s.mu，timing reader 回复一包后等待同锁；旧实现回归在第 2 包超时。真实日志曾完成 SETUP/首个 timing 而无音频，后续报 453/OPTIONS 超时。
- 修正：校时使用独立锁并按连接身份隔离；握手失败释放本方已确认会话，失败 UI 不显示绿色成功链路。四次校时后才返回 RECORD 的假设备及失败 TEARDOWN 回归通过，重复 10 次通过。
- 真机证据：[Cocoon 验证](docs/cocoon-validation-20261027.md)。用户授权后确认“有声音且连续”；暂停/恢复再次成功，结束 paused。未覆盖长期/全格式/多房间，不外推。
- Seen 1× (2026-10-27)。状态：本机未提交修正，未推送或发布。


### AIRPLAY-004：新增协议要用线上包契约验证接线与锁边界

- 2026-10-27，b34daad 更新检查发现 V2 timing/resend/sync/Digest 与原 V1 包契约不一致、发现信息未透传、屏显请求持有音频锁；RAAT 同步反控还会堵住自己的响应读循环。
- 修正：完整传输身份、回环逐字断言、音频锁内仅快照、独立顺序反控队列与未来起播时刻。9 项旧实现对照回归失败，新实现通过，关键回归重复 10 次通过。见 [检查记录](docs/playback-feature-review-20261027.md)。
- Seen 1× (2026-10-27)。状态：未提交本机修正；新协议硬件与精确同步 Not run，保留平台测试限制。


### PLAYBACK-005：替换忙碌区域必须终止旧会话

- 2026-10-28：Load 改队列但 startLocked 因 running 返回，导致转换目标继续旧曲。加载先停止旧运行，并用运行上下文隔离迟到失败/进度/结束回调。旧实现回归超时，新实现 5 次通过，见播放功能复核记录。Seen 1×。

### AIRPLAY-005：mDNS 查询结果不能直接当音频输出

- 2026-10-28：iPad 的 `_companion-link._tcp` 配对服务混进 AirPlay 2 查询结果，被用原始服务名注册成音箱，界面暴露 DNS 转义。查询必须复核服务类型、音频能力和有效 MAC；展示名独立解码，不能充当设备 ID。恢复历史误识别记录时过滤，不删除数据库行。
- 新增旧代码失败的服务类型/设备身份回归，并覆盖 UTF-8 名称、解析 IP 与 V1/V2 合并端口；播放模块测试通过。实际列表已没有配对服务；本轮按用户要求不播放。Seen 1×，经验。

### DEPLOY-001：迁移播放服务必须验证实际解码能力

- 2026-10-28，leonFN 复用上游镜像后 HTTP、数据库迁移和 AirPlay 握手均正常，但裁剪 ffmpeg 不含 s16le muxer，解码退出 234，samples=0。不能以命令存在、版本号或页面 200 代替运行时能力验证。
- 改用完整 ffmpeg，原实际 FLAC 静默解码 1 秒得到 176400 字节双声道 44.1kHz PCM。部署同时核对实际运行二进制与服务脚本；听感等待用户确认，不能外推。飞牛 Compose 变量需从原容器解析。容器名可随 Compose 修改：本机包的 cmd/main 从 container_name 读取状态；但必须通过 appcenter-cli stop/start 更新应用管理状态，不能仅 force-recreate 后假定入口仍已注册。2026-10-28 容器 roomtone、镜像 roomtone:leonfn-20261028、应用管理 running 已验证；桌面图标可见性因浏览器工具中止未直接复验。Seen 1×，经验。

### STATS-001：服务端播放必须接通已有插件事件

- 范围：Roomtone 服务端音箱与 Lynx 播放统计，2026-10-29。
- 证据：统计插件只累计 `finish`；PCM / 委派引擎从未向 JS 插件广播完成，Lynx 也只上报 `play`，因此音频成功但统计不增加。
- 修复：引擎自然结束通过依赖回调广播已有 `finish` 契约；组和派对传递同一回调。Lynx 本地播放在实际起播后上报完成，服务端接管的播放由引擎上报。取消、错误、手动切歌不伪装完成。
- 验证：`internal/player/completion_test.go` 覆盖双设备组、自动下一首、最后一首、错误、取消与委派播放；Lynx 队列和 API 测试覆盖去重及完成事件参数。不以测试夹具替代真实音箱验收，本轮未启动音箱播放。
- Seen 1×（2026-10-29）。

### NAS-001：宿主目录存在不代表容器绑定仍然有效


- 范围：leonFN 外接音乐盘、容器播放与日志，2026-10-31。
- 证据：宿主歌曲存在，容器 `/app/music` 却为空；AirPlay 握手成功但 `samples=0`，ffmpeg 报文件不存在。重建容器绑定后同一首歌静默解码成功。不能把随后失效会话的 broken pipe 当成最初的音箱故障。
- 修复：`scripts/leonfn/music_mount_guard.py` 对比宿主与容器目录的设备号和 inode，待真实磁盘挂载后重建绑定；磁盘离线暂停服务保护曲库，仅恢复守护程序暂停的实例，保留用户手动停止。systemd timer 每 30 秒检查，开机启用。播放失败同时关闭会话和元数据循环。
- 日志：单文件 20 MiB / 7 天之外增加全部文件合计 100 MiB 上限，按自然归档顺序淘汰，不删除活动句柄及非本程序文件；Docker 采集日志另限 10 MiB × 3。
- 验证：守护程序 6 项策略测试、日志与引擎回归；现场只做挂载和静默解码检查，没有主动播放音频。
- Seen 1×（2026-10-31）。

### MIX-002：成员延迟必须落实到音频，控制下发不能串行等待

- 范围：DLNA 小爱与 RAOP 书房混合组，2026-11-01。
- 证据：用户确认两台都能暂停，但书房仍先动作约 0.5–1 秒。旧补偿仅改变 Start 参数，分发器保存 delay 却没有使用；暂停先等推送 Stop 返回才发送拉流 Pause。
- 规则：全部成员准备完成后再起播；Pause/Stop 并发下发。推送成员正延迟插入实际 PCM 静音并平移时间戳，负延迟丢采样并压缩时间戳；无缝续曲携带已累计偏移，不能每曲重复插入。RAOP 合成位置校正扣除已插入偏移，避免重复校正。
- 验证：旧实现下逐 PCM 帧延迟与暂停并发回归失败；当前实现通过。新增准备顺序和无缝续曲偏移回归；仅检查 StartedAt 的旧测试不足以证明声学延迟，已改为检查首个非静音 PCM 帧。软件测试和静音实机不能替代用户听音。
- Seen 1×（2026-11-01）。

### CAL-001：持久化成功与运行态应用必须区分

- 范围：组成员校准，2026-11-01。旧 UpdateMember 丢弃 SaveMember 错误，前端可能显示成功但重启丢值。
- 规则：持久化失败返回错误且保持原运行值；持久化成功、重建失败时明确说明已保存但应用失败。拉流设备下次起播应用校准，反馈只使用实际起播时的补偿，避免保存后提前改变同步目标。
- 证据：新回归模拟磁盘保存失败断言内存不变，复建 Manager 读取同一存储验证保留值；控制时间戳与反馈校准回归通过。
- Seen 1×（2026-11-01）。

### CAL-002：把设备特征与场景补偿分开

- 范围：DLNA/AirPlay 校准产品设计，2026-11-01。用户指出书房单独播放不需补偿，手动给每组/每个 AirPlay 配置让编组复杂且容易误用。
- 规则：DLNA 保存其相对延迟特征；分组自动计算最慢参考和成员补差；单独播放为 0；旧组延迟不叠加。设备配置跨重发现与重编组保留。
- 证据：纯策略覆盖单独、精确组、混合组、多 DLNA、默认值和待机；保存失败/重发现/恢复回归通过。声学准确度不由毫秒输入或单测证明。
- Seen 1×（2026-11-01）。

### WAV-001：先检查双标签区块，再判断是否真的丢失中文

- 范围：WAV 标签读取，2026-11-01。真实文件的 LIST/INFO 是 ASCII 问号，但小写 id3 区块内仍有正确 UTF-16 中文；只匹配大写 ID3 的读取器忽略了它。
- 规则：兼容已存在的 ID3/id3 区块写法，优先用同文件原有标签恢复展示，不用网络刮削结果掩盖读取缺陷。回填曲库记录与改写音频文件是不同动作。
- 证据：双标签合成回归旧代码失败、新代码通过；标签库全套及服务/handler/app 回归通过；NAS 原文件只读解析返回正确标题/歌手/专辑。单文件修复核对 SHA-256，不触发整库重导入。
- 依赖：pkg/tag 保持 github.com/hanxi/tag 模块标识，Git 子模块使用 leonzy/tag 的兼容修复；上游源保留为 upstream。
- Seen 1×（2026-11-01）。

## DSP-002：手动衰减与 EQ 防削波补偿分开保存

- 2026-11-01，书房低音量档位跨度过大，用户把十段 EQ 都设为 −6 dB 缓解。Lynx 可编辑 preamp，但 HTTP 保存会重算并覆盖；关闭 EQ 的服务端 PCM 链仍读取旧频段，界面开关与实际处理不一致。
- 新增每台推流音箱的 attenuation_db（0..24 dB），preamp 只读派生，关闭 EQ 时保留手动衰减、频段改为平直；预设与频段复位保留衰减，旧客户端省略字段也保留。保存失败不修改实时内存。DLNA 直拉和尚未执行 EQ 的本机客户端拒绝该设置，避免假成功。
- 旧实现两个回归分别因独立衰减被判 flat、前级增益仍为 0 而失败。新测试验证真实 PCM 振幅、同组隔离、重复保存、兼容旧请求、组合防削波、信号路径及保存失败。Linux 容器播放器和 pipeline 全套通过；Windows 全套的既有 TestStalledSinkDoesNotBlockOthers 调度失败如 PLAY-009 所述，未据此修改无关分发器。未进行音箱听感测试。Seen 1×。


### DTS-001：多声道必须验证真实解码样本，不能只测路由表

2026-11-02：DTS-ES 6.1 真实文件揭示 `asplit` 的立体声 `aformat` 分支会把格式约束传播到共享解码，导致离散声道提前丢失；7.1 PCM 常量路由测试没有暴露该问题。使用显式 `aresample` 输出转换隔离约束，并对七个源声道逐样本比较独立原生解码；缺失声道必须静音，普通设备的 FFmpeg 标准立体声混音必须保持一致。内部总线宽度同时贯穿帧切分、交叉淡化与预取格式校验，不能改变音箱协商格式。Seen 1×。

### JS-TEST-001：异步注册的断言等待实际注册状态

2026-11-02：发布检查在插件重载后立即断言已注册而失败。公开的 lyrics/covers 注册辅助方法发起桥接调用但不返回 Promise，LoadPlugin/HTTP 返回不等于桥接副作用全部完成。生命周期测试应有界等待两个提供者的实际状态，保留注册、显式注销、重载和禁用的完整断言；不能固定 sleep 或删除断言。修正用例在 Windows 与 Linux 容器均连续 20 次通过，没有修改插件运行时。Seen 1×。

### OUTPUT-CHANNEL-002：拉流输出也必须验证实际声道表示

2026-11-22：混合组原先只给推送输出开放声道选择，DLNA/Web 自拉流不会经过 PCM 分发器。修复必须贯通成员设置、加载命令/签名 URL、声道隔离缓存和 HTTP Range；不能仅解除 UI/API 限制。使用多声道不同采样值验证每个路由、缺失声道静音及默认立体声，Web 还需绕过已有立体声离线缓存。延迟校准允许带符号时，数据库约束与 UI/API 一并迁移，组内换算成非负补偿，单机仍不补偿。Seen 1×。

### CUE-PLAYBACK-001：分轨时间边界必须贯通服务端解码链路

2026-12-06：餐厅 AirPlay 输出的曲目 ID 75922 时长 288.53 秒，服务端进度已超过 3100 秒、队列仍在第 0 项。SongService 保留 CUE 起止字段，但 TrackResolver 和 PCM 解码器没有接收，导致整张 CDImage 连续播放而元数据不切换。把 CUE 标记、源内起止时间贯通到 Track；解码使用源起点加曲内续播位置，并限制当前分轨剩余时长。尾轨缺省终点回退扫描时长，越界续播直接 EOF；普通文件不按可能不准的标签时长截断。真实 PCM 常量夹具覆盖首曲、第二曲、续播、尾轨、越界和普通文件；真实 FFmpeg＋内存假 sink 引擎回归验证三首切换及曲目回调。未向音箱播放测试。Seen 1×。

- 同日继续核查：4,525 首 CUE（WAV 2425、FLAC 1920、APE 141、DTS 39）无非法边界；各格式两首实文件静默解码均成功。DLNA 已有分轨路径，但 packet copy 测试分别多输出 WAV 956、FLAC 1980 个采样帧，改为解码按样本截取、6 位小数时间及带版本的 CUE 缓存。旧缓存不能复用。DLNA 委派下一首还暴露“游标已到第二首、song_id/进度仍为第一首”的中间快照，准备下一首前原子重置 transport。新增回归在旧实现失败，修复后通过；前端将真实区域事件与歌词跟随订阅组合验证播放条/全屏/队列的共同投影和歌词位置。
