<div align="center">

<img src="web/icon.png" width="80" alt="PicoBeacon" />

# PicoBeacon

**Go製の軽量・シングルバイナリで動くセルフホスト型 死活監視＆ステータスページ**

[![CI](https://github.com/s245n2d/picobeacon/actions/workflows/ci.yml/badge.svg)](https://github.com/s245n2d/picobeacon/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Release](https://img.shields.io/github/v/release/s245n2d/picobeacon?style=flat-square)](https://github.com/s245n2d/picobeacon/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square)](LICENSE)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat-square&logo=docker&logoColor=white)](Dockerfile)
[![Zero Dependencies](https://img.shields.io/badge/Dependencies-Zero-2ea043?style=flat-square)](#特徴)
[![Last Commit](https://img.shields.io/github/last-commit/s245n2d/picobeacon?style=flat-square)](https://github.com/s245n2d/picobeacon/commits)
[![GitHub Stars](https://img.shields.io/github/stars/s245n2d/picobeacon?style=flat-square)](https://github.com/s245n2d/picobeacon/stargazers)

[English](README.md) | [日本語](README.ja.md)

[特徴](#特徴) • [クイックスタート](#クイックスタート) • [Docker](#dockerで動かす) • [API](#api) • [コントリビュート](#コントリビュート)

</div>

---

## 特徴

| 特徴 | 説明 |
| :--- | :--- |
| **シングルバイナリ** | Go標準ライブラリのみで構築（Web UIも `embed.FS` で内蔵）。Node.jsや外部DBは不要です。 |
| **超軽量** | メモリ約20MB程度で動作するため、小規模なVPSやエッジ環境でも余裕で動きます。 |
| **公開ステータスページ** | ダークモード対応のステータスページを標準搭載（日本語 / 英語切り替え対応）。 |
| **Webhook 通知** | 障害発生時や復旧時に Discord・Slack・カスタムWebhookへ即座に通知します。 |
| **シンプルな永続化** | 設定や監視履歴は単一のJSONファイル（`data/monitors.json`）に保存されます。 |

## クイックスタート

### Go で直接実行
```bash
go run .
```
ブラウザで **http://localhost:8080** を開きます。

### Dockerで動かす
```bash
docker build -t picobeacon .
docker run -d -p 8080:8080 -v $(pwd)/data:/app/data --name picobeacon picobeacon
```

### ソースからビルド (Linux / macOS / Windows)
```bash
go build -ldflags="-s -w" -o picobeacon .
./picobeacon -addr :8080 -data data/monitors.json
```

## API

- `GET /api/monitors` — 監視対象の一覧取得（`?public=true` で公開対象のみ）
- `POST /api/monitors` — 監視対象の追加
  ```json
  {
    "name": "My API",
    "url": "https://api.example.com/health",
    "interval_sec": 30,
    "webhook_url": "https://discord.com/api/webhooks/...",
    "public": true
  }
  ```
- `DELETE /api/monitors/{id}` — 監視対象の削除

## コントリビュート

Issue の報告や Pull Request は歓迎します。

## ライセンス

[MIT](LICENSE)
