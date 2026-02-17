# AGENTS.md

このリポジトリは「Windows付箋に近い、ローカル永続のアイデアメモ帳（Wails）」を作る。
AIエージェント（Cursor/ChatGPT等）や共同開発者が作業するときの共通ガイド。

---

## 1. 目的とスコープ

### 目的
- 日々のアイデアを「書き殴り」できる付箋UI
- 付箋の履歴を永続化（DBなし、ホストマシン上のファイルに保存）
- 一覧/編集/追加/アーカイブ/検索を提供

### スコープ外（当面）
- クラウド同期
- 複数端末同期
- 高度な全文検索エンジン（SQLite/Meilisearch等） ※将来の拡張余地として記録はする

---

## 2. スペック駆動開発の進め方（必須）

変更は次の順で行う。

1) **仕様（SPEC）更新**
- `docs/spec/*.md` に要件・挙動・UI状態遷移・保存仕様・例外ケースを追記/変更
- UIの操作（+ / 選択 / 編集 / 検索）に対する期待結果を明文化

2) **インタフェース定義**
- Go（Wails）公開API: `app.go` などに `Load/Save/...` のシグネチャを先に確定
- フロント側: `frontend/src/api/*.ts` に型と呼び出しラッパーを先に確定

3) **実装**
- 仕様とインタフェースに沿って実装
- 保存/読み込みは必ず “単体テスト可能な純粋ロジック” を切り出す

4) **検証（テスト/手動確認項目）**
- `docs/spec/checklist.md` を更新し、再現手順と期待結果を明記

**重要**: 仕様が曖昧な箇所（例：検索仕様）は、実装で埋めずに `docs/spec/search.md` に選択肢と決定案を残す。

---

## 3. アーキテクチャ方針

### 3.1 フロント（React + Vite + Tailwind）
- UIは「左：付箋一覧 / 右：エディタ / 右下：+（FAB）」を基本とする
- 状態管理は小さく保つ（まずは React state + context 程度、過剰な導入はしない）
- 付箋一覧は “タイトル（先頭N文字）/更新日時” を表示できるようにする
- エディタはテキスト中心（まずはプレーンテキスト）
- データ保存は「任意のタイミングで Save」を叩く（自動保存は段階導入）

### 3.2 バックエンド（Go / Wails）
- 永続化はローカルファイルのみ
- 起動時に Load、終了またはアーカイブ時に Save（基本ポリシー）
- 保存は “原子的（atomic）” に行う（テンポラリ→rename）ことで破損を防ぐ
- フォーマットはJSONを第一候補（移植性/デバッグ容易性）
- 将来拡張のため、永続化層は `internal/storage` に分離する

---

## 4. データモデル（暫定）

- Note（付箋）
  - id: string（UUID推奨）
  - content: string
  - createdAt: RFC3339 string
  - updatedAt: RFC3339 string
  - archivedAt?: RFC3339 string | null

保存形式は `data/notes.json` を基本案とする。
（※保存先パスはOS依存の適切なユーザーディレクトリ配下に置く：後述）

---

## 5. 保存先ディレクトリ方針（必須）

- Windows: %APPDATA%/IdeaSticky/ （例）
- macOS: ~/Library/Application Support/IdeaSticky/
- Linux: ~/.local/share/IdeaSticky/

実装では `os.UserConfigDir()` / `os.UserHomeDir()` 等を使い、OSごとの標準ディレクトリに寄せる。
直書き（カレントディレクトリ固定）は避ける。

---

## 6. コーディング規約

### Go
- `gofmt` 必須
- エラーは握りつぶさない（UIに表示するためのエラーメッセージ設計もSPECに残す）
- Wailsへ公開するメソッドは “薄く”、ロジックは `internal/*` に寄せる

### TypeScript/React
- 可能な限り型を付ける（any禁止）
- UI状態は「選択中のnoteId」「編集内容（draft）」「未保存フラグ」などを明確に分ける
- API呼び出しは `frontend/src/api` に集約

---

## 7. コマンド（標準）

- 開発起動: `wails dev`
- ビルド: `wails build`

（lint/test は導入後に追記）

---

## 8. PR/コミットのルール

- 1PR = 1目的（機能/修正/リファクタを混ぜない）
- 仕様更新（docs/spec）→実装の順で差分を作る
- UIの変更がある場合は README のスクリーンショット/説明も更新

