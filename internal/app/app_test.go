package app

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantOut string
		wantErr string
		want    int
	}{
		// 引数が1つあるとき、最初の引数を標準出力へ出して成功することを確認する。
		{name: "message", args: []string{"hello"}, wantOut: "hello\n", wantErr: "", want: 0},
		// 境界値として引数が0個のとき、usageを標準エラーへ出して失敗することを確認する。
		{name: "no args", args: []string{}, wantOut: "", wantErr: "usage: try-go-cli <message>\n", want: 1},
		// 境界値として空文字の引数を渡したとき、空行を標準出力へ出して成功することを確認する。
		{name: "empty message", args: []string{""}, wantOut: "\n", wantErr: "", want: 0},
		// マルチバイト文字を渡したとき、内容を変えずに標準出力へ出すことを確認する。
		{name: "multibyte message", args: []string{"こんにちは"}, wantOut: "こんにちは\n", wantErr: "", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			got := Run(tt.args, &stdout, &stderr)

			if got != tt.want {
				t.Fatalf("Run(%v) = %d, want %d", tt.args, got, tt.want)
			}
			if stdout.String() != tt.wantOut {
				t.Fatalf("stdout = %q, want %q", stdout.String(), tt.wantOut)
			}
			if stderr.String() != tt.wantErr {
				t.Fatalf("stderr = %q, want %q", stderr.String(), tt.wantErr)
			}
		})
	}
}
