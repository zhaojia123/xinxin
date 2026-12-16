package webassets

import (
	"io/fs"
	"testing"
)

func TestEmbeddedAssets(t *testing.T) {
	if _, err := Templates(); err != nil {
		t.Fatalf("parse templates: %v", err)
	}
	staticFiles, err := Static()
	if err != nil {
		t.Fatalf("open static assets: %v", err)
	}
	for _, name := range []string{"app.css", "finance.css", "stall-expenses.js"} {
		if _, err := fs.ReadFile(staticFiles, name); err != nil {
			t.Fatalf("读取嵌入资源 %s 失败：%v", name, err)
		}
	}
}

func TestAmountText(t *testing.T) {
	for input, want := range map[string]string{"": "0.00", "0": "0.00", "1234567.89": "1,234,567.89", "¥-14635.70": "-14,635.70", "-48.40": "-48.40"} {
		if got := amountText(input); got != want {
			t.Errorf("金额 %q 显示为 %q，期望 %q", input, got, want)
		}
	}
}
