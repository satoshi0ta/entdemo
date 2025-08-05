# Ent 開発ガイド

このドキュメントでは、Ent スキーマの定義からコード生成、Atlas を使った外部マイグレーション管理までの手順を説明します。

## プロジェクト構成

```
entdemo/
├── ent/
│   ├── schema/           # スキーマ定義
│   │   └── user.go
│   ├── generate.go       # コード生成設定
│   └── [生成されるファイル群]
├── migrations/           # Atlas管理のマイグレーションファイル
│   ├── *.sql
│   └── atlas.sum
└── start.go             # アプリケーションエントリポイント
```

## 1. スキーマ定義

### スキーマファイルの作成・編集

`ent/schema/user.go`でエンティティを定義します：

```go
package schema

import (
    "entgo.io/ent"
    "entgo.io/ent/schema/field"
)

type User struct {
    ent.Schema
}

func (User) Fields() []ent.Field {
    return []ent.Field{
        field.Int("age").
            Positive(),
        field.String("name").
            Default("unknown"),
        field.String("email").
            Optional(),
        field.String("phone").
            Optional(),
    }
}

func (User) Edges() []ent.Edge {
    return nil
}
```

## 2. Ent コード生成

### 生成設定

`ent/generate.go`で生成オプションを設定：

```go
package ent

//go:generate go run -mod=mod entgo.io/ent/cmd/ent generate --feature sql/versioned-migration ./schema
```

### コード生成実行

```bash
go generate ./ent
```

これにより以下のファイルが生成されます：

- `ent/client.go` - データベースクライアント
- `ent/user.go`, `ent/user_*.go` - User エンティティ関連
- その他の必要なファイル群

## 3. Atlas によるマイグレーション管理

### マイグレーションファイル生成

スキーマを変更した後、Atlas でマイグレーションファイルを生成：

```bash
atlas migrate diff migration_name \
  --dir "file://migrations" \
  --to "ent://ent/schema" \
  --dev-url "docker://postgres/15/test?search_path=public"
```

### マイグレーション適用

```bash
atlas migrate apply \
  --dir file://migrations \
  --url "postgres://postgres:password@localhost:5432/demo?search_path=public&sslmode=disable"
```

### マイグレーション状態確認

```bash
atlas migrate status \
  --dir file://migrations \
  --url "postgres://postgres:password@localhost:5432/demo?search_path=public&sslmode=disable"
```

## 4. 開発ワークフロー

### 新しいフィールド追加の例

1. **スキーマ編集**

   ```bash
   vim ent/schema/user.go
   # フィールドを追加
   ```

2. **Ent コード再生成**

   ```bash
   go generate ./ent
   ```

3. **マイグレーション生成**

   ```bash
   atlas migrate diff add_new_field \
     --dir "file://migrations" \
     --to "ent://ent/schema" \
     --dev-url "docker://postgres/15/test?search_path=public"
   ```

4. **マイグレーション適用**

   ```bash
   atlas migrate apply \
     --dir file://migrations \
     --url "postgres://postgres:password@localhost:5432/demo?search_path=public&sslmode=disable"
   ```

5. **アプリケーションテスト**
   ```bash
   go run start.go
   ```

## 5. 重要な注意点

### Ent コード生成時の注意

- `ent/migrate/`ディレクトリは外部マイグレーション管理では不要
- 自動生成されるファイルは直接編集しない
- スキーマ変更後は必ず`go generate ./ent`を実行

### Atlas マイグレーション管理

- マイグレーションファイルは`migrations/`ディレクトリで一元管理
- `atlas.sum`ファイルでマイグレーションの整合性を保証
- 本番環境では慎重にマイグレーションを適用

### データベース接続

- 開発環境では`docker compose`で PostgreSQL を起動
- 接続文字列は環境に応じて調整

## 6. トラブルシューティング

### コンパイルエラーが発生した場合

```bash
# vendorディレクトリがある場合は削除
rm -rf vendor
# Entコード再生成
go generate ./ent
```

### マイグレーションエラーが発生した場合

```bash
# マイグレーションハッシュを再計算
atlas migrate hash --dir file://migrations
# ステータス確認
atlas migrate status --dir file://migrations --url "..."
```

## 7. 参考資料

- [Ent 公式ドキュメント](https://entgo.io/)
- [Atlas 公式ドキュメント](https://atlasgo.io/)
- プロジェクト内の詳細ドキュメント：
  - `VERSIONED_MIGRATIONS_JP.md` - バージョン管理マイグレーションの詳細
  - `SQL_FIRST_MIGRATION.md` - SQL-First マイグレーションの説明
