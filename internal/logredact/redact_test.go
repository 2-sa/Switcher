package logredact_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"TcNo-Acc-Switcher/internal/logredact"
	"TcNo-Acc-Switcher/internal/steamguard/mafile"
	"TcNo-Acc-Switcher/internal/steamguard/qr"
)

func TestRedactTextRemovesLabelledSecretsAndQRChallenges(t *testing.T) {
	sentinels := []string{
		"PASSWORD_SENTINEL", "SHARED_SENTINEL", "IDENTITY_SENTINEL",
		"REVOCATION_SENTINEL", "TOKEN_SENTINEL", "SESSION_SENTINEL",
		"CHALLENGE_SENTINEL", "76543210987654321",
	}
	input := `password=PASSWORD_SENTINEL shared_secret="SHARED_SENTINEL" ` +
		`identity-secret:'IDENTITY_SENTINEL' revocation_code=REVOCATION_SENTINEL ` +
		`AccessToken=TOKEN_SENTINEL SessionID=SESSION_SENTINEL ` +
		`challenge=CHALLENGE_SENTINEL https://s.team/q/1/76543210987654321`
	output := logredact.RedactText(input)
	assertAbsent(t, output, sentinels...)
}

func TestRedactTextBadConditionsAndParity(t *testing.T) {
	// Reference unoptimized regexes to guarantee 0% divergence / 0 false negatives.
	refLabelled := regexp.MustCompile(`(?i)(^|[^[:alnum:]_])((?:"|')?(?:password|passphrase|app[_-]?password|steam[_-]?guard[_-]?password|shared[_-]?secret|identity[_-]?secret|secret[_-]?1|revocation[_-]?code|access[_-]?token|refresh[_-]?token|oauth[_-]?token|bearer[_-]?token|token|session[_-]?id|sessionid|session|steamloginsecure|steamlogin|webcookie|set-cookie|cookie|qr[_-]?(?:auth[_-]?)?challenge|challenge)(?:"|')?[[:space:]]*(?::|=)[[:space:]]*)("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|[^[:space:],;}\]]+)`)
	refSteamQR := regexp.MustCompile(`(?i)https://s\.team/q/[0-9]+/[0-9]+`)
	refAuth := regexp.MustCompile(`(?i)(authorization[[:space:]]*(?::|=)[[:space:]]*)(?:bearer[[:space:]]+)?[^[:space:],;}\]]+`)

	referenceRedact := func(text string) string {
		if text == "" {
			return ""
		}
		matches := refLabelled.FindAllStringSubmatchIndex(text, -1)
		if len(matches) > 0 {
			var out strings.Builder
			last := 0
			for _, m := range matches {
				vs, ve := m[6], m[7]
				out.WriteString(text[last:vs])
				v := text[vs:ve]
				switch {
				case strings.HasPrefix(v, `"`):
					out.WriteString(`"` + logredact.Replacement + `"`)
				case strings.HasPrefix(v, `'`):
					out.WriteString(`'` + logredact.Replacement + `'`)
				default:
					out.WriteString(logredact.Replacement)
				}
				last = ve
			}
			out.WriteString(text[last:])
			text = out.String()
		}
		text = refAuth.ReplaceAllString(text, `${1}`+logredact.Replacement)
		return refSteamQR.ReplaceAllString(text, logredact.Replacement)
	}

	cases := []struct {
		name      string
		input     string
		forbidden []string
	}{
		{name: "Empty", input: ""},
		{name: "PlainNoDelimiters", input: "ordinary log line without colons or equals"},
		{name: "CleanActionLine", input: `2027-01-02T01:24:39Z op=file:write target="C:\Steam\loginusers.vdf" outcome=ok`},
		{name: "CleanWithEllipsis", input: "line1\n--- … 100 lines omitted … ---\nline2"},
		{name: "EscapedDoubleQuotes", input: `password="abc\"def\\ghi" ok=1`, forbidden: []string{"abc", "def", "ghi"}},
		{name: "EscapedSingleQuotes", input: `token='foo\'bar' next=ok`, forbidden: []string{"foo", "bar"}},
		{name: "QuotedJSONKeys", input: `{"password": "P1", "refresh_token": "T1", "set-cookie": "C1"}`, forbidden: []string{"P1", "T1", "C1"}},
		{name: "AllVariants", input: `passphrase=A app_password=B app-password=C apppassword=D steam_guard_password=E secret_1=F oauth-token=G bearer_token=H steamloginsecure=I steamlogin=J webcookie=K cookie=L qr_auth_challenge=M qr-challenge=N`, forbidden: []string{"=A", "=B", "=C", "=D", "=E", "=F", "=G", "=H", "=I", "=J", "=K", "=L", "=M", "=N"}},
		{name: "WordBoundaryPreserved", input: `mypassword=KEEP_ME account_name=ordinary`},
		{name: "BearerAuth", input: `Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.payload.sig, status=401`, forbidden: []string{"eyJhbGciOiJIUzI1NiJ9", "payload"}},
		{name: "BasicAuth", input: `authorization=Basic_dXNlcjpwYXNz; host=api`, forbidden: []string{"Basic_dXNlcjpwYXNz"}},
		{name: "BasicAuthSpacedParity", input: `authorization=Basic dXNlcjpwYXNz; host=api`, forbidden: []string{"Basic"}},
		{name: "UpperAuth", input: `AUTHORIZATION :   RAW_TOKEN_999}`, forbidden: []string{"RAW_TOKEN_999"}},
		{name: "SteamQRUpperAndLower", input: `qr1=https://s.team/q/1/1111111111 qr2=HTTPS://S.TEAM/Q/2/2222222222`, forbidden: []string{"1111111111", "2222222222"}},
		{name: "SteamURIsWithSecrets", input: `steam://openurl/https://s.team/q/1/3333333333 steam://login?token=STEAM_TOK_99&session=STEAM_SESS_88`, forbidden: []string{"3333333333", "STEAM_TOK_99", "STEAM_SESS_88"}},
		{name: "UnicodeFoldKelvinAndLongS", input: "to\u212Aen=KELVIN_SECRET pa\u017Fsword=LONGS_SECRET https://\u017F.team/q/1/4444444444", forbidden: []string{"KELVIN_SECRET", "LONGS_SECRET", "4444444444"}},
		{name: "Delimiters", input: `session=SESS1,cookie=COOK2;token=TOK3}challenge=CHAL4]`, forbidden: []string{"SESS1", "COOK2", "TOK3", "CHAL4"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := logredact.RedactText(tc.input)
			want := referenceRedact(tc.input)
			if got != want {
				t.Fatalf("RedactText(%q)\n got: %q\nwant: %q", tc.input, got, want)
			}
			assertAbsent(t, got, tc.forbidden...)
		})
	}

	// Huge 400-line buffer with secrets planted at start, middle, and end.
	var huge strings.Builder
	for i := 0; i < 400; i++ {
		if i > 0 {
			huge.WriteByte('\n')
		}
		switch i {
		case 0:
			huge.WriteString(`2027-01-02T01:24:39Z op=auth target="login" value="Authorization: Bearer HUGE_BEARER_0" outcome=ok`)
		case 200:
			huge.WriteString(`2027-01-02T01:24:39Z op=qr target="https://s.team/q/1/5555555555" outcome=ok`)
		case 399:
			huge.WriteString(`2027-01-02T01:24:39Z op=save target="cfg" value="refresh_token=HUGE_TOKEN_399" outcome=ok`)
		default:
			huge.WriteString(`2027-01-02T01:24:39Z op=file:write target="C:\Steam\loginusers.vdf" outcome=ok`)
		}
	}
	hugeInput := huge.String()
	gotHuge := logredact.RedactText(hugeInput)
	wantHuge := referenceRedact(hugeInput)
	if gotHuge != wantHuge {
		t.Fatal("huge 400-line buffer diverged from reference redactor")
	}
	assertAbsent(t, gotHuge, "HUGE_BEARER_0", "5555555555", "HUGE_TOKEN_399")
}

func TestUnicodeSimpleFoldToASCIIInvariant(t *testing.T) {
	// scanRedactionTriggers relies on the Unicode property that only U+017F (ſ)
	// and U+212A (K) fold to ASCII letters under RE2 (?i).
	for r := rune(0x80); r <= unicode.MaxRune; r++ {
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			if f < 0x80 && ((f >= 'a' && f <= 'z') || (f >= 'A' && f <= 'Z')) {
				if r != '\u017F' && r != '\u212A' {
					t.Fatalf("unexpected non-ASCII rune U+%04X folds to ASCII %q", r, f)
				}
			}
		}
	}
}

type cyclicNode struct {
	Name   string
	Secret string
	Next   *cyclicNode
}

type panickingStringer struct{}

func (panickingStringer) String() string { panic("boom") }

type plainStringer string

func (p plainStringer) String() string { return string(p) }

func TestHandlerAndFormatValueNestedCyclicUnicodeAndEdgeCases(t *testing.T) {
	node := &cyclicNode{Name: "node1", Secret: "CYCLE_SECRET_SENTINEL"}
	node.Next = node

	nestedMap := map[string]any{
		"Access_Token":         "MAP_TOKEN_SENTINEL",
		"My.Custom-Secret":     "MAP_CUSTOM_SECRET_SENTINEL",
		"Steam Guard Password": "MAP_SG_PASS_SENTINEL",
		"to\u212Aen":           "MAP_KELVIN_TOKEN_SENTINEL",
		"very_long_prefix_that_exceeds_sixty_four_bytes_buffer_length_for_secret": "MAP_LONG_SECRET_SENTINEL",
		"ПАРОЛЬ": "cyrillic_non_matching_key_value",
		"safe_nested": map[string]any{
			"inner_password": "INNER_PASS_SENTINEL",
			"username":       "ordinary_user",
		},
	}

	var output bytes.Buffer
	logger := slog.New(logredact.NewHandler(slog.NewTextHandler(&output, nil)))
	logger.Info("complex event",
		slog.Group("grp",
			slog.String("Refresh-Token", "GRP_TOKEN_SENTINEL"),
			slog.String("user", "ordinary_user"),
		),
		"cycle", node,
		"nested", nestedMap,
		"err", errors.New("Authorization: Bearer ERR_BEARER_SENTINEL"),
		"stringer", plainStringer("password=STRINGER_PASS_SENTINEL"),
		"panicker", panickingStringer{},
		"nilval", nil,
	)

	logged := output.String()
	assertAbsent(t, logged,
		"CYCLE_SECRET_SENTINEL",
		"MAP_TOKEN_SENTINEL",
		"MAP_CUSTOM_SECRET_SENTINEL",
		"MAP_SG_PASS_SENTINEL",
		"MAP_KELVIN_TOKEN_SENTINEL",
		"MAP_LONG_SECRET_SENTINEL",
		"INNER_PASS_SENTINEL",
		"GRP_TOKEN_SENTINEL",
		"ERR_BEARER_SENTINEL",
		"STRINGER_PASS_SENTINEL",
	)
	for _, want := range []string{"ordinary_user", "[CYCLE]", "[STRING VALUE PANICKED]"} {
		if !strings.Contains(logged, want) {
			t.Fatalf("expected %q in logged output: %s", want, logged)
		}
	}

	// Verify FormatValue fast paths.
	if got := logredact.FormatValue(nil); got != "<nil>" {
		t.Fatalf("FormatValue(nil) = %q, want <nil>", got)
	}
	if got := logredact.FormatValue("token=FMT_STR_SENTINEL"); strings.Contains(got, "FMT_STR_SENTINEL") {
		t.Fatalf("FormatValue(string) leaked secret: %q", got)
	}
	if got := logredact.FormatValue(errors.New("password=FMT_ERR_SENTINEL")); strings.Contains(got, "FMT_ERR_SENTINEL") {
		t.Fatalf("FormatValue(error) leaked secret: %q", got)
	}
	if got := logredact.FormatValue(panickingStringer{}); got != "[STRING VALUE PANICKED]" {
		t.Fatalf("FormatValue(panickingStringer) = %q", got)
	}
}

func TestHandlerRedactsStructuredSteamGuardValuesAndPreservesIdentifiers(t *testing.T) {
	const (
		shared   = "SHARED_STRUCT_SENTINEL"
		identity = "IDENTITY_STRUCT_SENTINEL"
		token    = "TOKEN_STRUCT_SENTINEL"
		wrapped  = "WRAPPED_ERROR_SENTINEL"
		steamID  = "76561198123456789"
		username = "ordinary_username"
	)
	account := mafile.Account{
		SharedSecret: shared, IdentitySecret: identity, AccountName: username,
		Session: &mafile.SessionData{AccessToken: token, SteamID: 76561198123456789},
	}
	challenge := qr.Challenge{Version: 1, ClientID: 998877665544332211}

	var output bytes.Buffer
	logger := slog.New(logredact.NewHandler(slog.NewTextHandler(&output, nil))).With("account", account)
	logger.Error("Steam Guard failed", "err", fmt.Errorf("wrapped: refresh_token=%s", wrapped), "qr", challenge, "accountID", steamID, "username", username)

	logged := output.String()
	assertAbsent(t, logged, shared, identity, token, wrapped, "998877665544332211")
	for _, public := range []string{steamID, username} {
		if !strings.Contains(logged, public) {
			t.Fatalf("public identifier %q was unexpectedly removed: %s", public, logged)
		}
	}
}

func assertAbsent(t *testing.T, output string, values ...string) {
	t.Helper()
	for _, value := range values {
		if strings.Contains(output, value) {
			t.Fatalf("secret sentinel %q leaked in %q", value, output)
		}
	}
}
