# セットアップ

このプロジェクトでは、Goランタイムとタスク実行をmiseで管理します。

## 前提

- miseがインストールされていること

## 初期セットアップ

```sh
mise install
```

インストールされるGoのバージョンは `mise.toml` の `[tools]` で固定しています。

```toml
[tools]
go = "1.26.3"
```

このプロジェクトでは `GOTOOLCHAIN=local` を設定し、Go自身によるtoolchainの自動取得は使わず、miseで入れたGoだけを使います。

## 初期化時に実行したコマンド

このリポジトリでは、Goモジュールを次のmodule pathで初期化しています。

```sh
go mod init github.com/takashi/try-go-cli
```

## よく使うタスク

```sh
mise run fmt
```

Goコードを整形します。

```sh
mise run vet
```

Go標準の静的チェックを実行します。

```sh
mise run test
```

テストを実行します。

```sh
mise run tidy
```

`go.mod` と `go.sum` を現在のコードに合わせて整理します。

```sh
mise run check
```

`fmt`, `vet`, `test` をまとめて実行します。

```sh
mise run build
```

ローカル実行用のバイナリを `bin/try-go-cli` にビルドします。

## CLIの実行

```sh
mise run run -- hello
```

出力:

```text
hello
```

引数を省略するとusageを表示し、終了コード1で終了します。

```sh
mise run run
```

出力:

```text
usage: try-go-cli [--version] <message>
```

ヘルプを表示します。

```sh
mise run run -- --help
```

バージョンを表示します。

```sh
mise run run -- --version
```

## ビルドしたCLIの実行

```sh
mise run build
./bin/try-go-cli hello
```

出力:

```text
hello
```
