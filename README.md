<p align="center">
  <img src="docs/brand/musme-hero.svg" width="100%" alt="MusMe — Your collection. Your listening room.">
</p>

<h1 align="center">MusMe</h1>

<p align="center">
  <strong>把本地曲库，变成自己的听歌现场。</strong><br>
  A native desktop player for local music, immersive lyrics, and artist discovery.
</p>

<p align="center">
  <a href="#体验">体验</a> ·
  <a href="#开始开发">开始开发</a> ·
  <a href="https://github.com/wuxi304-collab/musme/tree/musme/native-2.0">2.0 开发分支</a> ·
  <a href="LICENSE">AGPL-3.0</a>
</p>

## 体验

| | MusMe 2.0 |
| :--- | :--- |
| **01 · 本地曲库** | 管理 FLAC、ALAC、WAV 等本地音频；按歌曲、专辑、歌手整理，保留歌单与播放队列，并支持本地 M3U/M3U8 歌单导入与 M3U8 导出。 |
| **02 · 沉浸歌词** | 支持 LRC、QRC、TTML；从逐句浏览和歌词定位，到桌面歌词与全屏舞台。 |
| **03 · 歌手档案** | 将简介、歌曲、专辑与头像图库放在同一个视图。在线资料按需补全；没有可靠图片时不把封面当肖像。 |
| **04 · 播放与扩展** | 原生桌面播放，支持媒体键、淡入淡出与响度归一；插件可扩展音源、目录和播客。 |

## 开始开发

MusMe 2.0 仍在开发中。播放器源码和最新功能以 [`musme/native-2.0` 开发分支](https://github.com/wuxi304-collab/musme/tree/musme/native-2.0) 为准。本页不代表正式版本已发布。

```bash
git clone --branch musme/native-2.0 https://github.com/wuxi304-collab/musme.git
cd musme
go tool mygo dev
go test ./internal/...
```

插件接口、构建和兼容说明见 [开发者指南](docs/developer-guide.md)。

## 许可与鸣谢

MusMe 由本仓库独立维护。项目包含源自 MyGo Music 的代码，并使用 MyGo 框架；保留原始版权声明和开源许可。详见 [LICENSE](LICENSE)。
