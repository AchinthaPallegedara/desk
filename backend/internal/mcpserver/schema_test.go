package mcpserver

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The AI only sees what the tool schemas expose; make sure the new inputs are there.
func TestToolSchemas(t *testing.T) {
	ctx := context.Background()
	srv := New(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ct, st := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	res, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	schemas := map[string]string{}
	for _, tool := range res.Tools {
		b, _ := json.Marshal(tool.InputSchema)
		schemas[tool.Name] = string(b)
	}
	want := map[string][]string{
		"create_estimate":              {`"recurrence"`, `"fields"`, `"sections"`, `"position"`},
		"update_invoice":               {`"recurrence"`, `"fields"`, `"sections"`},
		"update_business_settings":     {`"template_fields"`, `"website"`, `"tax_reg_no"`},
		"preview_template":             {`"estimate_id"`, `"invoice_id"`},
		"convert_estimate_to_invoices": {`"skip_recurring"`},
	}
	for tool, keys := range want {
		s, ok := schemas[tool]
		if !ok {
			t.Fatalf("tool %s missing", tool)
		}
		for _, k := range keys {
			if !strings.Contains(s, k) {
				t.Errorf("%s schema lacks %s", tool, k)
			}
		}
	}
	if len(res.Tools) != 30 {
		t.Errorf("expected 30 tools, got %d", len(res.Tools))
	}
}
