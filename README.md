# go-menu-bff

Go + GraphQL で構築された BFF (Backend for Frontend) サーバーです。

## 必要条件

- Go 1.24 以上
- [gqlgen](https://github.com/99designs/gqlgen)

## セットアップ

```bash
# 依存関係をインストール
go mod tidy

# GraphQL コードを生成
go run github.com/99designs/gqlgen generate
```

## サーバー起動

```bash
go run main.go
```

起動後、以下にアクセスできます：

| URL | 説明 |
|-----|------|
| http://localhost:8081/ | GraphQL Playground |
| http://localhost:8081/query | GraphQL エンドポイント |

### 環境変数

| 変数名 | デフォルト値 | 説明 |
|--------|-------------|------|
| `PORT` | `8081` | サーバーポート |
| `MENU_API_BASE_URL` | `http://localhost:8080` | バックエンド API の URL |

```bash
# 例: ポートを変更して起動
PORT=3000 go run main.go
```

## gqlgen の使い方

### GraphQL スキーマの編集

1. `graph/schema.graphqls` を編集してスキーマを定義

2. コードを再生成
   ```bash
   go run github.com/99designs/gqlgen generate
   ```
   または
   ```bash
   go generate ./...
   ```

3. 生成された `graph/schema.resolvers.go` にリゾルバの実装を追加

### 生成されるファイル

| ファイル | 説明 | 自動生成 |
|---------|------|---------|
| `graph/generated.go` | GraphQL スキーマの実行コード | ✅ 上書きされる |
| `graph/model/models_gen.go` | スキーマから生成されたモデル | ✅ 上書きされる |
| `graph/schema.resolvers.go` | リゾルバの実装 | ⚠️ 新規のみ追加 |
| `graph/resolver.go` | リゾルバの依存性定義 | ❌ 編集可能 |
| `graph/model/models.go` | カスタムモデル | ❌ 編集可能 |

### 設定ファイル

`gqlgen.yml` で生成オプションを設定できます。

## プロジェクト構成

```
.
├── main.go                 # エントリーポイント
├── gqlgen.yml              # gqlgen 設定
├── graph/
│   ├── generated.go        # 生成コード（編集禁止）
│   ├── resolver.go         # リゾルバの依存性
│   ├── schema.graphqls     # GraphQL スキーマ
│   ├── schema.resolvers.go # リゾルバの実装
│   └── model/
│       ├── models.go       # カスタムモデル
│       └── models_gen.go   # 生成モデル
├── internal/
│   ├── client/             # HTTPクライアント
│   ├── config/             # 設定
│   └── middleware/         # ミドルウェア
└── tools.go                # 開発ツール依存
```

## 本番環境

```bash
# リリースモードで起動
GIN_MODE=release go run main.go
```
