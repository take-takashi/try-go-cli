# try-go-cli

試しにGO言語を触る試み

## セットアップ

詳しい手順は [SETUP.md](./SETUP.md) を参照してください。

```sh
mise install
```

## 実行

```sh
mise run run -- hello
```

```text
hello
```

ヘルプ:

```sh
mise run run -- --help
```

バージョン:

```sh
mise run run -- --version
```

## 開発

```sh
mise run check
```

## ビルド

```sh
mise run build
./bin/try-go-cli hello
```
