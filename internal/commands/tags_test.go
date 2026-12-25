package commands

import (
	"net/http"
	"testing"
)

func TestTagsListRequest(t *testing.T) {
	for _, tc := range []struct {
		name  string
		flags map[string][]string
		query string
	}{
		{name: "defaults"},
		{
			name: "pagination and search",
			flags: map[string][]string{
				"page": {"2"}, "page-size": {"25"}, "query": {"Billing & refunds"},
			},
			query: "page=2&page_number=2&page_size=25&query=Billing+%26+refunds",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := startTestAPI(t, `{"tags":[{"id":"t1","name":"Billing & refunds"}],"pagination":{"total_pages":2}}`)
			setFlags(t, tagsListCmd, tc.flags)

			if err := tagsListCmd.RunE(tagsListCmd, nil); err != nil {
				t.Fatalf("tags list returned %v", err)
			}
			if req.method != http.MethodGet || req.path != "/tags" || req.query != tc.query {
				t.Errorf("request = %s %s query %q, want GET /tags query %q", req.method, req.path, req.query, tc.query)
			}
		})
	}
}
