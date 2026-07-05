# 精听播放器 (audio-repeater)

Go + Vue 单二进制的 MP3/SRT 精听播放器。点击字幕任意一句即可从该句播放,支持单句循环、变速播放。

## 功能

- **播放页** `/`:选择音频 → 点击任意字幕行从该句播放(Spotify 式);每行的 🔁 按钮开启单句循环;0.5x–2x 变速;空格暂停/播放,←/→ 跳上一句/下一句。
- **AI 句子解析**:字幕行的 ✨ 按钮打开对话弹框,把这句话(带前后句上下文)发给 LLM 解析含义、语法、词汇,可继续追问。LLM 走 OpenRouter,流式输出。
- **跟读练习**:字幕行的 🎙️ 按钮展开练习条:播原音(到句尾自动停)→ 录音 → 播自己的录音 → 🆚 对比(原音+录音连播)。录音只存在浏览器内存,不上传。注意:浏览器要求 **HTTPS 或 localhost** 才允许用麦克风,纯 http+IP 访问时录音按钮会报错(其他功能不受影响)。
- **管理页** `/admin`(仅管理员):上传 MP3 + SRT、删除音频、创建/删除普通用户。
- **登录**:session cookie,30 天有效。普通用户只能访问播放页。

## 配置 (.env)

程序启动时读取**二进制同目录**下的 `.env`(其次是当前目录),模板见 [.env.example](.env.example):

| 变量 | 说明 |
| --- | --- |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | 首次启动时创建的管理员账号(数据库已有管理员则忽略) |
| `OPENROUTER_API_KEY` | AI 句子解析用的 OpenRouter key,不配则解析功能提示未配置,其余功能不受影响 |
| `OPENROUTER_MODEL` | 可选,默认 `deepseek/deepseek-v4-flash` |

`.env` 不会被打包进二进制(embed 只包含前端静态文件),部署时单独 scp 上去。

## 开发

```bash
cd web && npm install && npm run dev   # 前端 dev server (代理 /api 到 :8090)
go run .                               # 后端,监听 :8090
```

首次启动会自动创建 `admin` 账号:密码取环境变量 `ADMIN_PASSWORD`,未设置则随机生成并打印在日志里。

## 打包与部署

```bash
./build.sh
```

产出 `build/audio-repeater-linux-amd64`(前端已通过 go:embed 嵌入,纯静态二进制,无 CGO)。部署:

```bash
scp build/audio-repeater-linux-amd64 user@server:/opt/audio-repeater/audio-repeater
scp .env user@server:/opt/audio-repeater/.env   # 账号密码 + OpenRouter key
ssh user@server 'cd /opt/audio-repeater && ./audio-repeater -addr :8090 -data ./data'
```

服务器是 arm 的话把 build.sh 里的 `GOARCH=amd64` 改成 `arm64`。

所有数据(SQLite 数据库 + 音频/字幕文件)都在 `-data` 指定的目录下,备份即 `tar czf backup.tgz data/`。

systemd 示例 (`/etc/systemd/system/audio-repeater.service`):

```ini
[Unit]
Description=audio repeater
After=network.target

[Service]
WorkingDirectory=/opt/audio-repeater
ExecStart=/opt/audio-repeater/audio-repeater -addr :8090 -data /opt/audio-repeater/data
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

```
sudo systemctl daemon-reload
sudo systemctl start audio-repeater
sudo systemctl status audio-repeater
```
journalctl -u audio-repeater -n 50 --no-pager
