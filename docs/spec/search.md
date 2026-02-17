# 検索仕様

## 決定事項
- 対象: `content`
- マッチ方式: 部分一致
- 大文字小文字: 区別しない
- 改行: そのまま検索対象（特別扱いなし）
- AND/OR 検索: 未対応

## 一覧フィルタ順
1. `showArchived=false` の場合は `archivedAt != null` を除外
2. `query` が空でなければ `content` 部分一致で絞り込み
3. `updatedAt` 降順で並び替え

## 将来拡張メモ
- タイトル/タグ検索
- 検索演算子（AND/OR/NOT）
- インデックス導入（SQLite/Meilisearch）
