package forms

import (
	"errors"
	"fmt"
	"net/textproto"
	"testing"
)

func TestRenderAutoReply_RemovesEveryPlaceholderButContactID(t *testing.T) {
	got := renderAutoReply("Hi {{.Name}} {{FIRST-NAME}} {{MESSAGE}}, ref {{CONTACT_ID}}", "a1b2c3d4")
	want := "Hi   , ref a1b2c3d4"
	if got != want {
		t.Fatalf("renderAutoReply = %q, want %q", got, want)
	}
}

func TestSMTPStatusClass(t *testing.T) {
	cases := map[string]struct {
		err  error
		want string
	}{
		"success":    {nil, "2xx"},
		"temporary":  {&textproto.Error{Code: 451, Msg: "try later"}, "4xx"},
		"permanent":  {fmt.Errorf("rcpt: %w", &textproto.Error{Code: 550, Msg: "rejected"}), "5xx"},
		"connection": {errors.New("dial tcp: refused"), "none"},
	}
	for name, tc := range cases {
		if got := smtpStatusClass(tc.err); got != tc.want {
			t.Errorf("%s: smtpStatusClass = %q, want %q", name, got, tc.want)
		}
	}
}
