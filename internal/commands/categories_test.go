package commands

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"reflect"
	"testing"
)

func TestCategoriesListPreservesSubcategoryTree(t *testing.T) {
	req := startTestAPI(t, `{"categories":[{"name":"Billing","subcategories":[{"name":"Payments","subcategories":[{"name":"Refunds"}]}]}]}`)
	var stdout bytes.Buffer
	app.Printer.Out = &stdout

	if err := categoriesListCmd.RunE(categoriesListCmd, nil); err != nil {
		t.Fatalf("categories list returned %v", err)
	}
	if req.method != http.MethodGet || req.path != "/categories" || req.query != "" {
		t.Errorf("request = %s %s query %q, want GET /categories without query parameters", req.method, req.path, req.query)
	}

	type category struct {
		Name          string     `json:"name"`
		Subcategories []category `json:"subcategories"`
	}
	var got struct {
		Data []category `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("could not decode categories: %v", err)
	}
	want := []category{{Name: "Billing", Subcategories: []category{
		{Name: "Payments", Subcategories: []category{{Name: "Refunds"}}},
	}}}
	if !reflect.DeepEqual(got.Data, want) {
		t.Errorf("expected both levels of subcategories, got %s", stdout.String())
	}
}
