package log

import (
	"path/filepath"
	"testing"

	"backend/config"

	"go.uber.org/zap/zapcore"
)

func TestParseLevel(t *testing.T) {
	cases := map[string]zapcore.Level{
		"debug":   zapcore.DebugLevel,
		"DEBUG":   zapcore.DebugLevel,
		"-1":      zapcore.DebugLevel,
		"info":    zapcore.InfoLevel,
		"0":       zapcore.InfoLevel,
		"warn":    zapcore.WarnLevel,
		"warning": zapcore.WarnLevel,
		"1":       zapcore.WarnLevel,
		"error":   zapcore.ErrorLevel,
		"2":       zapcore.ErrorLevel,
		"unknown": zapcore.InfoLevel,
	}
	for input, want := range cases {
		if got := parseLevel(input); got != want {
			t.Errorf("parseLevel(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestResolvePathInDir(t *testing.T) {
	base := t.TempDir()

	valid, err := resolvePathInDir(base, "./output/app.log")
	if err != nil {
		t.Fatalf("expected valid path, got error: %v", err)
	}
	want := filepath.Join(base, "output", "app.log")
	if valid != want {
		t.Fatalf("got %s, want %s", valid, want)
	}

	// 经典 ../ 路径穿越
	if _, err := resolvePathInDir(base, "../escape.log"); err == nil {
		t.Fatalf("expected error for parent directory traversal")
	}

	// 同前缀兄弟目录绕过（修复旧版 filepath.HasPrefix 的漏洞）
	sibling := base + "-evil/app.log"
	if _, err := resolvePathInDir(base, sibling); err == nil {
		t.Fatalf("expected error for sibling prefix directory %s", sibling)
	}
}

func TestSetupStdoutOnlyAndCleanup(t *testing.T) {
	cleanup, err := Setup(&config.Log{
		FilePath: "",
		Level:    "info",
	})
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}
	cleanup()
}
