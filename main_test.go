package executequery_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	executequery "github.com/apstndb/go-googlesql-executequery"
	"github.com/apstndb/go-googlesql-executequery/cache"
)

func TestMain(m *testing.M) {
	if err := cache.Setup(); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

type captureWriter struct {
	parsed   []string
	unparsed []string
	resolved []string
	desc     []string
	stmts    int
}

func (c *captureWriter) StatementText(_ string) error { return nil }
func (c *captureWriter) Parsed(s string) error        { c.parsed = append(c.parsed, s); return nil }
func (c *captureWriter) Unparsed(s string) error      { c.unparsed = append(c.unparsed, s); return nil }
func (c *captureWriter) Resolved(s string) error      { c.resolved = append(c.resolved, s); return nil }
func (c *captureWriter) Described(s string) error     { c.desc = append(c.desc, s); return nil }
func (c *captureWriter) StartStatement(_ bool) error  { c.stmts++; return nil }
func (c *captureWriter) FlushStatement(_ bool, _ string) error {
	return nil
}

func TestConfigValidateWebPort(t *testing.T) {
	t.Parallel()
	bad := 99999
	cfg := executequery.Config{Web: true, Port: &bad}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for out-of-range port with --web")
	}
	ok := 49152
	cfgOK := executequery.Config{Web: true, Port: &ok}
	if err := cfgOK.Validate(); err != nil {
		t.Fatalf("valid port: %v", err)
	}
	ignored := 9999
	cfgNoWeb := executequery.Config{Web: false, Port: &ignored}
	if err := cfgNoWeb.Validate(); err == nil {
		t.Fatal("expected error for --port without --web")
	}
}

func TestRunSupportedModes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		cfg      executequery.Config
		sql      string
		wantSubs []string // expected to appear in any of the captured outputs
	}{
		{
			name:     "parse",
			cfg:      executequery.Config{Modes: []executequery.Mode{executequery.ModeParse}},
			sql:      "SELECT 1+1",
			wantSubs: []string{"QueryStatement [", "BinaryExpression"},
		},
		{
			name:     "unparse",
			cfg:      executequery.Config{Modes: []executequery.Mode{executequery.ModeUnparse}},
			sql:      "SELECT  1 +  1",
			wantSubs: []string{"SELECT"},
		},
		{
			name:     "analyze",
			cfg:      executequery.Config{Modes: []executequery.Mode{executequery.ModeAnalyze}},
			sql:      "SELECT 1 AS x",
			wantSubs: []string{"QueryStmt", "Literal", "INT64"},
		},
		{
			name:     "expression mode",
			cfg:      executequery.Config{Modes: []executequery.Mode{executequery.ModeAnalyze}, SQLMode: executequery.SQLModeExpression},
			sql:      "1 + 2",
			wantSubs: []string{"INT64"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &captureWriter{}
			if err := executequery.Run(context.Background(), tc.sql, tc.cfg, w); err != nil {
				t.Fatalf("Run: %v", err)
			}
			joined := strings.Join(append(append(append(w.parsed, w.unparsed...), w.resolved...), w.desc...), "\n")
			for _, sub := range tc.wantSubs {
				if !strings.Contains(joined, sub) {
					t.Errorf("expected %q in output, got:\n%s", sub, joined)
				}
			}
		})
	}
}

func TestRunUnsupportedMode(t *testing.T) {
	t.Parallel()
	cfg := executequery.Config{Modes: []executequery.Mode{executequery.ModeExecute}}
	w := &captureWriter{}
	err := executequery.Run(context.Background(), "SELECT 1", cfg, w)
	if !errors.Is(err, executequery.ErrUnsupportedMode) {
		t.Fatalf("expected ErrUnsupportedMode, got %v", err)
	}
	if !strings.Contains(err.Error(), executequery.ReasonModeExecute) {
		t.Errorf("error message should include reason, got %q", err)
	}
}

func TestRunUnsupportedFlag(t *testing.T) {
	t.Parallel()
	cfg := executequery.Config{
		Modes:      []executequery.Mode{executequery.ModeAnalyze},
		OutputMode: "textproto",
	}
	w := &captureWriter{}
	err := executequery.Run(context.Background(), "SELECT 1", cfg, w)
	if !errors.Is(err, executequery.ErrUnsupportedFlag) {
		t.Fatalf("expected ErrUnsupportedFlag, got %v", err)
	}
}

func TestRunCatalogTPCH(t *testing.T) {
	t.Parallel()
	cfg := executequery.Config{
		Modes:       []executequery.Mode{executequery.ModeAnalyze},
		CatalogName: "tpch",
	}
	w := &captureWriter{}
	if err := executequery.Run(context.Background(), "SELECT count(*) FROM Orders", cfg, w); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(w.resolved) == 0 {
		t.Fatalf("expected resolved output")
	}
	if !strings.Contains(w.resolved[0], "Orders") {
		t.Errorf("resolved output should reference Orders: %s", w.resolved[0])
	}
}

func TestRunDescribe(t *testing.T) {
	t.Parallel()
	cfg := executequery.Config{
		Modes:       []executequery.Mode{executequery.ModeAnalyze},
		CatalogName: "tpch",
	}
	w := &captureWriter{}
	if err := executequery.Run(context.Background(), "DESCRIBE Orders", cfg, w); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(w.desc) != 1 {
		t.Fatalf("expected one DESCRIBE emit, got %d", len(w.desc))
	}
	if !strings.Contains(w.desc[0], "O_ORDERKEY") || !strings.Contains(w.desc[0], "┌") {
		t.Errorf("describe output missing boxed TPCH schema: %s", w.desc[0])
	}
}

func TestRunDescribeNotFound(t *testing.T) {
	t.Parallel()
	cfg := executequery.Config{
		Modes:       []executequery.Mode{executequery.ModeAnalyze},
		CatalogName: "tpch",
	}
	w := &captureWriter{}
	err := executequery.Run(context.Background(), "DESCRIBE NoSuchTable", cfg, w)
	if err == nil {
		t.Fatal("expected error for missing DESCRIBE object")
	}
	if !strings.Contains(err.Error(), "Object not found") {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(w.desc) != 0 {
		t.Fatalf("expected no DESCRIBE emit on error, got %d", len(w.desc))
	}
}

func TestRunDescribeAsciiBoxGlyphs(t *testing.T) {
	t.Parallel()
	f := false
	cfg := executequery.Config{
		Modes:        []executequery.Mode{executequery.ModeAnalyze},
		CatalogName:  "tpch",
		UseBoxGlyphs: &f,
	}
	w := &captureWriter{}
	if err := executequery.Run(context.Background(), "DESCRIBE Orders", cfg, w); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(w.desc) != 1 {
		t.Fatalf("expected one DESCRIBE emit, got %d", len(w.desc))
	}
	out := w.desc[0]
	if strings.Contains(out, "┌") || !strings.Contains(out, "+---") || !strings.Contains(out, "O_ORDERKEY") {
		t.Errorf("expected ASCII box around TPCH schema: %s", out)
	}
}

func TestRunDescribeJSONMode(t *testing.T) {
	t.Parallel()
	cfg := executequery.Config{
		Modes:       []executequery.Mode{executequery.ModeAnalyze},
		CatalogName: "tpch",
		OutputMode:  "json",
	}
	w := &captureWriter{}
	if err := executequery.Run(context.Background(), "DESCRIBE Orders", cfg, w); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(w.desc) != 1 {
		t.Fatalf("expected one DESCRIBE emit, got %d", len(w.desc))
	}
	out := w.desc[0]
	if strings.Contains(out, "┌") || !strings.Contains(out, `"row"`) || !strings.Contains(out, `"Describe"`) || !strings.Contains(out, "Table: Orders") {
		t.Fatalf("unexpected JSON describe output: %s", out)
	}
}

func TestRunOutputModeBoxNonDescribeIsNoOp(t *testing.T) {
	t.Parallel()
	cfg := executequery.Config{
		Modes:      []executequery.Mode{executequery.ModeAnalyze},
		OutputMode: "box",
	}
	w := &captureWriter{}
	if err := executequery.Run(context.Background(), "SELECT 1", cfg, w); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(w.resolved) == 0 {
		t.Fatal("expected analyze output with --output_mode=box on non-DESCRIBE (no-op)")
	}
}

func TestRunOutputModeJSONRequiresDescribe(t *testing.T) {
	t.Parallel()
	cfg := executequery.Config{
		Modes:      []executequery.Mode{executequery.ModeAnalyze},
		OutputMode: "json",
	}
	w := &captureWriter{}
	err := executequery.Run(context.Background(), "SELECT 1", cfg, w)
	if !errors.Is(err, executequery.ErrUnsupportedFlag) {
		t.Fatalf("expected ErrUnsupportedFlag, got %v", err)
	}
}

func TestRunMultiStatement(t *testing.T) {
	t.Parallel()
	cfg := executequery.Config{Modes: []executequery.Mode{executequery.ModeParse}}
	w := &captureWriter{}
	if err := executequery.Run(context.Background(), "SELECT 1; SELECT 2;", cfg, w); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(w.parsed) != 2 {
		t.Fatalf("expected 2 parsed emits, got %d (output: %#v)", len(w.parsed), w.parsed)
	}
}

func TestRunCatalogTPCHGraph(t *testing.T) {
	t.Parallel()
	fs, err := executequery.ParseFeatureSet("ALL_MINUS_DEV,+FEATURE_ROW_TYPE")
	if err != nil {
		t.Fatalf("ParseFeatureSet: %v", err)
	}
	cfg := executequery.Config{
		Modes:                   []executequery.Mode{executequery.ModeAnalyze},
		CatalogName:             "tpch_graph",
		EnabledLanguageFeatures: fs,
	}
	w := &captureWriter{}
	if err := executequery.Run(context.Background(), "SELECT c.C_NAME FROM Customer c, c.Orders o LIMIT 1", cfg, w); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(w.resolved) != 1 {
		t.Fatalf("expected 1 resolved emit, got %d (%v)", len(w.resolved), w.resolved)
	}
	if !strings.Contains(w.resolved[0], "Customer.C_NAME") {
		t.Errorf("resolved AST missing Customer.C_NAME: %s", w.resolved[0])
	}
}
