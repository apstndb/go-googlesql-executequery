package webui

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	executequery "github.com/apstndb/go-googlesql-executequery"
)

func TestConfigFromFormAdvanced(t *testing.T) {
	t.Parallel()
	form := url.Values{}
	form.Set("catalog", "tpch")
	form.Add("mode", "parse")
	form.Set("sql_mode", "expression")
	form.Set("target_syntax_mode", "pipe")
	form.Set("language-features", "NONE")
	form.Set("ast-rewrites", "NONE")
	form.Set("output_mode", "json")
	form.Set("use_box_glyphs", "false")

	req, err := http.NewRequest(http.MethodPost, "/run", strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := req.ParseForm(); err != nil {
		t.Fatal(err)
	}

	cfg, err := configFromForm(req)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.CatalogName != "tpch" {
		t.Fatalf("catalog: %q", cfg.CatalogName)
	}
	if len(cfg.Modes) != 1 || cfg.Modes[0] != executequery.ModeParse {
		t.Fatalf("modes: %+v", cfg.Modes)
	}
	if cfg.SQLMode != executequery.SQLModeExpression {
		t.Fatalf("sql_mode: %v", cfg.SQLMode)
	}
	if cfg.TargetSyntax != "pipe" {
		t.Fatalf("target_syntax: %q", cfg.TargetSyntax)
	}
	if cfg.OutputMode != "json" {
		t.Fatalf("output_mode: %q", cfg.OutputMode)
	}
	if cfg.UseBoxGlyphs == nil || *cfg.UseBoxGlyphs {
		t.Fatalf("use_box_glyphs: %v", cfg.UseBoxGlyphs)
	}
	if err := cfg.Validate(); err == nil || !errors.Is(err, executequery.ErrUnsupportedFlag) {
		t.Fatalf("expected unsupported target_syntax pipe: %v", err)
	}
}
