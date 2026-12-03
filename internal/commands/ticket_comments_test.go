package commands

import (
	"reflect"
	"testing"
)

func TestValidateCommentType(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"empty is allowed", "", false},
		{"reply is allowed", "reply", false},
		{"note is allowed", "note", false},
		{"unknown value is rejected", "internal", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateCommentType(tc.value)
			if tc.wantErr && err == nil {
				t.Errorf("validateCommentType(%q) = nil, want error", tc.value)
			}
			if !tc.wantErr && err != nil {
				t.Errorf("validateCommentType(%q) = %v, want nil", tc.value, err)
			}
		})
	}
}

func TestTicketCommentsCreateSendsAuthorEmail(t *testing.T) {
	req := startTestAPI(t, `{"id":"1"}`)
	setFlags(t, ticketCommentsCreateCmd, map[string][]string{
		"content": {"<p>hi</p>"}, "author-email": {"riley@example.com"},
	})

	if err := ticketCommentsCreateCmd.RunE(ticketCommentsCreateCmd, []string{"1042"}); err != nil {
		t.Fatalf("tickets comments create returned %v", err)
	}

	if req.path != "/tickets/1042/comments" {
		t.Errorf("path = %q", req.path)
	}
	if req.body["author_email"] != "riley@example.com" {
		t.Errorf("body = %v, want author_email", req.body)
	}
}

func TestTicketCommentsCreateSendsSendEmailAndCC(t *testing.T) {
	req := startTestAPI(t, `{"id":"1"}`)
	setFlags(t, ticketCommentsCreateCmd, map[string][]string{
		"content": {"<p>hi</p>"}, "send-email": {"true"},
		"cc": {"partner@example.com", "supplier@example.com"},
	})

	if err := ticketCommentsCreateCmd.RunE(ticketCommentsCreateCmd, []string{"1042"}); err != nil {
		t.Fatalf("tickets comments create returned %v", err)
	}

	if req.body["send_email"] != true {
		t.Errorf("body = %v, want send_email true", req.body)
	}
	wantCC := []interface{}{"partner@example.com", "supplier@example.com"}
	if !reflect.DeepEqual(req.body["cc"], wantCC) {
		t.Errorf("body[cc] = %v, want %v", req.body["cc"], wantCC)
	}
}

func TestTicketCommentsCreateOmitsSendEmailAndCCByDefault(t *testing.T) {
	req := startTestAPI(t, `{"id":"1"}`)
	setFlags(t, ticketCommentsCreateCmd, map[string][]string{"content": {"<p>hi</p>"}})

	if err := ticketCommentsCreateCmd.RunE(ticketCommentsCreateCmd, []string{"1042"}); err != nil {
		t.Fatalf("tickets comments create returned %v", err)
	}

	if _, ok := req.body["send_email"]; ok {
		t.Errorf("body = %v, want no send_email", req.body)
	}
	if _, ok := req.body["cc"]; ok {
		t.Errorf("body = %v, want no cc", req.body)
	}
}

func TestTicketCommentsCreateSendsAnEmptyCCWithNoCC(t *testing.T) {
	req := startTestAPI(t, `{"id":"1"}`)
	setFlags(t, ticketCommentsCreateCmd, map[string][]string{
		"content": {"<p>hi</p>"}, "send-email": {"true"}, "no-cc": {"true"},
	})

	if err := ticketCommentsCreateCmd.RunE(ticketCommentsCreateCmd, []string{"1042"}); err != nil {
		t.Fatalf("tickets comments create returned %v", err)
	}

	cc, ok := req.body["cc"]
	if !ok || !reflect.DeepEqual(cc, []interface{}{}) {
		t.Errorf("body = %v, want cc: []", req.body)
	}
}

func TestTicketCommentsCreateRefusesCCWithNoCC(t *testing.T) {
	req := startTestAPI(t, `{"id":"1"}`)
	setFlags(t, ticketCommentsCreateCmd, map[string][]string{
		"content": {"<p>hi</p>"}, "send-email": {"true"},
		"cc": {"partner@example.com"}, "no-cc": {"true"},
	})

	// Cobra runs this check before RunE; calling it here proves the two flags stay exclusive.
	if err := ticketCommentsCreateCmd.ValidateFlagGroups(); err == nil {
		t.Fatal("tickets comments create accepted --cc with --no-cc")
	}
	if req.path != "" {
		t.Errorf("a request reached the API: %q", req.path)
	}
}
