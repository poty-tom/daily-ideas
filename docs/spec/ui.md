# UI仕様

## レイアウト
- 左ペイン: 付箋一覧
- 右ペイン: エディタ
- 右下: 追加ボタン（FAB）
- 上部: 検索入力、保存ボタン、アーカイブ表示切り替え

## 状態
- `selectedNoteId`: 現在選択中のノートID
- `draft`: エディタの編集中テキスト
- `isDirty`: `draft` が保存済み本文と異なるか
- `query`: 検索文字列
- `showArchived`: アーカイブ済みを一覧へ含めるか

## 操作と期待結果
1. 起動時
- バックエンドの `GetNotes(showArchived=false, query="")` を呼ぶ
- ノートが1件以上ある場合、先頭（更新日時降順）を選択
- ノートが0件ならエディタは空状態を表示

2. 追加（`+`）
- `CreateNote()` を呼ぶ
- 返却ノートを先頭表示し選択状態へ遷移
- エディタは空文字でフォーカスされる
- `isDirty=false`

3. 一覧選択
- 対象ノート本文をエディタに表示
- `selectedNoteId` を更新
- `isDirty=false`

4. 編集
- エディタ入力で `draft` を更新し `isDirty=true`
- 即時保存はしない

5. 保存
- `UpdateNote(selectedNoteId, draft)` を呼ぶ
- 続けて `SaveNotes()` を呼ぶ
- 一覧の更新日時が更新され、`isDirty=false`

6. アーカイブ
- `ArchiveNote(selectedNoteId)` を呼ぶ
- 続けて `SaveNotes()` を呼ぶ
- `showArchived=false` なら一覧から消える
- 次のノートを自動選択（なければ未選択）

7. 検索
- `query` 変更時に `GetNotes(showArchived, query)` を再取得
- 検索は大文字小文字を区別しない部分一致
- 一覧表示対象は本文一致ノートのみ

## 一覧表示仕様
- タイトル: 本文先頭40文字（改行は空白化）
- 更新日時: `YYYY-MM-DD HH:mm`（ローカル時刻）
- 本文空の場合、タイトルは `（無題）`

## 例外時UI
- APIエラー時は画面上部にエラーバナー表示
- エラーが解消されるまで最新メッセージを保持
