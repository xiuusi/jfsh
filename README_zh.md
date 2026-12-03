# jfsh

> **本仓库是 [hacel/jfsh](https://github.com/hacel/jfsh) 的复刻版本。**
> 相比上游的改动：
> - **媒体库浏览**：新增 "Libraries" 标签页，可直接浏览 Jellyfin 媒体库。（由 minimax-m2.7 实现）
> - **季（Season）导航**：支持按季浏览电视剧（剧集 → 季 → 单集），并展示季信息。（由 deepseek-v4-pro 实现）
> - **手动跳过片段**：在 mpv 播放窗口中按 `Ctrl+s` 可跳过当前片段（片头、片尾等），不受 `skip_segments` 自动跳过配置的限制。（由 opus 4.6 实现）
> - **媒体信息显示**：在副标题行显示电影和剧集的分辨率、编码、HDR规格等信息。（由 minimax-m2.7 实现）
> - **类型标签显示**：在副标题行显示电影、剧集、视频的类型（Genre）。（由 deepseek-v4-pro 实现）
> - **排序功能**：按 `s` 循环切换排序方式（默认 → 名称 → 日期 → 评分）。（由 deepseek-v4-pro 实现）
> - **搜索过滤**：按 `t` 循环切换搜索过滤（媒体类型、观看状态）。（由 deepseek-v4-pro 实现）
> - **TUI 设置界面**：按 `c` 在应用内编辑服务器地址、账号、设备名与跳过片段配置。（由 deepseek-v4-pro 实现）

[English](README.md)

基于终端的 [Jellyfin](https://jellyfin.org) 客户端，通过 [mpv](https://mpv.io) 浏览媒体库并播放视频。
灵感来自 [jftui](https://github.com/Aanok/jftui)。

![演示](demo/demo.gif)

## 功能特性

- 使用**你自己的** mpv 配置
- 断点续播
- 追踪播放进度并同步到 Jellyfin
- 自动及手动跳过片段（片头、片尾等）
- **媒体库浏览**：通过 Libraries 标签页直接浏览媒体库
- **季导航**：支持按季浏览电视剧（剧集 → 季 → 单集）
- **媒体信息显示**：显示电影和剧集的分辨率、编码、HDR规格等信息
- **类型标签显示**：显示电影、剧集、视频的类型标签
- **排序功能**：按名称、日期或评分排序列表
- **搜索过滤**：按媒体类型和观看状态过滤搜索结果
- **TUI 配置**：在应用内编辑服务器地址、账号、设备名与跳过片段配置
- 纯键盘操作，无需鼠标

## 安装

### 前置条件

- 运行中的 [Jellyfin](https://jellyfin.org) 服务器
- [mpv](https://mpv.io) 已安装且在 PATH 中
- [Go](https://go.dev) 1.23 或更高版本

```sh
git clone https://github.com/xiuusi/jfsh.git
cd jfsh
go build -o jfsh .
```

将编译好的二进制文件移动到 PATH 目录中，例如：

```sh
mv jfsh ~/.local/bin/
```

也可以通过 Nix 直接运行或安装：

```sh
nix run github:xiuusi/jfsh
nix profile install github:xiuusi/jfsh
```

如果 PATH 中已有 mpv，Nix 包会优先使用它，否则使用打包的 mpv。

## 使用方法

1. **启动 jfsh**

   ```sh
   jfsh
   ```

2. **登录**

   首次启动时需要输入：

   - **Host**：Jellyfin 服务器地址，如 `http://localhost:8096`
   - **Username**：用户名
   - **Password**：密码

   密码只用于换取访问令牌，不会写入磁盘。令牌和设备 ID 保存在
   `$XDG_STATE_HOME/jfsh/state.yaml`。

3. **播放媒体**

   - 选择一个条目，按 **Enter** 或 **Space** 播放。
   - mpv 将启动并开始串流播放。

4. **导航标签页**

   - **Resume**：继续观看（上次未看完的媒体）
   - **Next Up**：接下来播放（电视剧下一集）
   - **Recently Added**：最近添加
   - **Libraries**：媒体库列表
   - **Search**：搜索

5. **浏览媒体库**

   - 切换到 **Libraries** 标签页查看所有媒体库
   - 选择一个媒体库按 **Enter** 进入，可浏览该库中的所有内容
   - 对于剧集，选中后可查看**季列表**，再选择某季查看单集
   - 选择具体条目（如电影、单集）按 **Enter** 播放
   - 按 **Esc** 或 **Backspace** 返回上级目录

6. **退出**

   - 按 **`q`** 退出 jfsh。

7. **编辑设置**

    - 按 **`c`** 打开设置界面，编辑服务器地址、用户名、密码、设备名和跳过片段类型。修改会保存到配置文件。按 **Esc** 取消且不保存。
    - 密码框仅在需要重新认证时使用，密码不会被保存；留空表示沿用当前会话。修改服务器地址或用户名时必须输入密码。

## 键盘快捷键

| 按键 | 功能 |
| --- | --- |
| `↑`/`↓` 或 `j`/`k` | 移动光标 |
| `pgup`/`pgdn` 或 `b`/`f` 或 `u`/`d` | 上/下翻页 |
| `g` / `G` | 跳到列表开头 / 结尾 |
| `←`/`→` 或 `h`/`l` | 上一个 / 下一个标签页 |
| `enter` / `space` | 选择 / 播放 |
| `esc` / `backspace` | 返回上级（也可取消搜索/过滤输入） |
| `/` | 搜索（Search 标签页）或按标题/描述过滤当前列表 |
| `s` | 循环切换排序：默认 → 名称 → 日期 → 评分 |
| `t` | 循环切换搜索过滤：全部 → 电影 → 剧集 → 单集 → 已看 → 未看 |
| `w` | 切换已看状态 |
| `r` | 刷新 |
| `c` | 打开设置界面 |
| `?` | 显示完整帮助 |
| `q` | 退出 |
| `ctrl+c` | 退出（正在播放时先停止播放） |
| `ctrl+s`（mpv 窗口内） | 手动跳过当前片段 |

## 配置

配置文件默认存储在 `$XDG_CONFIG_HOME/jfsh/jfsh.yaml`。若 `$XDG_CONFIG_HOME` 未设置，则默认路径为：

- **Linux**：`~/.config/jfsh/jfsh.yaml`
- **macOS**：`~/Library/Application Support/jfsh/jfsh.yaml`
- **Windows**：`%APPDATA%/jfsh/jfsh.yaml`

```yaml
host: http://localhost:8096
username: me
device: mycomputer # 上报给 Jellyfin 的设备名称（默认：主机名）
password_file: /run/secrets/jfsh-password # 可选的运行时密码文件
skip_watched_reporting: true # 已看完的电影/单集重播时不上报播放记录（默认：true）
skip_segments: # 自动跳过的片段类型（默认：[]）
  - Recap
  - Preview
  - Intro
  - Outro
```

当没有可复用的令牌且未配置 `password_file` 时，jfsh 会提示输入密码。密码永远不会被保存；认证令牌和生成的设备 ID 保存在 `$XDG_STATE_HOME/jfsh/state.yaml`。

以上所有配置项都可以在 TUI 内按 `c` 打开设置界面直接编辑。

### 迁移旧配置

旧版本配置中的 `password`、`token`、`user_id`、`device_id`、`client_version` 会自动迁移：令牌、用户 ID 和设备 ID 移入状态文件，配置文件会被重写并删除这些键；明文密码会被直接丢弃，不会迁移。如果保存的令牌已失效，jfsh 会再次询问密码。原有的 `host`、`username`、`device`、`skip_segments` 配置继续有效。

### 重播已看完的条目

默认情况下，已标记为“已观看”的电影或单集再次播放时，jfsh 不会向 Jellyfin 上报播放开始、进度和停止记录，因此服务器上的观看状态、播放次数、最后播放时间和续播位置都不会因重播而改变；视频本身仍会正常播放。如需恢复原来的记录行为，可在配置文件中将 `skip_watched_reporting` 设为 `false`。该规则仅作用于从列表直接播放的单个电影/单集，不影响从“季”进入的连播。

### 片段跳过

默认不自动跳过任何片段。要启用自动跳过，需在配置文件中添加 `skip_segments`。可选值为 Jellyfin 中的片段类型：`Unknown`、`Commercial`、`Preview`、`Recap`、`Outro` 和 `Intro`。

在 mpv 播放窗口中按 **`Ctrl+s`** 可手动跳过当前片段。手动跳过不受 `skip_segments` 配置限制，适用于所有片段类型——只要当前播放位置处于任意片段范围内，就会跳转到该片段的末尾。
