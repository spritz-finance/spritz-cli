package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func newRecordingServer(t *testing.T, gotPath *string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*gotPath = r.URL.EscapedPath()
		if r.URL.RawQuery != "" {
			*gotPath += "?" + r.URL.RawQuery
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	return New(srv.URL, "test-key")
}

func TestPathIDsAreEscaped(t *testing.T) {
	const hostile = "../users/me?x=1#frag"

	tests := []struct {
		name string
		call func(c *Client) error
		want string
	}{
		{
			name: "delete bank account",
			call: func(c *Client) error { return c.DeleteBankAccount(hostile) },
			want: "/v1/bank-accounts/..%2Fusers%2Fme%3Fx=1%23frag",
		},
		{
			name: "get quote",
			call: func(c *Client) error { _, err := c.GetQuote(hostile); return err },
			want: "/v1/off-ramp-quotes/..%2Fusers%2Fme%3Fx=1%23frag",
		},
		{
			name: "create transaction",
			call: func(c *Client) error { _, err := c.CreateTransaction(hostile, &CreateTransactionRequest{}); return err },
			want: "/v1/off-ramp-quotes/..%2Fusers%2Fme%3Fx=1%23frag/transaction",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			c := newRecordingServer(t, &got)
			if err := tt.call(c); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("path = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPlainIDsUnchanged(t *testing.T) {
	var got string
	c := newRecordingServer(t, &got)
	if _, err := c.GetQuote("quote_123-abc"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "/v1/off-ramp-quotes/quote_123-abc"; got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}
}

func TestUnsafePathIDsRejected(t *testing.T) {
	for _, id := range []string{"", ".", ".."} {
		calls := map[string]func(c *Client) error{
			"delete bank account": func(c *Client) error { return c.DeleteBankAccount(id) },
			"get quote":           func(c *Client) error { _, err := c.GetQuote(id); return err },
			"create transaction": func(c *Client) error {
				_, err := c.CreateTransaction(id, &CreateTransactionRequest{})
				return err
			},
		}
		for name, call := range calls {
			t.Run(name+"/"+id, func(t *testing.T) {
				got := "<no request>"
				c := newRecordingServer(t, &got)
				if err := call(c); err == nil {
					t.Fatalf("expected error for ID %q", id)
				}
				if got != "<no request>" {
					t.Fatalf("request was sent to %q", got)
				}
			})
		}
	}
}
