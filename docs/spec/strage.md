# 保存仕様

## データモデル
```json
{
  "notes": [
    {
      "id": "uuid",
      "content": "text",
      "createdAt": "2026-02-17T15:04:05Z",
      "updatedAt": "2026-02-17T15:04:05Z",
      "archivedAt": null
    }
  ]
}
```

## 保存先
- Windows: `%APPDATA%/IdeaSticky/notes.json`
- macOS: `~/Library/Application Support/IdeaSticky/notes.json`
- Linux: `~/.local/share/IdeaSticky/notes.json`

`os.UserConfigDir()` を第一候補に使い、取得不能時のみ `os.UserHomeDir()` へフォールバックする。

## I/Oポリシー
- 起動時: `LoadNotes()` を実行
- 明示保存時: `SaveNotes()` を実行
- アーカイブ時: `ArchiveNote()` 後に `SaveNotes()` を実行

## 破損耐性
- 保存は atomic write
1. 同ディレクトリにテンポラリファイルを作成
2. JSONを書き込み、`Sync` して `Close`
3. `Rename` で `notes.json` を置換

## 互換性
- 不明フィールドは読み込み時に無視
- 既知必須フィールド欠落時はエラー

## エラー方針
- 読み込み失敗時: 空配列にフォールバックし、UIへエラーメッセージを返す
- 保存失敗時: 画面へエラー表示、メモリ上の編集中データは維持
