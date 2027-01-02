package logredact_test

import (
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"TcNo-Acc-Switcher/internal/logredact"
	"TcNo-Acc-Switcher/internal/steamguard/mafile"
)

func BenchmarkRedactText(b *testing.B) {
	cleanShort := "Steam account switched successfully for user ordinary_username"
	cleanActionLine := `2027-01-02T01:24:39.123456789Z op=file:write target="C:\Program Files (x86)\Steam\config\loginusers.vdf" outcome=ok`
	withSecret := `POST /auth password="PASSWORD_SENTINEL" access_token=TOKEN_SENTINEL user=ordinary_username`
	withBearer := `request failed: Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.payload.sig, status=401`
	withSteamQR := `polling challenge url https://s.team/q/1/76543210987654321 for account`

	var hugeBuf strings.Builder
	for i := 0; i < 400; i++ {
		if i > 0 {
			hugeBuf.WriteByte('\n')
		}
		hugeBuf.WriteString(cleanActionLine)
	}
	hugeClean400 := hugeBuf.String()

	cases := []struct {
		name  string
		input string
	}{
		{name: "CleanShort", input: cleanShort},
		{name: "CleanActionLine", input: cleanActionLine},
		{name: "WithSecret", input: withSecret},
		{name: "WithBearer", input: withBearer},
		{name: "WithSteamQR", input: withSteamQR},
		{name: "HugeClean400Lines", input: hugeClean400},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = logredact.RedactText(tc.input)
			}
		})
	}
}

func BenchmarkSlogWithLogredact(b *testing.B) {
	logger := slog.New(logredact.NewHandler(slog.NewTextHandler(io.Discard, nil)))
	sampleErr := errors.New("connection refused: dial tcp 127.0.0.1:443")
	account := mafile.Account{
		SharedSecret:   "SHARED_STRUCT_SENTINEL",
		IdentitySecret: "IDENTITY_STRUCT_SENTINEL",
		AccountName:    "ordinary_username",
		Session: &mafile.SessionData{
			AccessToken: "TOKEN_STRUCT_SENTINEL",
			SteamID:     76561198123456789,
		},
	}

	b.Run("PrimitiveAttrs", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			logger.Info("switched account", "platform", "Steam", "accountID", "76561198123456789", "attempt", 1, "ok", true)
		}
	})

	b.Run("ErrorAttr", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			logger.Error("request failed", "op", "steam:refresh", "err", sampleErr)
		}
	})

	b.Run("SecretKeyAttr", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			logger.Info("auth update", "access_token", "SECRET_VALUE", "account_name", "ordinary_username")
		}
	})

	b.Run("NestedStructAttr", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			logger.Info("loaded account", "account", account)
		}
	})
}
