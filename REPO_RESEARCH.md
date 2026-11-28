# R0 仓库调研报告

## 1. 范围、证据等级与结论

本报告对应 R0：对 `C:/Users/wuxi3/Desktop/musme-fidelity-research` 中 25 个已克隆仓库做**只读源码与许可证调研**，为后续选型提供可复核依据。调研快照取自 `repository-metadata.json`（采集时间为 2026-11-28 03:49:42–03:50:15 UTC），并重新核对了每个工作树的当前 HEAD。

R0 阶段只新增本报告，没有修改源码、依赖、Git 状态或其他报告；R1/R3 的后续执行证据单列于第 6 节，不回填成 R0 的实测结果。

证据分为四层，不能混用：

1. **R0 源码审阅**：25 个仓库均为 `--depth 1 --single-branch --filter=blob:none` 的浅克隆；`git rev-parse HEAD` 全部与 `commit_record.sha` 一致，`git rev-parse --is-shallow-repository` 全部为 `true`。因此可以核对 pinned HEAD 的当前文件，但不能仅凭浅克隆评价完整历史。
2. **历史 API 快照**：发布日、仓库 `pushed_at`、归档状态等来自元数据中的 GitHub API 响应，不是 R0 实时查询，也不代表发布资产已下载或校验。
3. **先前本地 R1/R3 执行证据**：只引用 `r1/`、`r3/` 已有日志和结果；详见第 6 节。它们不是本次 R0 的重跑。
4. **远程 workflow 定义**：只说明上游打算怎样测试/构建/发布。**本报告没有把任何远程 CI 视为本地通过**，也没有下载 Release 资产。

表中“最新发布”仅指 API 快照中实际存在的 GitHub Release；它不保证等于 pinned HEAD，也不保证该发布由这个提交构建。“未见 Release”不等于项目没有其他分发渠道。维护证据同时列出 pinned HEAD 日期与仓库推送日期；推送可能发生在未检出的分支，不能据此声称默认分支 HEAD 已包含那些改动。

### 选型结论

- **可进入有条件集成评估**：gominiaudio（纯 Go Windows COM/WASAPI）、venuta 的独立 Rust 组件、libebur128、r8brain、Gonum；各自都有明确的构建、稳定性或许可证前置条件。
- **仅架构/算法参考或独立工具**：hifiplayer、WaveFlow、astra、blackomega、miniaudio、go-wca、simpleaudiospectral、CamillaDSP、xiph/flac CLI、FFmpeg、AutoEq、Chromaprint `fpcalc`、FeatherW8-CLI。
- **不推荐**：soul-player（维护暂停且 AGPL）、Dextromethorphan（未见许可授权）、AudioAuditor（验证与维护负担大）；malgo 不满足无 cgo 目标。
- **choon 是直接候选但必须先做 AGPL 合规评估**：独立进程/sidecar 不自动免除 AGPL 义务。
- **纯 Go 不等于自动获得 Windows 独占模式的任意格式**：R1 已证明 gominiaudio 可能静默回退，必须比较请求格式、客户端格式和内部格式。

## 2. 25 仓库总表

路径均相对于 `C:/Users/wuxi3/Desktop/musme-fidelity-research`。链接只使用元数据记录的真实上游地址。

| # | 仓库与上游 | pinned HEAD（40 位） | 源码许可 | 最新有证据的 GitHub Release | 维护证据：HEAD 日期 / API pushed_at | 采用结论 |
|---|---|---|---|---|---|---|
| 1 | [players/hifiplayer](https://github.com/ashenjay/hifiplayer) | `2d5dd691f775d3cb34a2402a27cbc891b57d19ab` | GPL-3.0 文本 | `v1.3.4`，2026-10-31 | 2026-10-31 / 2026-10-31 | GPL，仅架构参考 |
| 2 | [players/WaveFlow](https://github.com/InstaZDLL/WaveFlow) | `f99194ce442a694cb69a4a95eeeeeaa142346c6d` | GPL-3.0-only | `v2.4.0`，2026-11-25 | 2026-11-26 / 2026-11-28 | GPL，仅架构参考 |
| 3 | [players/venuta](https://github.com/venuta-lab/venuta) | `d04fd66c8953dd3cf4400060f4fc28177c6e0728` | MIT | `v0.4.2`，2026-10-23 | 2026-10-23 / 2026-10-24 | 独立编译 Rust 组件候选 |
| 4 | [players/soul-player](https://github.com/soulaudio/soul-player) | `9542e086bdc6122dd2cf4b60278e98b47ec102a0` | AGPL-3.0-only | `v0.1.18`，2026-03-16 | 2026-06-30 / 2026-06-30 | 不推荐；已暂停维护 |
| 5 | [players/astra](https://github.com/Boof2015/astra) | `947ec5b019da2a36582c662b083a04c480257e78` | GPL-3.0-only | `v0.8.0-beta`，2026-10-07 | 2026-10-04 / 2026-11-23 | GPL，仅架构参考 |
| 6 | [players/Dextromethorphan](https://github.com/moonnomi/Dextromethorphan) | `db6228e1229f5cc9df637e3251a7143a54d39c34` | 未见许可；API 为 null | 未见 Release | 2026-08-28 / 2026-09-18 | 不推荐 |
| 7 | [players/blackomega](https://github.com/bonezuk/blackomega) | `697e4719f93b0bb0ac7401711bf3393953ddcb55` | BSD-3-Clause | 未见 Release | 2026-08-08 / 2026-11-27 | 架构参考 |
| 8 | [players/FeatherW8-CLI](https://github.com/lemitz/FeatherW8-CLI) | `7f27d8931a0e9da609950644eaeb46469d6c19f2` | MIT | `v1.3.0`，2026-10-31 | 2026-11-03 / 2026-11-02 | 可选独立工具 |
| 9 | [backends/gominiaudio](https://github.com/intermernet/gominiaudio) | `e0269a31f466daeb646817ee1a320c14d984c42e` | BSD-3-Clause | 未见 Release | 2026-10-06 / 2026-10-06 | 有条件纯 Go Windows 后端候选 |
| 10 | [backends/malgo](https://github.com/gen2brain/malgo) | `2e783f135ce0968c10006669ad5def0ac968e59a` | Unlicense | 未见 Release | 2026-11-14 / 2026-11-14 | 不推荐用于无 cgo |
| 11 | [backends/miniaudio](https://github.com/mackron/miniaudio) | `877ea4a7c2601c7b0f2a44e83dfac42e6470fea6` | Unlicense 或 MIT No Attribution，二选一 | `0.11.26`，2026-10-31 | 2026-10-31 / 2026-11-24 | 架构参考/独立 oracle |
| 12 | [backends/go-wca](https://github.com/moutend/go-wca) | `58de4ec60c0c252849957ed2d3c57187161cfe9a` | MIT | `v0.1.1`，2017-08-02 | 2023-03-04 / 2024-07-15 | 可选低层工具 |
| 13 | [analysis/choon](https://github.com/tetra-fox/choon) | `1674dd18b1495ed1fa7012a51fcef3a64843e23d` | AGPL-3.0-only | `v0.2.0`，2026-11-23 | 2026-11-25 / 2026-11-26 | 法务审查后的直接候选 |
| 14 | [analysis/flaccheck](https://github.com/dasunNimantha/flaccheck) | `f9b011ce80512d8e23f106e0abd28b8d3f8580ce` | MIT | `v0.1.2`，2026-07-04 | 2026-08-19 / 2026-11-27 | 可选离线检测器 |
| 15 | [analysis/simpleaudiospectral](https://github.com/fishingpvalues/simpleaudiospectral) | `5ff6dd0ba864b3319ef7f197d21e7f9ea90dc90c` | MIT | `v0.0.10`，2026-11-12 | 2026-11-12 / 2026-11-12 | 方法学参考 |
| 16 | [analysis/AudioAuditor](https://github.com/Angel2mp3/AudioAuditor) | `e386857b1d6bb0a7d852a1c44f2883a520c2c376` | Apache-2.0 | `V2.0.0`，2026-08-14 | 2026-08-17 / 2026-11-12 | 不推荐 |
| 17 | [audio-tech/flac](https://github.com/xiph/flac) | `59fa3402cb19b6b7c85b916f138cfb03c7b27504` | libFLAC：Xiph BSD 型；CLI：GPL；文档：GFDL | `1.5.0`，2025-02-11 | 2026-10-28 / 2026-10-28 | 原生库候选；GPL CLI 另用 |
| 18 | [audio-tech/flac-test-files](https://github.com/ietf-wg-cellar/flac-test-files) | `aa7b0c6cf32994c106ae517a08134c28a96ff5b2` | CC0-1.0 | 未见 Release | 2023-08-03 / 2024-03-27 | 仅测试语料 |
| 19 | [audio-tech/FFmpeg](https://github.com/FFmpeg/FFmpeg) | `b34f7f33f3ff4f1794cdacc9edaecc7979a3ca16` | 默认 LGPL-2.1+；`--enable-gpl` 后含 GPL-2+ 组件 | 无 GitHub Release；上游另有发布流程 | 2026-11-28 / 2026-11-28 | 独立本地 oracle |
| 20 | [audio-tech/libebur128](https://github.com/jiixyj/libebur128) | `1f3fc73c9526c462405613e4fedca5d0f9fad9fc` | MIT | `v1.2.6`，2021-02-14 | 2026-11-19 / 2026-11-20 | MIT 原生响度候选 |
| 21 | [audio-tech/r8brain-free-src](https://github.com/avaneev/r8brain-free-src) | `5792291ad66b04e87fd61a3d92606214632c6cfc` | MIT | 未见 Release | 2026-11-11 / 2026-11-11 | 需可复现 DLL 来源的原生候选 |
| 22 | [audio-tech/AutoEq](https://github.com/jaakkopasanen/AutoEq) | `7ae0f56d53074872b028649617a22bbb4232feb7` | MIT | 未见 Release | 2025-07-20 / 2026-11-05 | 可选离线 EQ 生成 |
| 23 | [audio-tech/camilladsp](https://github.com/HEnquist/camilladsp) | `05e9cfcdf43c0dfe078ed3feb8af4c8bd701fd74` | GPL-3.0-only OR MPL-2.0 | 最新为预发布 `v5.0.0-beta.2`，2026-10-18；最新稳定 `v4.1.3`，2026-04-09 | 2026-04-09 / 2026-11-27 | DSP/架构参考 |
| 24 | [audio-tech/chromaprint](https://github.com/acoustid/chromaprint) | `3b38c100022bdfb49be7797c4828a476f1621d55` | 自有源码 MIT；含 FFmpeg 部分 LGPL-2.1；整体按 LGPL-2.1 看待 | `v1.6.2`，2026-10-15 | 2026-10-15 / 2026-10-15 | 可选独立 `fpcalc` |
| 25 | [audio-tech/gonum](https://github.com/gonum/gonum) | `704eec13148f3e0cdcc530a7b5fda6855a12670c` | BSD-3-Clause | `v0.17.0`，2026-01-10 | 2026-11-17 / 2026-11-17 | 纯 Go 数值候选 |

## 3. 逐仓库证据

以下“测试”均为源树测试资产或 workflow 定义，除明确标注 R1/R3 者外，**未在本地执行**。

### 3.1 播放器

#### 1. hifiplayer

- **许可与选型**：`LICENSE` 是 GPL v3 全文，API 标识为 `GPL-3.0`；本报告不额外推断“-only”或“-or-later”。因此只做架构参考，不复制进无兼容审查的产品。
- **Windows/构建**：README 要求 Windows 10/11 x64、Rust MSVC、Visual Studio C++ Build Tools、Node 20+；`Cargo.toml` 为 edition 2024、WASAPI 0.26.0、Symphonia all features、bundled SQLite，并 patch 到本地 `vendor/librespot-connect`。ASIO 使用直接驱动访问，CHANGELOG 明确“no SDK needed”；原生 DSD 仍依赖 DAC 的 ASIO 驱动能力。Tauri 发布 workflow 仅 Windows、手动触发、Node 22、草稿 Release。
- **入口**：`src/main.rs`、`src/lib.rs`、`src/player.rs`、`src/engine.rs`、`src/output/wasapi_out.rs`、`src/output/asio/{mod.rs,ffi.rs}`、`app/src-tauri/src/main.rs`。`wasapi_out.rs` 实际探测容器/有效位组合并处理 buffer 对齐、设备占用、独占被拒绝等错误；`engine.rs` 规划 PCM/native DSD/DoP/转换路径。
- **测试与风险**：`.github/workflows/ci.yml` 定义 Windows 上 `cargo test --workspace --release --locked`；`examples/player_test.rs` 等更像手工/示例验证，不能当作已运行证据。风险包括 GPL、本地依赖 patch、Windows 驱动差异、流媒体功能面和原生 DSD 硬件门槛。

#### 2. WaveFlow

- **许可与选型**：根 `LICENSE` 及 `src-tauri/crates/{app,core}/Cargo.toml` 均明确 GPL-3.0-only；仅架构参考。
- **Windows/构建**：Tauri 2 + Rust workspace；core 的默认 Opus feature 通过 bundled libopus 需要 CMake，playback 还引入 C++ time-stretch 编译。workspace 对 `glib-0.18.5`、`smb2-0.39.0` 使用本地 patch。release workflow 覆盖 Windows NSIS/MSI、Linux、macOS，Windows 签名/更新涉及 SignPath 和密钥；CI 规定 Rust 1.100.0。
- **入口**：`src-tauri/crates/app/src/lib.rs`、`crates/core/src/lib.rs`、`crates/plugin-sdk/src/lib.rs`、`crates/syncedlyrics/src/lib.rs`；app 启用 core 的 sqlite/plugins/playback/musicbrainz 等 feature。
- **测试与风险**：大量 `src-tauri/crates/app/src/audio/**/tests.rs` 等测试模块；CI 定义 `cargo test --manifest-path src-tauri/Cargo.toml --workspace` 及另一组排除主包的运行。风险为 GPL、Tauri/Node/CMake 重量级依赖、Wasmtime/Cranelift、签名供应链和 patch 维护。

#### 3. venuta

- **许可与选型**：workspace `license = "MIT"`。`crates/engine` 与 `crates/player` 都 `publish = false`，表示不发布到 crates.io，**不是没有许可**。可作为独立编译、保留 MIT notice 的 Rust 组件候选，不宜假设能直接作为普通 crates.io 依赖引入。
- **Windows/构建**：edition 2024、Rust 1.90；player 使用 WASAPI 0.19、Windows COM/MMCSS API 和 `symphonia-adapter-libopus`，后者需要 CMake。release workflow 仅 Windows x64 NSIS，Node 24/pnpm 10，包含更新签名、SHA-256 和 provenance attestation；SignPath 是否启用取决于组织变量。
- **入口**：`app/src-tauri/src/main.rs`、`crates/cli/src/main.rs`、`crates/engine/src/lib.rs`、`crates/player/src/lib.rs`、`crates/player/src/wasapi_out.rs`、`crates/player/src/wasapi_devices.rs`、`crates/audio-check/src/lib.rs`。engine 公开 index/audit/rules/apply/sync 等模块；其文件头仍写 apply“尚未构建”，与模块列表存在成熟度表述不一致，接入前应实际核对。
- **测试与风险**：`crates/engine/tests/`、`crates/audio-check/tests/self_test.rs`、`crates/player/tests/wasapi_hw.rs` 等。没有本地构建/测试证据。风险包括 Opus/CMake、Windows COM 生命周期、广泛可选服务依赖，以及文档与实现成熟度不一致。

#### 4. soul-player

- **许可与选型**：workspace 明确 AGPL-3.0-only。README 首行明确因健康原因暂时停止维护；因此不推荐。源码中有大量模块和测试，不能简单描述为“没有实现”，准确结论是**有相当实现但维护暂停**。
- **Windows/构建**：Rust workspace、Tauri 桌面应用，Symphonia 0.5、cpal 0.17、rubato/r8brain-rs；移动端和固件仍有未完成/禁用项。工作流存在发布构建、音频 E2E/stress 定义，但均非本地执行证据。
- **入口**：`applications/desktop/src-tauri/src/main.rs`、`libraries/soul-audio/src/lib.rs`、`libraries/soul-playback/src/lib.rs`、`libraries/soul-loudness/src/lib.rs`、`xtask/src/main.rs`。
- **测试与风险**：`libraries/` 下测试、`applications/desktop/e2e-tests/` 的 Playwright/音频验证脚本。主要风险是 AGPL、维护停顿、平台完成度不一致；源树测试数量不能抵消维护风险。

#### 5. astra

- **许可与选型**：`package.json` 明确 GPL-3.0-only，较 API 的宽泛 `GPL-3.0` 更精确；仅架构参考。
- **Windows/构建**：Electron 40、React 19、TypeScript、better-sqlite3、ffmpeg-static/ffprobe-static 与 node-gyp 原生模块。Windows 发布固定 `windows-2022`，以避免 VS 版本滚动导致 node-gyp 不识别；先 `npm run rebuild:native`，再验证 `native/build/Release/visualizer_dsp.node`。`out/main/index.js` 是构建产物入口，不是当前源树文件。
- **入口**：源入口 `src/main/index.ts`；原生代码包括 `native/src/playback_engine.cpp`、`native/src/wasapi_exclusive_sink.cpp`、`native/src/spectrum.cpp`；`native/binding.gyp` 定义 addon。
- **测试与风险**：`package.json` 定义 Node/Electron、native DSP、playback state、waveform 等测试脚本，`native/test/` 有 C++ 与 MJS 测试。风险为 GPL、Electron ABI/原生重编译、内置 FFmpeg/ffprobe 的许可与体积、postinstall 失败后退回 fallback 的掩盖风险。

#### 6. Dextromethorphan

- **许可与选型**：仓库根未见 LICENSE，API license 为 null。第三方 notices 或依赖许可不等于项目本身获得授权；在缺乏明确授权前不推荐复制、修改或分发。
- **Windows/构建**：WPF/.NET Windows 应用，Infrastructure 含 WASAPI、DSF/DSD DoP、DST decoder 等模块；属于 Windows 专用技术栈。
- **入口**：`src/Dextromethorphan.App/App.xaml.cs`、`MainWindow.xaml.cs`、`ViewModels/MainViewModel.cs`、`src/Dextromethorphan.Infrastructure/Audio/WasapiAudioEngine.cs`。
- **测试与风险**：`tests/Dextromethorphan.Tests/` 有音频格式、硬件、管线等测试，但未见 GitHub workflow，亦无本地运行证据。核心风险是缺少项目许可，其次是 .NET/WPF 与产品栈差异。

#### 7. blackomega

- **许可与选型**：BSD-3-Clause；可作为 C++/Qt 播放器架构参考。
- **Windows/构建**：CMake 3.10+，根配置引入 Qt6、libxml2、WavPack、gmock，Windows 还引入 ThirdPartyWindows/winsdk。后端覆盖 ASIO、WASAPI、CoreAudio、ALSA，整体构建面较大。
- **入口**：根 `CMakeLists.txt`、`source/CMakeLists.txt`、`source/player`、`source/audioio`、`source/engine`、`source/widget`。
- **测试与风险**：`source/audioio/test/` 有 `AOQueryWasAPITest.cxx`、`AOQueryASIOTest.cxx`、ASIO mock 等测试资产。未见 GitHub Release，也无本地构建证据。风险为 Qt6/CMake/第三方库与 Windows SDK 的组合、源码年代和默认分支 HEAD（2026-08）早于仓库推送日期（2026-11）。

#### 8. FeatherW8-CLI

- **许可与选型**：MIT；作为独立 CLI/参考工具，不作为 musme 核心依赖。
- **Windows/构建**：`src/FeatherW8/FeatherW8.csproj` 目标 `net10.0-windows`，使用 NAudio.Wasapi/Asio/Vorbis 与 Concentus；需要 .NET 10 Windows SDK。ASIO 仍依赖对应驱动。
- **入口**：`src/FeatherW8/Program.cs`、`Core/AudioOutputFactory.cs`、`Core/PlayerController.cs`、`Core/NativeDsdAsioPlayer.cs`。
- **测试与风险**：`tests/FeatherW8.Tests/Program.cs` 是测试工程；已读 `.github/workflows/build.yml` 只构建主项目，不能据此声称测试通过。风险为 .NET 10 工具链、Windows 驱动和独立工具与核心架构的边界。

### 3.2 音频后端

#### 9. gominiaudio

- **许可与选型**：BSD-3-Clause。Windows 桌面路径以 Go syscall 实现 COM vtable，支持 shared/exclusive、IAudioClient3、MMCSS；Android 才使用 cgo。可条件性进入纯 Go Windows 后端集成评估。
- **构建/入口**：`go.mod` 要求 Go 1.27.0，仅直接依赖 `golang.org/x/sys v0.46.0`。入口为 `context.go`（InitContext/Uninit/Devices）、`device.go`、`backend_wasapi_windows.go`、`wasapi_com_windows.go`、`engine.go`、`data_converter.go`、`resampler.go`。`backend_wasapi_windows.go` 文件头仍称 shared-only，但实现含 `exclusive bool` 和独占初始化，应以代码为准。
- **本地证据**：R1 在 pinned HEAD、Windows amd64、Realtek 扬声器上完成 32 次 250 ms 数字静音尝试；init/start/callback 均 32/32，无非零输出。32 个请求中只有 9 个客户端格式与内部格式完全一致。shared 仅 F32 48 kHz 等于该端点 engine mix；exclusive 仅 S16/S24 的 44.1/48/96/192 kHz 精确；S32/F32 请求静默回退。go-wca 独立查询也确认该端点 exclusive S32/F32 不支持。**这是单端点短时结果，不是所有 DAC 的结论。**
- **测试与风险**：源树含 `gominiaudio_test.go`、Linux 集成测试和 `wasapi_exclusive_windows_test.go`；R1 跳过会发出 0.2 振幅声音的 `TestWASAPIExclusive` 后运行了其余测试/vet，并做了 Windows arm64 cgo-free 交叉构建（未在 arm64 运行）。未验证音质、DAC bit-perfect、热插拔、长时稳定、race、回调分配和故障注入。风险还有项目年轻、错误信息丢失精确 HRESULT、回调禁止阻塞/分配、格式回退和 Stop/Uninit 生命周期。

#### 10. malgo

- **许可与选型**：Unlicense，但 `miniaudio.go` 使用 `import "C"` 与 `#cgo`，README 明确要求 cgo；不推荐用于无 cgo。
- **构建/入口**：`context.go`、`device.go`、`miniaudio.go`，示例在 `_examples/playback/playback.go`、`_examples/io_api/`。Windows 需要可用的 C 编译器与 Miniaudio C 实现。
- **测试与风险**：`.github/workflows/build.yml` 在 Windows/macOS/Linux 构建、vet，并仅选择 `TestContextLifecycle|TestDeviceID|TestParseDeviceID|TestDataConverter`；另用 GCC 交叉编译 arm64/riscv64。R1 因 gcc/clang 均缺失，CGO 构建未运行；`CGO_ENABLED=0` 按预期失败。风险包括 C 工具链、全局 callback map/锁、示例在回调中做阻塞 `io.ReadFull` 的隐患；示例未运行。

#### 11. miniaudio

- **许可与选型**：`LICENSE` 提供 Unlicense 与 MIT No Attribution 两种选择，不能简化成“必须署名 MIT”。上游是单头文件 C 库，不是可直接用于 Go 无 cgo 的后端；作为架构与独立 oracle。
- **构建/入口**：`miniaudio.h`、`CMakeLists.txt`；backend/decoder/node graph 由 CMake 选项控制，Windows MSVC/MinGW 等需要 C/C++ 工具链。
- **测试与风险**：`tests/` 包含 conversion、deviceio、filtering、generation、cpp 等 C/C++ 测试；远程 CI 定义多平台/编译器示例与测试。R1 的 Go smoke adapter 需要 cgo，因无 C 编译器未运行；无 cgo 时该 adapter 无文件可编译。风险为原生 ABI、回调变长帧、禁止回调内生命周期调用、跨设备并发初始化限制，以及配置/编译选项对行为的影响。

#### 12. go-wca

- **许可与选型**：MIT，Go 1.13、`go-ole v1.2.6`。是低层 COM 绑定，不提供完整播放、自动重采样/转换或缓冲策略；作为可选查询/诊断工具。
- **入口**：`pkg/wca/IAudioClient*.go`、`IAudioRenderClient*.go`、`IMMDevice*.go`；`_example/RenderExclusiveEventDriven/main.go`、`_example/RenderExclusiveTimerDriven/main.go` 等示例。
- **本地证据与风险**：R1 只实现并运行了无 stream 的 `IAudioClient.IsFormatSupported` 查询，未实现 go-wca 播放流。项目无 tracked tests/workflow，HEAD 日期 2023-03、发布为 2017 年，维护活跃度低。调用者需自行处理 COM、重采样、部分缓冲、取消和错误；示例中的并发/部分写入风险不能因“能编译”而忽略。

### 3.3 分析工具

#### 13. choon

- **许可与选型**：`Cargo.toml` 明确 AGPL-3.0-only。只有完成许可证、分发方式、修改义务和网络交互条款审查后才适合直接候选；拆成 sidecar 或独立进程**不自动豁免**。
- **构建/入口**：Rust 1.95、edition 2024、`unsafe_code = "forbid"`；默认 CLI 无 C 依赖。`testing` feature 才通过 autotools/CMake 构建 LAME/libopus 测试音频。入口 `src/main.rs`；分析实现包括 `src/engine.rs`、`src/grid.rs`、`src/reading.rs`、`src/decode/`、`src/totals.rs`。
- **测试/本地证据**：`src/tests/{engine,grid,hostile,reading}.rs`、`tests/cli.rs`。release workflow 在标签触发时用 Nix `just ci`/`publish-check`，并构建 Windows x64/arm64、Linux musl、macOS。R3 后续已从 clean pinned source `1674dd18b1495ed1fa7012a51fcef3a64843e23d` 执行 `cargo build --locked --release`，得到 `choon 0.2.0`（SHA-256 `060890fe0fa3de82ae94bba8c4d1db5e01290ef06edf41cb1314993d252fa725`），并将构建日志、源码 HEAD、工作树清洁状态、fixture manifest 与原始输出哈希绑定。独立评分保留 1 个上采样漏报，因此总体为 FAIL；`cargo test --locked` 因缺少 `cmake` 在测试开始前 BLOCKED。**没有完整 choon 测试套件通过的证据**。
- **风险**：AGPL、非常年轻的仓库、检测阈值/语料偏差、软件解码/分析耗时，以及“疑似转码”不等于证明文件来源。

#### 14. flaccheck

- **许可与选型**：MIT；可作为可选独立离线检测器，不把结果直接当成真实性裁决。
- **构建/入口**：Rust workspace（edition 2021），CLI 在 `crates/flaccheck-cli/src/main.rs`，核心在 `crates/flaccheck-core/src/lib.rs`；Symphonia 0.5、rustfft/realfft/ndarray，可选 tract-onnx。release workflow 定义测试/clippy/格式检查及 Windows x64 MSVC、Linux、macOS 构建。
- **测试与风险**：`crates/flaccheck-cli/tests/cli_integration.rs`、detectors 的 `golden.rs`、`dataset_suite.rs`、`ffmpeg_matrix.rs`、testkit 测试。没有本地构建/测试证据。风险包括 ML 模型/版本、FFmpeg 测试依赖、真实音乐误报、语料代表性；CLI 的 scan/benchmark/features/serve 不应默认全部进入核心。

#### 15. simpleaudiospectral

- **许可与选型**：MIT；适合参考谱/转码检测方法，不建议直接作为核心实时组件。
- **构建/入口**：Python >=3.12、NumPy >=2.3；console entry 为 `simpleaudiospectral.server.app:main`，实际源文件 `src/simpleaudiospectral/server/app.py`。`Makefile` 的测试依赖 FFmpeg 与 SoX。release workflow 构建 Linux amd64/arm64 OCI 镜像并加入 provenance/SBOM。
- **测试与风险**：`tests/test_analysis.py`、`test_api.py`、`test_auth.py`、`test_exact.py`、`test_units.py`、`test_verdict.py`。没有本地测试证据。风险为 Python/FFmpeg/SoX 运行依赖、Docker/Linux 倾向、Web 服务攻击面和年轻项目的阈值稳定性。

#### 16. AudioAuditor

- **许可与选型**：Apache-2.0，但不推荐。`AudioQualityChecker.csproj` 为 `net8.0-windows10.0.17763.0` WPF，并排除测试项目编译；外部 FFmpeg/cambia 作为独立进程调用。
- **入口**：`App.xaml.cs`、`Services/AudioPlayer.cs`、`AudioAuditorCLI/Program.cs`。
- **测试与风险**：未见 tracked 测试套件或 GitHub workflow。AI/云/实验性功能、随附外部二进制、Windows WPF 和外部工具版本使独立复现与许可核对负担较大；Apache-2.0 只覆盖本项目，不自动覆盖外部二进制。

### 3.4 音频技术、语料与数值

#### 17. xiph/flac

- **许可纠正**：API 返回 `GFDL-1.3`，不能据此判断库的许可。`COPYING.Xiph` 是 BSD-3-Clause 型许可，适用于 libFLAC；`src/flac`、`src/metaflac` 等程序组件受 `COPYING.GPL` 约束；文档另有 GFDL。采用策略应为**宽松许可原生库 + 单独可选 GPL CLI**。
- **构建/入口**：CMake 项目版本 1.5.0，可控制 `BUILD_PROGRAMS`、`BUILD_EXAMPLES`、`BUILD_TESTING`、Ogg、静态/共享库。公共 API 在 `include/FLAC/stream_decoder.h`、`include/FLAC/stream_encoder.h`；CLI 在 `src/flac/main.c`、`src/metaflac/main.c`。Windows workflow 使用 MSYS2/MinGW、autogen/configure/make/make check 并产出静态 `flac.exe`/`metaflac.exe`。
- **测试与风险**：`tests/` 有大量 C 测试与脚本；历史 R3 使用独立 `fidelityprobe.exe` 对语料做过符合性实验，绑定的是重建前 `c5b80e05…`，不是 libFLAC 上游测试，也不是当前规范探针的结果。风险为库/CLI 许可边界、Ogg 依赖、CMake 配置、原生导出 ABI 与可复现构建。

#### 18. flac-test-files

- **许可与用途**：CC0-1.0；`README.txt` 将语料分为 subset/uncommon/faulty，并说明各自预期。只作测试数据。
- **构建/入口**：无产品构建或 workflow；代表性文件为 `subset/01 - blocksize 4096.flac`、`uncommon/01 - changing samplerate.flac`、`faulty/01 - wrong max blocksize.flac`。
- **历史本地证据与风险**：历史 R3 在 pinned 语料 `aa7b0c6...` 上运行 86 个文件，86 通过、0 失败，`all_pass=true`；subset 64/64 解码到末尾且 MD5 匹配，uncommon 11/11、faulty 11/11 满足“正确解码或明确拒绝”。86 份文件的结果分为 66 份完整解码、9 项 uncommon `INCONCLUSIVE/NOT_DECODED`（4 个流中格式/声道变化文件，以及 32/15-bit、768 kHz、无封装帧流、不可解析起始数据）和 11 份 faulty `CORRUPTED` 明确拒绝，不能宣传为全部可解码。该结果属于 analyzer `0.1.0-r3.4` 的重建前 `fidelityprobe.exe`（SHA-256 `c5b80e05b58844850c7b93605b0e1a7d232bf2d0cfca5f7f0bf2a77cea53ffc1`），不是所有解码器的排名，也不等于完整 FLAC 标准符合性认证。**当前规范探针 `10ba2765…` 的语料结果仍为 `NOT_TESTED`。**风险为语料覆盖有限、预期判定与产品策略相关、需要固定文件哈希。

#### 19. FFmpeg

- **许可纠正**：`LICENSE.md` 说明默认组合为 LGPL-2.1+；只有显式 `--enable-gpl` 才启用 GPL-2+ 组件，`--enable-version3` 可升级许可版本，外部库还会影响最终二进制。R3 只记录 PATH 上 FFmpeg 的 `Lavf62.12.101`/`Lavc62.28.101`，**没有完整 configure 参数，不能证明该本地二进制是 GPL 构建**。本报告据此把先前“local GPL build”修正为“本地独立 oracle，构建许可未证实”。
- **构建/入口**：`configure`、`Makefile`；当前可执行程序源码在 `fftools/ffmpeg.c`、`fftools/ffprobe.c`、`fftools/ffplay.c`，不是旧版仓库根目录。oracle 过滤器包括 `libavfilter/ebur128.c`、`af_astats.c`、`af_loudnorm.c`。
- **测试与风险**：FATE 含 `tests/fate/audio.mak`、`tests/fate/flac.mak`。R3 fixture 脚本调用 PATH 上的 ffmpeg/ffprobe 生成 FLAC、soxr、MP3、clipping/bit-fill 与 ebur128/astats 参考，**不是从 cloned FFmpeg 源码构建的二进制**。风险为完整配置/外链库许可审计、静态/动态链接义务、版本偏差和产品分发边界。

#### 20. libebur128

- **许可与选型**：MIT；可作为原生响度/true-peak 候选。
- **构建/入口**：CMake 3.23+，C 库默认 shared，可改 static；测试/benchmark 需要 C++，queue.h 可使用内部副本。公共 API `ebur128/ebur128.h`。
- **测试与风险**：`ebur128/ebur128-test*.cpp` 覆盖 true peak、malloc failure、性能、pkg-config 等；远程 workflow 覆盖 Windows/Linux/macOS 与 sanitizer。最新 Release `v1.2.6` 是 2021 年，而 pinned HEAD 为 2026-11，说明 master 活跃但标签滞后。没有本地构建证据。风险为原生 ABI/provenance、通道与采样状态、true-peak 模式、CPU/内存和长期版本漂移。

#### 21. r8brain-free-src

- **许可与选型**：MIT；README 另请求文档署名“Sample rate converter designed by Aleksey Vaneev of Voxengo”。可作为原生重采样候选，但必须自行建立可复现构建来源。
- **构建/入口**：主要是 header-only C++，`CDSPResampler.h` 提供 `r8b::CDSPResampler`/`CDSPResampler24`；DLL C API 为 `DLL/r8bsrc.{h,cpp}`。仓库带 Win32/Win64 DLL、import lib 与 benchmark，README 明确随附 DLL 使用 Intel IPP 编译。
- **测试与风险**：`bench/r8brain_test_harness.cpp`、`masstest.cpp`、`snrtest.cpp`、`zerotest.cpp` 等，不是正式 CI 套件；未见 workflow/Release/本地测试。不能把仓库 DLL 当作已独立复现产物分发。风险为 IPP/Ooura/PFFFT/EXTFFT 配置、编译器浮点选项、SSE2/AVX2 ABI、延迟、哈希与构建日志。

#### 22. AutoEq

- **许可与选型**：MIT；仅用于离线 EQ 配置生成，不进入实时核心 DSP。
- **构建/入口**：`pyproject.toml` 版本 4.1.2，要求 Python >=3.8,<3.12，并固定 Pillow/matplotlib/scipy/numpy/soundfile 等版本范围；包入口/实现包括 `autoeq/__main__.py`、`frequency_response.py`、`peq.py`。
- **测试与风险**：`tests/test_autoeq.py`、`tests/test_csv.py`；未见 workflow 或本地测试。仓库 tracked 文件约 7.6 万，包含大量测量/结果数据，pushed_at 新不代表 pinned HEAD 新。风险为 Python 版本约束、测量数据来源/许可、目标曲线主观性、数据体积与结果可重复性。

#### 23. CamillaDSP

- **许可纠正**：API 只报 GPL-3.0，`Cargo.toml` 实际为 `GPL-3.0-only OR MPL-2.0`。若复制代码，需要逐文件/依赖评估并选择可行许可；仅作为 DSP/架构参考。
- **构建/入口**：Rust 1.90、edition 2024；库 `camillalib` 在 `src/lib.rs`，二进制在 `src/bin.rs`，Windows WASAPI 在 `src/wasapi_backend/`，ASIO 为可选 feature。处理核心包括 `src/processing.rs`、`src/pipeline.rs`。publish workflow 构建 Windows 默认/ASIO 可执行文件及 Linux/macOS 变体。
- **测试与风险**：CI 定义多 feature 组合测试。pinned manifest 是 4.1.3，而 API 已有 5.0.0-beta.2，不能把 beta 行为归到 pinned HEAD。风险为许可/依赖兼容、配置和 pipeline 复杂度、ASIO 驱动、版本错配与实时资源分配。

#### 24. Chromaprint

- **许可纠正**：`LICENSE.md` 明确自有源码 MIT，但内含 FFmpeg 的 LGPL-2.1 部分，**整体应按 LGPL-2.1 看待**；分发时还要考虑外部 FFT 库许可。不能当作纯 MIT 库随意静态链接。
- **构建/入口**：CMake 3.10+、C/C++14，默认 shared；需要 FFT backend（FFmpeg/FFTW/KissFFT/Accelerate 等），可选 FFmpeg 重采样。`BUILD_TOOLS=ON` 构建 `fpcalc`，入口 `src/cmd/fpcalc.cpp`；库实现 `src/chromaprint.cpp`、`src/fingerprinter.cpp`。
- **测试与风险**：`tests/main.cpp` 及 src 下 `*_test.cpp`，并包含 vendored googletest/KissFFT 测试。采用为可选独立 `fpcalc`，与指纹数据库/网络服务分离。风险为 FFmpeg/FFT 依赖及许可、原生构建 provenance、指纹版本与数据库兼容。

#### 25. Gonum

- **许可与选型**：BSD-3-Clause、纯 Go 数值包；可候选用于 FFT/DSP/矩阵/统计，但应按需导入子包。
- **构建/入口**：`go.mod` 要求 Go 1.25.9；相关入口为 `dsp/fourier/fourier.go`、`dsp/window/window.go`、`mat/dense.go`、`stat/stat.go`。远程 CI 使用 Go 1.26.x/1.27.x，并覆盖 bounds/noasm/safe tags、386、格式/导入/生成检查。
- **测试与风险**：`fft/`、`dsp/fourier/`、`mat/`、`stat/` 有大量单元/示例测试，但 R0 未运行。风险为 Go 工具链要求、整仓 import 导致二进制膨胀、数值边界与分配/实时性；纯 Go 不自动保证实时性能或跨 Go 版本位级一致。

## 4. 许可证与采用边界

1. **GPL/AGPL 与参考**：hifiplayer、WaveFlow、astra、soul-player、choon 的 copyleft 风险不同；“读架构”与“复制/修改/链接/分发”必须分别审查。choon 的 sidecar 不构成自动豁免，soul-player 还有维护暂停问题。
2. **复合许可**：xiph/flac 必须拆分库与 CLI；Chromaprint 必须整体按 LGPL-2.1 看待并核对 FFT 依赖；FFmpeg 必须按最终 configure/外部库判断，不能用上游默认许可代替实际二进制结论。
3. **原生组件**：libebur128、r8brain、libFLAC 等候选应固定提交、编译器、架构、flags、依赖、导出符号、SHA-256、notice 与构建日志。r8brain 仓库 DLL 使用 IPP，不能冒充自建产物。
4. **独立工具**：FeatherW8-CLI、flaccheck、simpleaudiospectral、AutoEq、Chromaprint、FFmpeg 可保留为离线/独立 oracle；其输出是证据，不是产品真实性的无条件证明。
5. **纯 Go 后端**：gominiaudio 可无 cgo 构建 Windows 路径，但必须监测 requested/client/internal format；go-wca 只提供低层能力，不能替代完整后端。

## 5. 维护与风险判断

- API 快照中 25 个仓库均未归档；“未归档”不等于健康维护。soul-player 有直接暂停公告；go-wca 提交/发布明显更老；libebur128 与 blackomega 存在 HEAD 和 Release/推送时间不一致。
- hifiplayer、venuta、choon 等创建时间较晚、迭代快，功能丰富但长期兼容性与治理证据不足。
- `pushed_at` 可能来自其他分支，AutoEq 的大数据更新也不等于核心 Python 逻辑更新；本报告已同时给出 pinned HEAD 日期。
- 所有 release workflow 都只证明“定义存在”。签名密钥、provenance、SBOM 等步骤没有被 R0 执行或验证。
- Windows 独占模式、ASIO/DSD、IAudioClient3、MMCSS 与具体 DAC/驱动强相关；R1 的 Realtek 结果不能外推为硬件无关的 bit-perfect 保证。

## 6. 可复现性与本地证据

### 6.1 R0 实际执行的只读核对

研究根目录：

```text
C:/Users/wuxi3/Desktop/musme-fidelity-research
```

克隆脚本 `clone_repositories.py` 使用的命令模式为：

```bash
git -c core.longpaths=true clone --depth 1 --single-branch --filter=blob:none <URL> <DESTINATION>
```

R0 对元数据中的每个 `destination` 执行：

```bash
git -C "<DESTINATION>" rev-parse HEAD
git -C "<DESTINATION>" rev-parse --is-shallow-repository
```

结果：25/25 HEAD 与 `commit_record.sha` 完全一致，25/25 为浅克隆。源码/发布/维护证据通过读取 `repository-metadata.json`、`Cargo.toml`、`go.mod`、`package.json`、CMake/项目文件、LICENSE、`.github/workflows/` 及代表性入口/测试文件完成。没有 fetch、pull、build、test 或依赖安装。

元数据采集脚本 `inspect_repositories.py` 的历史命令模式为：

```bash
gh api repos/<owner>/<repo>
gh api repos/<owner>/<repo>/releases?per_page=10
git show -s --format=%H%n%cs%n%s HEAD
git ls-tree -r --name-only HEAD
```

这些命令生成的是 API/源码快照；若重新运行 `gh api`，发布和维护数据可能变化，应另存新快照而不是覆盖本报告依据。

### 6.2 先前 R1：确实执行过的 Windows 后端实验

证据文件：

- `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/results/r1-findings.json`
- `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/results/r1-probe.json`
- `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/results/wca-format-query.json`
- `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/logs/integrations-final.log`
- `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/commands.txt`
- `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/run.sh`
- `C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/run-integrations.sh`

环境为 Windows amd64、Go 1.27.0（`GOTOOLCHAIN=auto`，宿主基础 Go 1.26.4）、Realtek 扬声器、engine mix F32 stereo 48 kHz；gominiaudio HEAD 与本次 pinned HEAD 相同。脚本将 GOPATH/GOMODCACHE/GOCACHE/temp 隔离在 `r1/cache`，主探针使用 `CGO_ENABLED=0 GOOS=windows GOARCH=amd64`。

历史执行入口：

```bash
bash "C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/run.sh"
bash "C:/Users/wuxi3/Desktop/musme-fidelity-research/r1/run-integrations.sh"
```

已验证：probe tests `-count=5`、probe vet/build、go-wca query tests `-count=5`/vet/run、gominiaudio 其余 tests/vet、Windows arm64 cgo-free 交叉构建。完整 gominiaudio 套件未运行，因为会跳过发出声音的独占测试。`CGO_ENABLED=1` 的 r1probe smoke 未链接 cgo 包，因此**不证明 C 编译器可用**。

malgo/miniaudio 的 CGO 构建因 gcc/clang 缺失而阻塞；无 cgo 构建分别因 API 未定义/构建约束排除所有 Go 文件而失败。长时、热插拔、race、回调分配、故障注入、音质/DAC 行为均未测试。上述脚本会重跑设备实验并写 `r1` 产物，不是 R0 只读命令。

### 6.3 R3 证据身份：当前、历史与独立工具必须分开

**当前规范探针**为 `r3/results/fidelityprobe.exe`，SHA-256 `10ba27654a55fd6653abf35c80c45f99c8689dc8586590ef4d16b58b64ec669f`，版本字符串 `0.1.0-r3.4`。它只完成了当前真实库扫描；当前 synthetic fixture 和 FLAC 语料结果均为 `NOT_TESTED`。旧版和当前版共用 analyzer 版本字符串，不能据此把它们当成同一二进制。

- **独立 choon 构建（不属于 musme 探针）**：`r3/results/choon-rebuild.log` 与 `r3/results/choon-run.json` 记录 R3 后续从 clean pinned source `1674dd18b1495ed1fa7012a51fcef3a64843e23d` 执行 `cargo build --locked --release`，绑定构建时 HEAD、工作树清洁状态、日志哈希和可执行文件 SHA-256 `060890fe0fa3de82ae94bba8c4d1db5e01290ef06edf41cb1314993d252fa725`。`choon-validation.json` 的独立 fixture 评分为上采样 11/12，保留 1 个漏报，总体 FAIL；总体 verdict accuracy 因 fixture 短于 choon 的 30 秒门槛而未评分。`cargo test --locked` 因缺少 `cmake` 在测试开始前 BLOCKED，不能记作通过。
- **历史 synthetic fixture/meter 结果**：`r3/results/fixture-validation.json`、原始输出和 `r3/reference/*.log` 绑定重建前 `fidelityprobe-pre-rebuild.exe`，SHA-256 `c5b80e05b58844850c7b93605b0e1a7d232bf2d0cfca5f7f0bf2a77cea53ffc1`。16 个报告、15 个 manifest 项、12 项参与评分；历史 verdict、有效位、位填充、削波、lossy、upsampling 各 12/12。FFmpeg LUFS 最大误差 0.050473，LRA 最大误差 0.019798，sample peak 最大误差 0.000265；True Peak 最大误差 1.180414 dB，未通过 0.2 dB 等价门槛。NumPy 同算法参考误差为 0，但不构成算法独立验证。这些不是 `10ba2765…` 的当前结果。
- **历史 FLAC 语料结果**：`r3/tests/run_conformance.py` 与 `r3/results/flac-conformance.json` 同样绑定重建前 `c5b80e05…`。pinned 语料 86 文件按 harness 策略为 86 pass/0 fail：66 份解码到末尾、9 份 uncommon 明确不支持、11 份 faulty 明确拒绝，不能将 86 pass 解释为 86 份均可解码。这是 fidelityprobe 的判定结果，不是全格式支持声明。**同一运行的 log/json 身份不一致**：`flac-conformance.log` 内嵌 SHA-256 `44bccd24c35ee42eff88d7a036946b245963009bdc8eca5623347c5c1f19eac2`，而 JSON 为 `c5b80e05…`；交付包未保留 `44bccd24…` 二进制，因此不能把两者描述成一次哈希绑定运行。当前规范探针的语料结果仍为 `NOT_TESTED`。
- **历史真实库结果**：`r3/results/real-library-validation-pre-rebuild.json` 绑定 `c5b80e05…`，仅保留历史摘要。其 wall 967.7401118000271 s、CPU 874.59375 s、聚合比 56.92641949236571×、峰值 RSS 16,928,768 bytes，不能替代当前性能测量。

`r3/fixtures/generate.py` 与 `r3/reference/*.log` 使用 PATH 上的 ffmpeg/ffprobe/sox 生成确定性 PCM/转码/削波/位填充样本及 ebur128/astats 参考，不是 cloned FFmpeg 的源码构建。结果文件中的 `Lavf62.12.101`/`Lavc62.28.101` 只识别所用库版本，不识别完整 configure 或许可证配置。

### 6.4 当前规范探针：真实库只读验证

当前证据为：

- `r3/results/real-library-validation.json`，SHA-256 `2e334374554eeb14a4435454f078b62eab20767635f4ca56194fa31cb0114ac9`。
- `r3/results/real-library-probe.stdout.jsonl`，233 行，SHA-256 `240dc973b29c11f4e3065f2bedc92ebfbbc9744908410cbbece7d9e34fc806fa`。
- `r3/results/real-library-probe.stderr`，空文件。
- `r3/tests/run_real_library.py`，SHA-256 `926b190a3e8594e03da3966b294e6d498be6a1b4885fccaf0017acd71e076011`；硬编码原始本机路径，每次运行会重写上述研究结果，不是开箱即用的测试命令。
- `r3/results/real-library-rebuild-run.log`，与当前 JSON 摘要内容相同。

302 个索引项由 233 个 FLAC、50 个 MP3、19 个 M4A 后缀组成。runner 只按后缀选择 WAV/FLAC，实际扫描 233 个 `.flac` 候选、7,886,093,343 bytes；69 个 MP3/M4A 未扫描。magic 识别为 232 个 FLAC 加 1 个不支持输入。状态为 161 `SUSPECT`、1 `INCONCLUSIVE`、49 `CLEAN`、22 `CORRUPTED`；完整性为 210 `DECODED_TO_END`、1 `NOT_DECODED`、22 `DECODE_ERROR`。有效位与位填充的分母均为 232，包含损坏文件的部分解码前缀。

报告总时长 55,089.97956391723 s，其中 4,875.361767857143 s 来自 22 个损坏文件的部分解码；完整解码为 50,214.61779606009 s。计时 wall 为 798.4477009000257 s，CPU 为 799.46875 s，聚合解码/部分音频比为 68.99635317606744×；单文件 elapsed p50/p95/max 为 3.247/5.148/8.637 s。采样峰值 RSS/VMS 为 52,596,736/57,618,432 bytes，20 ms 采样 39,058 次。完整指标、计时边界和谱分析覆盖缺口见 `AUDIO_ENGINE_PERFORMANCE_REPORT.md`。

233 个扫描文件的前后 size、纳秒 mtime、SHA-256 全部一致；打包时另对当前文件与 raw report 的 size、纳秒 mtime、SHA-256 做了只读复核，233/233 匹配。该 PASS 只覆盖 233 个扫描文件，不是全部 302 个索引项，也不是音频完整性全部通过。真实库没有 provenance ground truth，FP/FN 为 `NOT_TESTED`。该 CLI 测量包含哈希、解码、分析和 JSON 输出，不是播放速度、纯解码速度或多任务性能。

### 6.5 后续可执行但 R0 未运行的复核命令

以下仅为建议，**不是本报告中的通过证据**。应使用独立输出目录并记录工具链；不要直接覆盖现有 R1/R3 结果。

```bash
# gominiaudio：明确跳过会发声的上游测试
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go -C "C:/Users/wuxi3/Desktop/musme-fidelity-research/backends/gominiaudio" \
  test -count=1 -skip '^TestWASAPIExclusive' ./...

# go-wca：库本身没有 tracked tests；先确认可编译
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go -C "C:/Users/wuxi3/Desktop/musme-fidelity-research/backends/go-wca" test ./...

# choon：testing feature 会构建 LAME/libopus，需要 C/CMake/autotools 工具链
cargo test --locked --manifest-path \
  "C:/Users/wuxi3/Desktop/musme-fidelity-research/analysis/choon/Cargo.toml"

# libebur128：示例；需 CMake 3.23+，测试需 C++
cmake -S "C:/Users/wuxi3/Desktop/musme-fidelity-research/audio-tech/libebur128" \
  -B "C:/Users/wuxi3/Desktop/musme-fidelity-research/r0-repro/libebur128" \
  -DBUILD_TESTING=ON -DBUILD_SHARED_LIBS=OFF
cmake --build "C:/Users/wuxi3/Desktop/musme-fidelity-research/r0-repro/libebur128"
ctest --test-dir "C:/Users/wuxi3/Desktop/musme-fidelity-research/r0-repro/libebur128" --output-on-failure

# Gonum：按固定 Go 工具链运行相关包，而不是未经记录的全仓测试
go test ./dsp/fourier ./dsp/window ./mat ./stat
```

FFmpeg 的复现必须首先保存完整 `configure` 参数与外部库清单；在未确定目标配置前，不给出一个看似通用、实则可能改变许可结论的“默认构建命令”。libFLAC 的 Windows 复现应沿用并记录 `.github/workflows/msys2.yml` 的 MSYS2/MinGW 环境与参数。

## 7. 后续采纳门槛

1. 先为候选写下许可边界与分发形态，再由法务确认 GPL/AGPL/LGPL 义务。
2. 原生库建立 reproducible build：固定 HEAD、工具链、flags、架构、依赖、产物哈希、notice 和构建日志。
3. Windows 后端在目标 DAC 上分别验证 requested/client/internal format、exclusive/shared、缓冲周期、设备移除、长时稳定与回调分配。
4. 分析工具使用固定语料和 FFmpeg oracle 交叉验证，记录误报/漏报；不得把 `SUSPECT` 或谱图直接升级为“确认假无损”。
5. 只有本地实际运行的命令与日志才能进入“已验证”状态；远程 workflow、Release 标签和 README 声明均保持为待验证证据。
