# TermPlay — Go 终端本地音乐播放器

> **项目代号**: 本文档统一使用 `termplay` 作为 Go module 路径和二进制名占位,实施时可按用户偏好替换(如 `tunes`、`goplay`、`mp` 等)。Go module 路径在初始化时确认一次即可。

## 1. 概要

构建一个功能强大且使用流畅的终端本地音乐播放器(代号 **termplay**),采用 Go 语言实现,基于 Bubble Tea TUI 框架,通过子进程方式控制 `mpv` 播放器,支持本地音乐库的扫描、播放、搜索、播放列表管理等核心功能。

### 设计目标

- **简洁高效**: 终端操作零摩擦,响应迅速
- **功能完整**: 覆盖日常本地音乐播放需求(浏览 / 搜索 / 播放 / 队列)
- **跨平台**: Linux / macOS / Windows 一致体验
- **可配置**: 通过 YAML 配置音乐库路径、主题、键位
- **可扩展**: 清晰分层,后续可加歌词 / EQ / Scrobbling 等

### 已确认的关键决策(来自 Phase 2)

| 维度 | 选择 |
|---|---|
| 功能范围 | **精简核心**: 播放 / 暂停 / 上下首 / 进度 / 音量 / 队列 / 搜索 / 键位 / 主题 |
| 音频后端 | **mpv 子进程控制**(通过 JSON IPC 协议) |
| TUI 库 | **Bubble Tea + Lip Gloss + Bubbles** |
| 音乐库 | **可配置多根目录**,启动时扫描、内存索引 |
| 配置文件 | **YAML**(`gopkg.in/yaml.v3`) |
| 目标平台 | **Linux + macOS + Windows** |

## 2. 当前状态分析

`/workspace` 当前为空白 Go 项目骨架,仅含:
- `README.md`(只有 `# go-app`)
- `LICENSE`
- `.gitignore`(标准 Go ignore)

Go 工具链已就绪:`go 1.25.1 (linux/amd64)`,无 vendor,无 `go.mod`,无现有代码可复用,需要从零搭建项目。

## 3. 架构总览

```
┌────────────────────────────────────────────────────────────┐
│                      Bubble Tea UI 层                       │
│  (App Model + 视图: 库/播放/队列/帮助, 主题与键位分发)        │
└────────────────────────────────────────────────────────────┘
            │                    │                    │
            ▼                    ▼                    ▼
   ┌──────────────┐    ┌───────────────┐   ┌────────────────┐
   │  Library     │    │  Queue        │   │  Player        │
   │  (扫描/索引)  │    │  (播放列表)    │   │  (mpv 控制)    │
   └──────────────┘    └───────────────┘   └────────────────┘
            │                                          │
            ▼                                          ▼
   ┌──────────────┐                            ┌────────────────┐
   │  Metadata    │                            │  mpv 子进程     │
   │  (ID3 标签)  │                            │  (JSON IPC)    │
   └──────────────┘                            └────────────────┘
            │
            ▼
   ┌──────────────────────────────────────────────┐
   │  Config  (YAML 加载 + 路径解析 + 默认值合并)   │
   └──────────────────────────────────────────────┘
```

### 关键设计原则

- **接口驱动**:`Player`、`Library`、`Queue` 都以接口形式定义,`mpv` 实现可以替换或并行
- **并发安全**:TUI 主循环跑在主协程,mpv 事件消费在独立 goroutine,通过 channel 传回 Bubble Tea
- **平台抽象**:`ipc.go` 在 Unix 上用 Unix Socket,Windows 上用 Named Pipe,统一抽象成 `Player.Conn`

## 4. 目录结构

```
/workspace
├── go.mod
├── go.sum
├── README.md
├── LICENSE
├── .gitignore
├── Makefile                         # build / test / lint / run
├── .goreleaser.yaml                 # 跨平台发布配置
├── configs/
│   └── termplay.example.yaml        # 示例配置
├── cmd/
│   └── termplay/
│       └── main.go                  # 入口: 解析参数、加载配置、启动 TUI
└── internal/
    ├── config/
    │   ├── config.go                # Config 结构体、加载/保存、默认值
    │   ├── paths.go                 # 跨平台配置/数据/缓存目录解析
    │   └── config_test.go
    ├── library/
    │   ├── library.go               # Library 接口、内存索引、过滤/搜索
    │   ├── scanner.go               # 多根目录递归扫描
    │   ├── metadata.go              # 标签读取(dhowden/tag)
    │   └── library_test.go
    ├── player/
    │   ├── player.go                # Player 接口、状态机、事件类型
    │   ├── state.go                 # 播放状态(Track / Position / Volume)
    │   └── mpv/
    │       ├── mpv.go               # mpv 子进程管理
    │       ├── ipc_unix.go          # Unix socket 通信
    │       ├── ipc_windows.go       # Windows 命名管道通信
    │       ├── commands.go          # 高层命令(loadfile / play-pause / seek)
    │       ├── events.go            # mpv 事件解析
    │       └── mpv_test.go
    ├── queue/
    │   ├── queue.go                 # 队列:增删改、当前索引、shuffle/repeat
    │   └── queue_test.go
    ├── tui/
    │   ├── app.go                   # 根 Model, 视图切换, 消息分发
    │   ├── keys.go                  # 键位定义与匹配
    │   ├── styles.go                # Lip Gloss 主题
    │   ├── library_view.go          # 库浏览/搜索
    │   ├── player_view.go           # 当前曲目/进度/音量
    │   ├── queue_view.go            # 队列
    │   ├── help_view.go             # 帮助
    │   └── messages.go              # 内部消息类型
    └── logging/
        └── logging.go               # 简单 zap-like 日志包装,带 --debug
```

## 5. 依赖项(`go.mod`)

| 依赖 | 用途 | 版本 |
|---|---|---|
| `github.com/charmbracelet/bubbletea` | TUI 框架 | `v1.3.10` |
| `github.com/charmbracelet/bubbles` | 通用组件(list/viewport/textinput/progress) | latest |
| `github.com/charmbracelet/lipgloss` | 样式与布局 | latest |
| `gopkg.in/yaml.v3` | YAML 解析 | `v3.0.1` |
| `github.com/dhowden/tag` | ID3 / FLAC / MP4 标签读取 | latest |
| `github.com/sqweek/dialog` *(可选)* | 错误对话框(cross-platform) | latest |

> 选型原则: 优先纯 Go 库,避免 CGO 编译复杂度;`dhowden/tag` 是社区最成熟的纯 Go 标签库。

## 6. 详细实现计划

### 阶段 A — 项目骨架与配置(可独立验证)

**目标**: 项目可编译、配置文件可加载、路径解析正确。

1. 初始化 `go mod github.com/<user>/termplay`
2. 创建 `cmd/termplay/main.go`,接受 `--config <path>` / `--debug` / `--version` / `--no-mpv` 标志
3. 实现 `internal/config`:
   - `Config` 结构体:`Library []LibrarySource`、`Theme string`、`KeyBindings map[string]string`、`Player PlayerConfig`
   - 默认值:主题 `default`,库根目录 `~/Music`
   - `Load(path)`: 读取 → YAML 反序列化 → 合并默认值 → 校验路径存在
4. 实现 `internal/config/paths.go`:
   - Linux: `$XDG_CONFIG_HOME/termplay` 或 `~/.config/termplay`
   - macOS: `~/Library/Application Support/termplay`
   - Windows: `%APPDATA%\termplay`
   - 提供 `ConfigPath()` / `DataDir()` / `CacheDir()` 函数
5. 添加 `configs/termplay.example.yaml` 作为示例
6. **验证**:`go build ./...` 成功,`go test ./internal/config/...` 全部通过

### 阶段 B — 音乐库扫描与元数据(可独立验证)

**目标**: 能递归扫描多根目录,提取标签,支持搜索/过滤。

1. `internal/library/scanner.go`:
   - `Scan(ctx, roots []string) (<-chan Track, <-chan error)`
   - 扩展名白名单:`.mp3 .flac .ogg .opus .m4a .aac .wav .wma`
   - 跳过隐藏目录 / `.git` / `node_modules` 等
   - 限制单文件大小(默认 200MB,可配)
   - 可限制扫描深度(默认不限)
2. `internal/library/metadata.go`:
   - 包装 `dhowden/tag` 读取 title / artist / album / album-artist / track-number / duration
   - 失败时回退到文件名(`filepath.Base` 去后缀)
3. `internal/library/library.go`:
   - `Track` 结构体:`Path string`、`Title string`、`Artist string`、`Album string`、`Duration time.Duration`、`TrackNo int`
   - `Library` 内存索引(切片 + 简单 `map[string]int` path→索引)
   - 方法:`Tracks() []Track`、`Search(query string) []Track`、`Filter(predicate)`、`Reload(roots)`
4. **验证**:
   - 单元测试: 给定临时目录,放置 mock 音频文件,断言扫描结果
   - 不依赖 mpv,可独立运行

### 阶段 C — mpv 子进程与 IPC(可独立验证)

**目标**: 启动 mpv,通过 IPC 控制播放、监听事件。

1. `internal/player/player.go`:
   - `Player` 接口:`Play(track) / Pause() / TogglePause() / Stop() / Seek(d) / SetVolume(int) / GetState() State / Events() <-chan Event`
   - `State`: `Track`、`Position`、`Duration`、`Paused`、`Volume`
2. `internal/player/mpv/mpv.go`:
   - 启动参数:`mpv --no-terminal --idle=yes --force-window=no --input-ipc-server=<path> --no-config`
   - 自动检测 `mpv` 在 PATH 中,找不到返回清晰错误
   - 启动后等 IPC 通道 ready(简单重试 + timeout)
3. IPC 通道:
   - **Unix**(`ipc_unix.go`): `net.Dial("unix", socketPath)`,启动前 `os.RemoveAll` 旧 socket
   - **Windows**(`ipc_windows.go`): 用 `\\.\pipe\<random>` 命名管道,客户端 `net.Dial("pipe", name)` (Go 1.20+ 支持)
   - 文件后缀:`*.sock` / `*.pipe`,`os.CreateTemp("", "termplay-*.sock")`
4. `internal/player/mpv/commands.go`:
   - `loadfile(path) / cycle pause / set_property volume N / seek seconds`
   - 通过 JSON 行协议 `{"command": [...], "request_id": N}`,接收响应校验 `error == "success"`
5. `internal/player/mpv/events.go`:
   - 解析 mpv 推来的事件行,重点关注:
     - `property-change`(time-pos, duration, pause, volume)
     - `file-loaded` / `end-file`
     - `idle` / `start-file`
   - 派发到 `Events() <-chan Event`
6. **验证**:
   - 启动 mpv 播放一段 silent 文件(由 ffmpeg 生成,或下载一个免费短音频),断言位置前进
   - Windows 跳过实际测试(沙箱环境),靠代码编译 + 接口测试

### 阶段 D — 队列管理(可独立验证)

**目标**: 维护一个线程安全的播放队列。

1. `internal/queue/queue.go`:
   - 数据结构:切片 + 当前索引 + 模式(normal / shuffle / repeat-one / repeat-all)
   - 方法:`Enqueue / EnqueueAll / Remove / Clear / Next / Previous / JumpTo(i) / Shuffle()`
   - 状态变化发出 channel 事件
2. **验证**: 单元测试覆盖所有边界(空队列 Next 不 panic、Shuffle 后不丢失项等)

### 阶段 E — TUI(Bubble Tea)

**目标**: 完整可交互的界面。

1. `internal/tui/styles.go`:
   - `Default`、`Solarized`、`Monokai` 三套 Lip Gloss 配色(写入配置)
   - 通用组件样式:Title、StatusBar、Selected、Playing
2. `internal/tui/keys.go`:
   - 默认键位(Vim 风格 + 方向键),允许通过配置覆盖:
     - `space` play/pause
     - `n` / `p` 下一首 / 上一首
     - `>` / `<` 音量 +/- 5
     - `←/→` 快退/快进 5s
     - `shift+←/→` 30s
     - `/` 搜索
     - `enter` 播放选中
     - `a` 加入队列
     - `tab` 切换视图
     - `s` 随机播放
     - `r` 单曲/列表循环
     - `?` 帮助
     - `q` / `ctrl+c` 退出
3. `internal/tui/library_view.go`:
   - `bubbles/list` 渲染曲目列表
   - `bubbles/textinput` 顶部搜索栏
   - 状态:所有曲目 / 搜索结果
4. `internal/tui/player_view.go`:
   - 当前曲目、艺术家、专辑
   - 进度条(每秒 ticker 刷新,基于本地估算 + 实际 mpv 事件校正)
   - 音量条、暂停状态图标
5. `internal/tui/queue_view.go`:
   - `bubbles/list` 展示队列,高亮当前播放
6. `internal/tui/help_view.go`:
   - 渲染键位说明表格
7. `internal/tui/app.go`:
   - 根 Model:持有 `Library` / `Queue` / `Player` / `viewMode`
   - 订阅 `player.Events()` → 转换为内部消息 → `Update`
   - 退出时优雅:`player.Stop()` → 等待 mpv 子进程退出
8. **验证**: `go run ./cmd/termplay` 在 mock 库下能进入界面并响应键位

### 阶段 F — 入口与发布

1. `cmd/termplay/main.go`:
   - 加载配置 → 启动 Library 扫描(后台) → 显示"Scanning..."状态 → 完成后进入主界面
   - `--no-mpv` 仅显示库与键位(用于无 mpv 环境调试)
   - 异常路径写 `logging` 包,带文件回退
2. `Makefile`:
   - `make build` / `make test` / `make lint`(golangci-lint) / `make run` / `make clean`
3. `.goreleaser.yaml`:
   - 三平台 archive(`.tar.gz` / `.zip`)
   - 注入 `mpv` 提示信息(README 中说明)
4. `README.md` 完善:安装、配置、键位、平台注意事项
5. **验证**:
   - `make build` 全平台产出二进制(在 Linux 上交叉编译 darwin/amd64、darwin/arm64、windows/amd64)
   - `make test` 100% 通过
   - `make lint` 0 issue

## 7. 关键 API 草图

### Player 接口

```go
package player

type Event interface{ eventMarker() }

type PositionUpdate struct{ Pos, Dur time.Duration }
type TrackChanged struct{ Path string }
type StateChanged struct{ Paused bool }
type VolumeChanged struct{ Volume int }
type Finished struct{}

type State struct {
    Track    library.Track
    Position time.Duration
    Paused   bool
    Volume   int
}

type Player interface {
    Load(ctx context.Context, t library.Track) error
    TogglePause() error
    Seek(d time.Duration) error
    SetVolume(percent int) error
    Stop() error
    State() State
    Events() <-chan Event
    Close() error
}
```

### mpv 启动参数样例

```
mpv \
  --no-terminal \
  --idle=yes \
  --force-window=no \
  --no-config \
  --no-video \
  --audio-display=no \
  --input-ipc-server=/tmp/termplay-XXXX.sock \
  --input-vo-keyboard=no
```

### mpv IPC 协议示例

请求:
```json
{"command": ["set_property", "pause", true], "request_id": 1}
```
响应:
```json
{"error": "success", "request_id": 1}
```

## 8. 配置文件示例

```yaml
# configs/termplay.example.yaml
library:
  - path: ~/Music
  - path: ~/Audiobooks
    max_depth: 2

theme: default

keybindings:
  toggle_pause: "space"
  next: "n"
  previous: "p"
  volume_up: ">"
  volume_down: "<"
  seek_forward: "right"
  seek_backward: "left"
  seek_forward_long: "shift+right"
  seek_backward_long: "shift+left"
  search: "/"
  toggle_shuffle: "s"
  cycle_repeat: "r"
  switch_view: "tab"
  help: "?"
  quit: "q"

player:
  mpv_path: mpv                  # 可指定完整路径
  volume: 80
  extra_args: []                 # 透传 mpv 参数
```

## 9. 假设与决策

- **假设**: 用户主机已安装 `mpv`(README 中明确给出安装指引:Linux `apt install mpv`、macOS `brew install mpv`、Windows `scoop install mpv` 或 `winget install mpv`)
- **决策**: 不内置音频解码,完全交给 mpv(避免 CGO 与大量解码器适配)
- **决策**: 库扫描结果只在内存中维护,不持久化(每次启动重建)。后续可加增量缓存,但 v1 不做
- **决策**: 配置完全本地化,不引入远端配置中心
- **决策**: 退出时必须优雅停掉 mpv(防止僵尸进程)
- **决策**: Windows 命名管道使用 Go 1.20+ 内置支持,无需 msvc 编译
- **不做**(v1 范围外):歌词 / EQ / 频谱可视化 / Scrobbling / MPRIS / 远程控制

## 10. 风险与缓解

| 风险 | 影响 | 缓解 |
|---|---|---|
| 沙箱无 mpv | 无法完整端到端测试 | 提供 `--no-mpv` 调试模式,IPC 层用接口 mock 测试 |
| Windows 命名管道 Go 支持差异 | 编译/运行失败 | 用 `net.Dial("pipe", name)`(Go 1.20+),编写时即在 Linux 上交叉编译验证 |
| mpv 路径找不到 | 用户无法启动 | 启动时检测并打印明确错误与安装指引 |
| 大量曲目的内存占用 | 性能问题 | v1 假设 ≤ 50k 曲目,简单切片足够;后续可换 B-tree / 持久化索引 |
| 跨平台键盘差异 | `shift+left` 在某些终端不一致 | 键位字符串以 Bubble Tea `Msg.String()` 为准,README 注明 |

## 11. 验证步骤(完成判定)

按以下顺序执行,全部通过即视为阶段完成:

1. `go mod tidy && go build ./...` → 无 error
2. `go vet ./...` → 无 issue
3. `golangci-lint run` (或 `make lint`)→ 0 issue
4. `go test ./...` → 全部通过
5. `go test -race ./...` → 全部通过(并发安全)
6. `make build` 产出三平台二进制(`termplay-darwin-amd64` / `darwin-arm64` / `linux-amd64` / `windows-amd64.exe`)
7. 在有 mpv 的环境(本地/CI)运行 `termplay --config configs/termplay.example.yaml`,扫描一个测试库、播放一首曲目,断言:
   - TUI 正常渲染,无 ANSI 乱码
   - 键位响应正确
   - 退出后 mpv 子进程被回收(`pgrep mpv` 不应残留)
8. Windows 二进制在 CI 上交叉编译 + `go test`,不要求实机运行

## 12. 任务清单(供执行阶段使用)

- [ ] A1. 初始化 go module、写 `.gitignore` / `Makefile` / `.goreleaser.yaml`
- [ ] A2. 实现 `internal/config`(YAML 加载、默认值、跨平台路径)
- [ ] A3. 实现 `cmd/termplay/main.go` 骨架(flag、配置加载、版本信息)
- [ ] B1. 实现 `internal/library/scanner.go` 多根目录递归扫描
- [ ] B2. 实现 `internal/library/metadata.go` 标签读取
- [ ] B3. 实现 `internal/library/library.go` 内存索引与搜索
- [ ] C1. 定义 `internal/player` 接口与事件
- [ ] C2. 实现 `internal/player/mpv` 子进程管理 + IPC(`ipc_unix.go` + `ipc_windows.go`)
- [ ] C3. 实现命令与事件解析(`commands.go` / `events.go`)
- [ ] D1. 实现 `internal/queue` 队列逻辑
- [ ] E1. 实现 `internal/tui/styles.go` 与主题
- [ ] E2. 实现 `internal/tui/keys.go` 键位
- [ ] E3. 实现 `library_view` / `player_view` / `queue_view` / `help_view`
- [ ] E4. 实现 `app.go` 根 Model 与消息路由
- [ ] F1. 整合 `main.go` 全流程(扫描 → TUI → 退出)
- [ ] F2. 补全 `README.md`、`configs/termplay.example.yaml`
- [ ] F3. 写 Makefile(`.PHONY: build test lint run clean`)、`.goreleaser.yaml`
- [ ] F4. 跑阶段 11 全部验证步骤,修复所有 fail

## 13. 参考

- Bubble Tea 文档: <https://pkg.go.dev/github.com/charmbracelet/bubbletea@v1.3.10>
- mpv JSON IPC 协议: <https://mpv.io/manual/stable/#json-ipc>
- 现有参考项目:`github.com/dancnb/sonicradio`(同为 TUI 音乐播放器)

