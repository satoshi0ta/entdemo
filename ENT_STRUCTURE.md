# Ent（Entity Framework）について

## Entとは

EntはGo言語用のEntity Frameworkで、型安全なコード生成とクエリビルダーを提供します。

## ディレクトリ構成

```
ent/
├── client.go              # Entクライアントの実装
├── ent.go                 # 共通のインターフェース定義
├── enttest/               # テスト用ヘルパー
│   └── enttest.go
├── generate.go            # コード生成用の設定（//go:generate）
├── hook/                  # フック機能の実装
│   └── hook.go
├── migrate/               # マイグレーション関連
│   ├── migrate.go         # マイグレーションロジック
│   ├── migrations/        # 生成されたマイグレーションファイル
│   │   ├── 20250805050112_migration_name.sql
│   │   └── atlas.sum      # マイグレーションのチェックサム
│   └── schema.go          # データベーススキーマ情報
├── mutation.go            # ミューテーション（更新）操作
├── predicate/             # クエリ条件の定義
│   └── predicate.go
├── runtime.go             # ランタイム設定
├── runtime/
│   └── runtime.go
├── schema/                # エンティティスキーマの定義（手動で編集）
│   └── user.go            # Userエンティティのスキーマ定義
├── tx.go                  # トランザクション処理
├── user.go                # Userエンティティの基本定義
├── user/                  # Userエンティティ関連の定数・型
│   ├── user.go
│   └── where.go           # WHERE句の条件定義
├── user_create.go         # User作成操作
├── user_delete.go         # User削除操作
├── user_query.go          # Userクエリ操作
└── user_update.go         # User更新操作
```

## 主要な生成ファイル

1. **エンティティ関連ファイル** (`user*.go`)
   - CRUD操作を行うためのメソッドを提供
   - 型安全なクエリビルダー

2. **マイグレーションファイル** (`migrate/migrations/`)
   - スキーマ変更時に自動生成されるSQLファイル
   - Atlasを使用したバージョン管理

3. **クライアントファイル** (`client.go`)
   - データベース接続とトランザクション管理

## 開発フロー

1. `ent/schema/`にエンティティスキーマを定義
2. `go generate ./ent`でコード生成
3. 生成されたマイグレーションを実行
4. 生成されたAPIを使用してアプリケーション開発