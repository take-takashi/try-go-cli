package app

import (
	"fmt"
	"io"
)

const usage = "usage: try-go-cli <message>"

func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	// 引数が1つもなければusageを標準エラーへ出す
	// 失敗を表す終了コード1を返す
	// 最初の引数を標準出力へ出す
	// 成功を表す終了コード0を返す
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 1
	}

	fmt.Fprintln(stdout, args[0])
	return 0
}
