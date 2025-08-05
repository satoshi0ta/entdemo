# バージョン管理マイグレーション

## クイックガイド

データベースに対してマイグレーションファイルを自動生成し実行する方法を説明する簡単な手順です。より詳細な説明については、次のセクションをお読みください。

### マイグレーションの生成

Atlas の最新リリースをインストールするには、ターミナルで以下のコマンドのいずれかを実行するか、[Atlas ウェブサイト](https://atlasgo.io)をご確認ください：

- macOS + Linux
- Homebrew
- Docker
- Windows

```bash
curl -sSf https://atlasgo.sh | sh
```

```bash
brew install ariga/tap/atlas
```

```bash
docker pull arigaio/atlas
docker run --rm arigaio/atlas --help
```

コンテナがホストネットワークやローカルディレクトリにアクセスする必要がある場合は、`--net=host`フラグを使用し、必要なディレクトリをマウントしてください：

```bash
docker run --rm --net=host \
  -v $(pwd)/migrations:/migrations \
  arigaio/atlas migrate apply
  --url "mysql://root:pass@:3306/test"
```

最新リリースをダウンロードし、atlas バイナリをシステムの PATH にあるファイルの場所に移動してください。

その後、Ent スキーマのマイグレーションファイルを自動生成するために以下のコマンドを実行してください：

- MySQL
- MariaDB
- PostgreSQL
- SQLite

```bash
atlas migrate diff migration_name \
  --dir "file://ent/migrate/migrations" \
  --to "ent://ent/schema" \
  --dev-url "docker://mysql/8/ent"
```

```bash
atlas migrate diff migration_name \
  --dir "file://ent/migrate/migrations" \
  --to "ent://ent/schema" \
  --dev-url "docker://mariadb/latest/test"
```

```bash
atlas migrate diff migration_name \
  --dir "file://ent/migrate/migrations" \
  --to "ent://ent/schema" \
  --dev-url "docker://postgres/15/test?search_path=public"
```

```bash
atlas migrate diff migration_name \
  --dir "file://ent/migrate/migrations" \
  --to "ent://ent/schema" \
  --dev-url "sqlite://file?mode=memory&_fk=1"
```

**開発データベースの役割**

Atlas は、提供された開発データベース上でマイグレーションディレクトリに保存されている SQL ファイルを実行することにより**現在の状態**を読み込みます。その後、この状態を`ent/schema`パッケージで定義された**希望する状態**と比較し、現在の状態から希望する状態に移行するためのマイグレーション計画を作成します。

### マイグレーションの適用

保留中のマイグレーションファイルをデータベースに適用するには、以下のコマンドを実行してください：

- MySQL
- MariaDB
- PostgreSQL
- SQLite

```bash
atlas migrate apply \
  --dir "file://ent/migrate/migrations" \
  --url "mysql://root:pass@localhost:3306/example"
```

```bash
atlas migrate apply \
  --dir "file://ent/migrate/migrations" \
  --url "maria://root:pass@localhost:3306/example"
```

```bash
atlas migrate apply \
  --dir "file://ent/migrate/migrations" \
  --url "postgres://postgres:pass@localhost:5432/database?search_path=public&sslmode=disable"
```

```bash
atlas migrate apply \
  --dir "file://ent/migrate/migrations" \
  --url "sqlite://file.db?_fk=1"
```

詳細については[Atlas ドキュメント](https://atlasgo.io/docs)をご覧ください。

### マイグレーション状態

接続されたデータベースのマイグレーション状態に関する詳細情報を取得するには、以下のコマンドを使用してください：

- MySQL
- MariaDB
- PostgreSQL
- SQLite

```bash
atlas migrate status \
  --dir "file://ent/migrate/migrations" \
  --url "mysql://root:pass@localhost:3306/example"
```

```bash
atlas migrate status \
  --dir "file://ent/migrate/migrations" \
  --url "maria://root:pass@localhost:3306/example"
```

```bash
atlas migrate status \
  --dir "file://ent/migrate/migrations" \
  --url "postgres://postgres:pass@localhost:5432/database?search_path=public&sslmode=disable"
```

```bash
atlas migrate status \
  --dir "file://ent/migrate/migrations" \
  --url "sqlite://file.db?_fk=1"
```

## 詳細ガイド

Atlas マイグレーションエンジンを使用している場合、バージョン管理マイグレーションのワークフローを使用できます。計算された変更をデータベースに直接適用する代わりに、Atlas はデータベースをマイグレートするために必要な SQL ステートメントを含むマイグレーションファイルのセットを生成します。これらのファイルは必要に応じて編集でき、golang-migrate、Flyway、Liquibase などの多くの既存のマイグレーションツールによって適用できます。

### バージョン管理マイグレーションファイルの生成

マイグレーションファイルは、2 つの**状態**間の差分を計算することによって生成されます。Ent スキーマによって反映される状態を**希望する**状態と呼び、**現在の**状態は最新の変更前のスキーマの最後の状態です。Ent が現在の状態を決定する方法は 2 つあります：

1. 既存のマイグレーションディレクトリを再生し、スキーマを検査する（デフォルト）
2. 既存のデータベースに接続し、スキーマを検査する

最初のオプションを使用することを推奨します。これは、差分を作成するために本番データベースに接続する必要がないという利点があります。さらに、このアプローチは、異なるマイグレーション状態で複数のデプロイメントがある場合にも機能します。

マイグレーションファイルを自動生成するために、以下の 2 つのアプローチのいずれかを使用できます：

1. `ent/schema`パッケージに対して Atlas `migrate diff`コマンドを使用する。
2. `sql/versioned-migration`機能フラグを有効にし、Atlas をパッケージとして使用してマイグレーションファイルを生成する小さなマイグレーション生成スクリプトを作成する。

#### オプション 1: `atlas migrate diff`コマンドを使用する

- MySQL
- MariaDB
- PostgreSQL
- SQLite

```bash
atlas migrate diff migration_name \
  --dir "file://ent/migrate/migrations" \
  --to "ent://ent/schema" \
  --dev-url "docker://mysql/8/ent"
```

```bash
atlas migrate diff migration_name \
  --dir "file://ent/migrate/migrations" \
  --to "ent://ent/schema" \
  --dev-url "docker://mariadb/latest/test"
```

```bash
atlas migrate diff migration_name \
  --dir "file://ent/migrate/migrations" \
  --to "ent://ent/schema" \
  --dev-url "docker://postgres/15/test?search_path=public"
```

```bash
atlas migrate diff migration_name \
  --dir "file://ent/migrate/migrations" \
  --to "ent://ent/schema" \
  --dev-url "sqlite://file?mode=memory&_fk=1"
```

**注意**: バージョン管理マイグレーションで GlobalUniqueID オプションを有効にするには、希望する状態にクエリパラメータ`globalid=1`を追加してください。例：`--to "ent://ent/schema?globalid=1"`

上記のコマンドが正常に実行された後、`ls ent/migrate/migrations`を実行すると、Atlas が 2 つのファイルを作成したことがわかります：

- 20220811114629_create_users.sql
- atlas.sum

```sql
-- create "users" table
CREATE TABLE `users` (`id` bigint NOT NULL AUTO_INCREMENT, PRIMARY KEY (`id`)) CHARSET utf8mb4 COLLATE utf8mb4_bin;
```

マイグレーションディレクトリに加えて、Atlas は`atlas.sum`という名前のファイルを維持します。このファイルは、マイグレーションディレクトリの整合性を確保し、マイグレーションの順序や内容が事後に変更された状況で開発者が対処することを強制するために使用されます。

#### オプション 2: プログラムによるマイグレーション生成

`sql/versioned-migration`機能フラグを有効にした後、以下のような小さなスクリプトを作成してマイグレーションファイルを生成できます：

```go
package main

import (
    "context"
    "log"
    "os"

    "ariga.io/atlas/sql/migrate"
    "entgo.io/ent/dialect"
    "entgo.io/ent/dialect/sql/schema"
    _ "github.com/go-sql-driver/mysql"
    "your-project/ent"
)

func main() {
    client, err := ent.Open(dialect.MySQL, "root:pass@tcp(localhost:3306)/test?parseTime=True")
    if err != nil {
        log.Fatalf("failed opening connection to mysql: %v", err)
    }
    defer client.Close()
    ctx := context.Background()
    // Create a local migration directory.
    dir, err := migrate.NewLocalDir("ent/migrate/migrations")
    if err != nil {
        log.Fatalf("failed creating atlas migration directory: %v", err)
    }
    // Write migration diff.
    opts := []schema.MigrateOption{
        schema.WithDir(dir),                          // provide migration directory
        schema.WithMigrationMode(schema.ModeReplay),  // provide migration mode
        schema.WithDialect(dialect.MySQL),            // Ent dialect to use
        schema.WithFormatter(migrate.DefaultFormatter),
    }
    if err := client.Schema.Diff(ctx, "migration_name", opts...); err != nil {
        log.Fatalf("failed creating schema resources: %v", err)
    }
}
```

### マイグレーションの検証とリンティング

Atlas は、生成されたマイグレーションファイルの検証とリンティングのためのツールを提供します。これにより、マイグレーションが安全で効率的であることを確認できます。

#### マイグレーションの検証

マイグレーションディレクトリの整合性を確認するには：

```bash
atlas migrate validate --dir file://ent/migrate/migrations
```

#### マイグレーションのリンティング

マイグレーションファイルの品質を向上させるために、Atlas はリンティング機能を提供します：

```bash
atlas migrate lint --dir file://ent/migrate/migrations --dev-url "docker://mysql/8/ent"
```

### マイグレーションファイルの適用

生成されたマイグレーションファイルを適用するには、以下のコマンドを使用します：

```bash
atlas migrate apply --dir file://ent/migrate/migrations --url mysql://root:pass@localhost:3306/ent
```

## 自動マイグレーションからバージョン管理マイグレーションへの移行

既存のプロジェクトで自動マイグレーションからバージョン管理マイグレーションに移行する場合、以下の手順に従ってください。

### 現在デプロイされている状態を反映する初期マイグレーションファイルの作成

既存のデータベースがある場合、最初に現在の状態を反映するマイグレーションファイルを作成する必要があります。これを行うには、既存のデータベースのスキーマを検査し、その状態を反映する SQL ステートメントを生成します。その後、空のデータベースを起動し、上記のように diff コマンドを一度実行します。これにより、スキーマグラフの現在の状態を作成するために必要なステートメントが作成されます。以前にユニバーサル ID が有効になっていた場合、デプロイメントには`ent_types`という特別なデータベーステーブルがあります。上記のコマンドは、そのテーブルとその内容を作成するために必要な SQL ステートメントも作成します（以下のようなもの）：

```sql
CREATE TABLE `users` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT);
CREATE TABLE `groups` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT);
INSERT INTO sqlite_sequence (name, seq) VALUES ("groups", 4294967296);
CREATE TABLE `ent_types` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `type` text NOT NULL);
CREATE UNIQUE INDEX `ent_types_type_key` ON `ent_types` (`type`);
INSERT INTO `ent_types` (`type`) VALUES ('users'), ('groups');
```

既存のコードを壊さないようにするために、そのファイルの内容が、差分を作成したデータベースに存在するテーブルの内容と等しいことを確認してください。例えば、上記のマイグレーションファイル（`users,groups`）を考慮するが、デプロイされたテーブルが以下のようになっている場合（`groups,users`）：

| id  | type   |
| --- | ------ |
| 1   | groups |
| 2   | users  |

順序が異なることがわかります。その場合、生成されたマイグレーションファイルの両方のエントリを手動で変更する必要があります。

### Atlas ベースラインマイグレーションの使用

Atlas をマイグレーション実行エンジンとして使用している場合、単純に`--baseline`フラグを使用できます。他のツールについては、それぞれのドキュメントをご覧ください。

```bash
atlas migrate apply \
  --dir "file://migrations"
  --url mysql://root:pass@localhost:3306/ent
  --baseline "<version>"
```

## Atlas マイグレーションディレクトリ整合性ファイル

### 問題

複数のチームが並行して機能を開発し、両方ともマイグレーションが必要な状況を想定してください。チーム A とチーム B が互いに連絡を取り合わない場合、新しいファイルが git などのバージョン管理システムでマージコンフリクトを引き起こさないため、壊れたマイグレーションファイルのセット（同じテーブルやカラムを 2 回追加するなど）で終わる可能性があります。以下の例は、そのような動作を示しています：

チーム A とチーム B の両方が User という新しいスキーマを追加し、それぞれのブランチでバージョン管理マイグレーションファイルを生成したと仮定します。

20220318104614_team_A.sql

```sql
-- create "users" table
CREATE TABLE `users` (
    `id` bigint NOT NULL AUTO_INCREMENT,
    `team_a_col` INTEGER NOT NULL,
    PRIMARY KEY (`id`)
) CHARSET utf8mb4 COLLATE utf8mb4_bin;
```

20220318104615_team_B.sql

```sql
-- create "users" table
CREATE TABLE `users` (
    `id` bigint NOT NULL AUTO_INCREMENT,
     `team_b_col` INTEGER NOT NULL,
     PRIMARY KEY (`id`)
) CHARSET utf8mb4 COLLATE utf8mb4_bin;
```

両方がマスターにブランチをマージした場合、git はコンフリクトを引き起こさず、すべてが正常に見えます。しかし、保留中のマイグレーションを適用しようとすると、マイグレーション失敗が発生します：

```sql
mysql> CREATE TABLE `users` (`id` bigint NOT NULL AUTO_INCREMENT, `team_a_col` INTEGER NOT NULL, PRIMARY KEY (`id`)) CHARSET utf8mb4 COLLATE utf8mb4_bin;
[2022-04-14 10:00:38] completed in 31 ms

mysql> CREATE TABLE `users` (`id` bigint NOT NULL AUTO_INCREMENT, `team_b_col` INTEGER NOT NULL, PRIMARY KEY (`id`)) CHARSET utf8mb4 COLLATE utf8mb4_bin;
[2022-04-14 10:00:48] [42S01][1050] Table 'users' already exists
```

SQL によっては、データベースを障害状態に陥らせる可能性があります。

### 解決策

幸いなことに、Atlas マイグレーションエンジンは、新しいマイグレーションファイルの並行作成を防ぎ、マイグレーション履歴の偶発的な変更から保護する方法を提供します。これを**マイグレーションディレクトリ整合性ファイル**と呼び、これは単にマイグレーションディレクトリ内の`atlas.sum`という別のファイルです。チーム A のマイグレーションディレクトリは以下のようになります：

```
h1:KRFsSi68ZOarsQAJZ1mfSiMSkIOZlMq4RzyF//Pwf8A=
20220318104614_team_A.sql h1:EGknG5Y6GQYrc4W8e/r3S61Aqx2p+NmQyVz/2m8ZNwA=
```

`atlas.sum`ファイルには、各マイグレーションファイルのチェックサム（逆方向の単一ブランチマークルハッシュツリーによって実装）と、すべてのファイルの合計が含まれています。新しいファイルを追加すると、合計ファイルに変更が生じ、ほとんどのバージョン管理システムでマージコンフリクトが発生します。

**注意**: この機能を動作させるには、システムに Atlas CLI がインストールされている必要があります。そのため、先にインストール手順に従ってください。

Ent の以前のバージョンでは、整合性ファイルはオプトインでした。しかし、これはマイグレーションに大きな価値と安全性を提供する非常に重要な機能だと考えています。そのため、sum ファイルの生成は現在デフォルトの動作となっており、将来的にはこの機能を無効にするオプションを削除する可能性があります。今のところ、整合性ファイルの生成を本当に削除したい場合は、`schema.DisableChecksum()`オプションを使用してください。

通常の`.sql`マイグレーションファイルに加えて、マイグレーションディレクトリには`atlas.sum`ファイルが含まれます。Ent に新しいマイグレーションファイルを生成させるたびに、このファイルが更新されます。しかし、マイグレーションディレクトリに加えられたすべての手動変更により、マイグレーションディレクトリと`atlas.sum`ファイルが同期されなくなります。Atlas CLI を使用すると、ファイルとマイグレーションディレクトリが同期しているかどうかを確認し、同期していない場合は修正できます：

```bash
# 出力がない場合、マイグレーションディレクトリは同期されています。
atlas migrate validate --dir file://<path-to-your-migration-directory>
```

```bash
# マイグレーションディレクトリとsumファイルが同期されていない場合、Atlas CLIが教えてくれます。
atlas migrate validate --dir file://<path-to-your-migration-directory>
Error: checksum mismatch

You have a checksum error in your migration directory.
This happens if you manually create or edit a migration file.
Please check your migration files and run

'atlas migrate hash'

to re-hash the contents and resolve the error.

exit status 1
```

マイグレーションファイルの内容が正しいと確信している場合は、`atlas.sum`ファイルのハッシュを再計算できます：

```bash
# sumファイルを再計算します。
atlas migrate hash --dir file://<path-to-your-migration-directory>
```

上記の問題に戻ると、チーム A が最初にマスターに変更を適用し、チーム B が今度は自分の変更を適用しようとした場合、以下の例でわかるようにマージコンフリクトが発生します：

CI に`atlas migrate validate`呼び出しを追加して、マイグレーションディレクトリを継続的にチェックできます。チームメンバーの誰かが手動編集後に`atlas.sum`ファイルの更新を忘れた場合でも、CI は緑にならず、問題を示します。

---

**参考**: [Ent 公式ドキュメント - バージョン管理マイグレーション](https://entgo.io/docs/versioned-migrations/)
