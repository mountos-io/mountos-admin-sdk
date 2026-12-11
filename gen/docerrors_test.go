package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDocListsEndpointErrors protects the error answers of an endpoint: api.md
// holds one "Error" line for each entry, after the response of that endpoint.
func TestDocListsEndpointErrors(t *testing.T) {
	spec := &Spec{BasePath: "/api/v1", Resources: []Resource{{
		Name: "Things", Path: "/things",
		Endpoints: []Endpoint{
			{Action: "list", Method: "GET", Path: "/list", ResponseType: "Thing", Errors: []string{"400: first", "404: second"}},
			{Action: "get", Method: "GET", Path: "/one", ResponseType: "Thing"},
		},
	}}}
	dir := t.TempDir()
	generateDoc(spec, dir)
	raw, err := os.ReadFile(filepath.Join(dir, "api.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(raw)
	list, one := strings.Index(doc, "### GET /api/v1/things/list"), strings.Index(doc, "### GET /api/v1/things/one")
	if list < 0 || one < list {
		t.Fatalf("endpoint headings not found in order:\n%s", doc)
	}
	want := "Response data: `Thing`\nError 400: first\nError 404: second\n"
	if !strings.Contains(doc[list:one], want) {
		t.Errorf("list endpoint lacks its error lines:\n%s", doc[list:one])
	}
	if strings.Contains(doc[one:], "Error ") {
		t.Errorf("an endpoint with no errors has an error line:\n%s", doc[one:])
	}
}
