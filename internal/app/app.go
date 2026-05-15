package app

import (
	"flag"
	"fmt"
	"io"
)

const (
	version = "dev"
	usage   = "usage: try-go-cli [--version] <message>"

	ExitOK         = 0
	ExitUsageError = 1
)

func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	// --helpか-hが指定されたらusageを標準出力へ出して終了コード0を返す
	// flag setを作り、flagのエラー出力先を標準エラーにする
	// --versionが指定されたかどうかを受け取る変数を用意する
	// 引数をparseし、失敗したら終了コード1を返す
	// --versionが指定されたらバージョンを標準出力へ出して終了コード0を返す
	// flag以外の引数が1つもなければusageを標準エラーへ出して終了コード1を返す
	// 最初のflag以外の引数を標準出力へ出して終了コード0を返す
	if hasHelpFlag(args) {
		fmt.Fprintln(stdout, usage)
		return ExitOK
	}

	fs := flag.NewFlagSet("try-go-cli", flag.ContinueOnError)
	fs.SetOutput(stderr)

	showVersion := fs.Bool("version", false, "show version")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), usage)
	}

	if err := fs.Parse(args); err != nil {
		return ExitUsageError
	}

	if *showVersion {
		fmt.Fprintf(stdout, "try-go-cli %s\n", version)
		return ExitOK
	}

	remaining := fs.Args()
	if len(remaining) == 0 {
		fmt.Fprintln(stderr, usage)
		return ExitUsageError
	}

	fmt.Fprintln(stdout, remaining[0])
	return ExitOK
}

func hasHelpFlag(args []string) bool {
	// 受け取った引数を先頭から順に見る
	// --helpか-hが見つかったらtrueを返す
	// どちらも見つからなければfalseを返す
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			return true
		}
	}

	return false
}
