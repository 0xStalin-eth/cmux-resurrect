package client

import "testing"

// sessionNamesJSON mirrors cmux's session file: a tab the user renamed carries
// "customTitle" next to its live "title"; a tab named by its shell or an AI CLI
// has only "title". The workspace has a customTitle of its own and must not be
// taken for a tab.
const sessionNamesJSON = `{
  "windows": [
    {
      "tabManager": {
        "workspaces": [
          {
            "id": "WWWW0001-0000-0000-0000-000000000001",
            "customTitle": "AaveV4 Audit",
            "panels": [
              {
                "id": "AAAA0001-0000-0000-0000-000000000001",
                "type": "terminal",
                "customTitle": "delve",
                "title": "delve",
                "directory": "/Users/u/proj"
              },
              {
                "id": "AAAA0001-0000-0000-0000-000000000002",
                "type": "terminal",
                "title": "✳ Claude Code",
                "directory": "/Users/u/proj"
              },
              {
                "id": "AAAA0001-0000-0000-0000-000000000003",
                "type": "browser",
                "customTitle": "Docs",
                "browser": {"urlString": "https://example.com"}
              },
              {
                "id": "AAAA0001-0000-0000-0000-000000000004",
                "type": "terminal",
                "customTitle": ""
              }
            ]
          }
        ]
      }
    }
  ]
}`

func TestParseSessionSurfaceNames(t *testing.T) {
	got, err := parseSessionSurfaceNames([]byte(sessionNamesJSON))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := map[string]string{
		"AAAA0001-0000-0000-0000-000000000001": "delve",
		"AAAA0001-0000-0000-0000-000000000003": "Docs",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d entries, want %d: %v", len(got), len(want), got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("panel %s name = %q, want %q", k, got[k], v)
		}
	}
}

func TestParseSessionSurfaceNamesRejectsBadJSON(t *testing.T) {
	if _, err := parseSessionSurfaceNames([]byte("{")); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}
