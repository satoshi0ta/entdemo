# Go Ent with PostgreSQL

このプロジェクトは、Go Ent（Entity Framework）と PostgreSQL を使用した開発環境です。

## 前提条件

- Docker
- Docker Compose
- Go 1.21 以上

## セットアップ

1. 環境変数ファイルの作成:

```bash
cp env.example .env
```

2. `.env`ファイルを編集して、適切な値を設定してください:

```bash
# PostgreSQL設定
POSTGRES_USER=postgres
POSTGRES_DB=demo
POSTGRES_PASSWORD=your_secure_password_here
POSTGRES_PORT=5432
```

3. PostgreSQL コンテナの起動:

```bash
docker-compose up -d
```

4. データベースの接続確認:

```bash
docker-compose exec postgres psql -U postgres -d demo
```

## 最適化された設定の特徴

### セキュリティ

- 環境変数による設定管理
- Alpine Linux ベースイメージの使用（軽量・セキュア）
- 適切なファイル権限設定

### パフォーマンス

- リソース制限の設定（メモリ: 1GB、CPU: 1 コア）
- データベース初期化スクリプト
- 適切なログ設定

### 運用性

- ヘルスチェックの改善
- ログローテーション設定
- 自動再起動ポリシー
- データ永続化（ボリューム）

### ネットワーク

- 明示的なネットワーク設定
- サブネットの指定

## コマンド

```bash
# コンテナ起動
docker-compose up -d

# コンテナ停止
docker-compose down

# ログ確認
docker-compose logs -f postgres

# データベース接続
docker-compose exec postgres psql -U postgres -d demo

# ボリューム削除（データ完全削除）
docker-compose down -v
```

## Entについて

Entのディレクトリ構成と生成されるファイルについては、[ENT_STRUCTURE.md](./ENT_STRUCTURE.md)を参照してください。

## トラブルシューティング

### ポート競合

`POSTGRES_PORT`環境変数でポートを変更してください。

### メモリ不足

`compose.yaml`の`deploy.resources.limits.memory`を調整してください。

### データベース接続エラー

ヘルスチェックの完了を待ってから接続してください：

```bash
docker-compose ps
```
