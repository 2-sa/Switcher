// Package logredact removes explicitly labelled credentials from diagnostic
// output. It deliberately does not guess whether arbitrary unlabelled text is
// secret.
package logredact

import (
	"bytes"
	"fmt"
	"log/slog"
	"reflect"
	"regexp"
	"runtime"
	"strings"
)

const Replacement = "[REDACTED]"

var (
	labelledSecretPattern = regexp.MustCompile(`(?i)(^|[^[:alnum:]_])((?:"|')?(?:password|passphrase|app[_-]?password|steam[_-]?guard[_-]?password|shared[_-]?secret|identity[_-]?secret|secret[_-]?1|revocation[_-]?code|access[_-]?token|refresh[_-]?token|oauth[_-]?token|bearer[_-]?token|token|session[_-]?id|sessionid|session|steamloginsecure|steamlogin|webcookie|set-cookie|cookie|qr[_-]?(?:auth[_-]?)?challenge|challenge)(?:"|')?[[:space:]]*(?::|=)[[:space:]]*)("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|[^[:space:],;}\]]+)`)
	steamQRPattern        = regexp.MustCompile(`(?i)https://s\.team/q/[0-9]+/[0-9]+`)
	authorizationPattern  = regexp.MustCompile(`(?i)(authorization[[:space:]]*(?::|=)[[:space:]]*)(?:bearer[[:space:]]+)?[^[:space:],;}\]]+`)

	secretKeyReplacer = strings.NewReplacer("_", "", "-", "", ".", "", " ", "")
	suffixPassword    = []byte("password")
	suffixSecret      = []byte("secret")
	suffixToken       = []byte("token")
)

// RedactText replaces credentials whose field or parameter name identifies
// them as secret, along with canonical Steam QR login challenge URLs.
func RedactText(text string) string {
	if text == "" {
		return ""
	}
	// All three patterns require ':' or '=' somewhere in the input.
	if strings.IndexByte(text, ':') < 0 && strings.IndexByte(text, '=') < 0 {
		return text
	}
	needLabelled, needAuth, needSteamQR := scanRedactionTriggers(text)
	if needLabelled {
		text = replaceLabelled(text, labelledSecretPattern)
	}
	if needAuth {
		text = authorizationPattern.ReplaceAllString(text, `${1}`+Replacement)
	}
	if needSteamQR {
		text = steamQRPattern.ReplaceAllString(text, Replacement)
	}
	return text
}

// scanRedactionTriggers performs a single zero-allocation scan to determine which
// of the three redaction regexes could possibly match text. It never produces a
// false negative: every alternative in labelledSecretPattern contains one of the
// checked stems (or RE2's two non-ASCII case-fold characters U+017F / U+212A),
// authorizationPattern requires "authorization", and steamQRPattern requires "team/q/".
func scanRedactionTriggers(text string) (needLabelled, needAuth, needSteamQR bool) {
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		switch c {
		case 'p':
			if !needLabelled && hasPrefixFoldASCII(text[i:], "pass") {
				needLabelled = true
			}
		case 's':
			if !needLabelled && (hasPrefixFoldASCII(text[i:], "secret") ||
				hasPrefixFoldASCII(text[i:], "session") ||
				hasPrefixFoldASCII(text[i:], "steamlogin")) {
				needLabelled = true
			}
		case 'r':
			if !needLabelled && hasPrefixFoldASCII(text[i:], "revocation") {
				needLabelled = true
			}
		case 't':
			if !needLabelled && hasPrefixFoldASCII(text[i:], "token") {
				needLabelled = true
			}
			if !needSteamQR && hasPrefixFoldASCII(text[i:], "team/q/") {
				needSteamQR = true
			}
		case 'c':
			if !needLabelled && (hasPrefixFoldASCII(text[i:], "cookie") ||
				hasPrefixFoldASCII(text[i:], "challenge")) {
				needLabelled = true
			}
		case 'a':
			if !needAuth && hasPrefixFoldASCII(text[i:], "authorization") {
				needAuth = true
			}
		case 0xC5: // U+017F (ſ) folds to 's' under RE2 (?i)
			if !needLabelled && i+1 < len(text) && text[i+1] == 0xBF {
				needLabelled = true
			}
		case 0xE2: // U+212A (K) folds to 'k' under RE2 (?i)
			if !needLabelled && i+2 < len(text) && text[i+1] == 0x84 && text[i+2] == 0xAA {
				needLabelled = true
			}
		}
		if needLabelled && needAuth && needSteamQR {
			break
		}
	}
	return needLabelled, needAuth, needSteamQR
}

func hasPrefixFoldASCII(s, lowerPrefix string) bool {
	if len(s) < len(lowerPrefix) {
		return false
	}
	for i := 0; i < len(lowerPrefix); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != lowerPrefix[i] {
			return false
		}
	}
	return true
}

func replaceLabelled(text string, pattern *regexp.Regexp) string {
	matches := pattern.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return text
	}
	var out strings.Builder
	out.Grow(len(text))
	last := 0
	for _, match := range matches {
		valueStart, valueEnd := match[6], match[7]
		out.WriteString(text[last:valueStart])
		value := text[valueStart:valueEnd]
		switch {
		case strings.HasPrefix(value, `"`):
			out.WriteString(`"` + Replacement + `"`)
		case strings.HasPrefix(value, `'`):
			out.WriteString(`'` + Replacement + `'`)
		default:
			out.WriteString(Replacement)
		}
		last = valueEnd
	}
	out.WriteString(text[last:])
	return out.String()
}

// FormatValue formats a diagnostic value after recursively removing labelled
// fields. Errors are reduced to their redacted public text.
func FormatValue(value any) string {
	switch v := value.(type) {
	case nil:
		return "<nil>"
	case string:
		return RedactText(v)
	case error:
		return RedactText(v.Error())
	case fmt.Stringer:
		return RedactText(safeString(v))
	}
	return RedactText(fmt.Sprint(sanitizeAny(value, "", 0, nil)))
}

func sanitizeAttr(attr slog.Attr) slog.Attr {
	attr.Value = attr.Value.Resolve()
	if isSecretKey(attr.Key) {
		attr.Value = slog.StringValue(Replacement)
		return attr
	}
	if attr.Value.Kind() == slog.KindGroup {
		group := attr.Value.Group()
		for i := range group {
			group[i] = sanitizeAttr(group[i])
		}
		attr.Value = slog.GroupValue(group...)
		return attr
	}
	if attr.Value.Kind() == slog.KindString {
		attr.Value = slog.StringValue(RedactText(attr.Value.String()))
		return attr
	}
	if attr.Value.Kind() == slog.KindAny {
		attr.Value = slog.AnyValue(sanitizeAny(attr.Value.Any(), attr.Key, 0, nil))
	}
	return attr
}

type visit struct {
	typ reflect.Type
	ptr uintptr
}

func sanitizeAny(value any, key string, depth int, seen map[visit]struct{}) any {
	if isSecretKey(key) {
		return Replacement
	}
	if value == nil {
		return nil
	}
	if err, ok := value.(error); ok {
		return RedactText(err.Error())
	}
	if stringer, ok := value.(fmt.Stringer); ok {
		return RedactText(safeString(stringer))
	}
	return sanitizeReflect(reflect.ValueOf(value), key, depth, seen)
}

func sanitizeReflect(value reflect.Value, key string, depth int, seen map[visit]struct{}) any {
	if !value.IsValid() {
		return nil
	}
	if isSecretKey(key) {
		return Replacement
	}
	if depth >= 8 {
		return "[VALUE OMITTED]"
	}

	for value.Kind() == reflect.Interface || value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil
		}
		if value.Kind() == reflect.Pointer {
			if seen == nil {
				seen = make(map[visit]struct{})
			}
			current := visit{typ: value.Type(), ptr: value.Pointer()}
			if _, ok := seen[current]; ok {
				return "[CYCLE]"
			}
			seen[current] = struct{}{}
			defer delete(seen, current)
		}
		value = value.Elem()
	}

	if value.CanInterface() {
		if err, ok := value.Interface().(error); ok {
			return RedactText(err.Error())
		}
		if stringer, ok := value.Interface().(fmt.Stringer); ok {
			return RedactText(safeString(stringer))
		}
	}

	switch value.Kind() {
	case reflect.String:
		return RedactText(value.String())
	case reflect.Bool:
		return value.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Interface()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return value.Interface()
	case reflect.Float32, reflect.Float64:
		return value.Interface()
	case reflect.Struct:
		if isSteamQRChallenge(value.Type()) {
			return map[string]any{"Version": value.FieldByName("Version").Interface(), "ClientID": Replacement}
		}
		result := make(map[string]any)
		typ := value.Type()
		for i := 0; i < value.NumField(); i++ {
			field := typ.Field(i)
			if field.PkgPath != "" {
				continue
			}
			name := diagnosticFieldName(field)
			if name == "-" || name == "" {
				continue
			}
			result[name] = sanitizeReflect(value.Field(i), name, depth+1, seen)
		}
		return result
	case reflect.Map:
		result := make(map[string]any)
		iter := value.MapRange()
		for iter.Next() {
			mapKey := fmt.Sprint(iter.Key().Interface())
			result[mapKey] = sanitizeReflect(iter.Value(), mapKey, depth+1, seen)
		}
		return result
	case reflect.Slice, reflect.Array:
		result := make([]any, value.Len())
		for i := 0; i < value.Len(); i++ {
			result[i] = sanitizeReflect(value.Index(i), key, depth+1, seen)
		}
		return result
	default:
		if value.CanInterface() {
			return value.Interface()
		}
		return "[VALUE OMITTED]"
	}
}

func diagnosticFieldName(field reflect.StructField) string {
	for _, tagName := range [2]string{"json", "yaml"} {
		if raw := field.Tag.Get(tagName); raw != "" {
			if tag, _, _ := strings.Cut(raw, ","); tag != "" {
				return tag
			}
		}
	}
	return field.Name
}

func isSteamQRChallenge(typ reflect.Type) bool {
	return typ.Name() == "Challenge" && strings.HasSuffix(typ.PkgPath(), "/internal/steamguard/qr")
}

func isSecretKey(key string) bool {
	if key == "" {
		return false
	}
	var stackBuf [64]byte
	var buf []byte
	if len(key) <= len(stackBuf) {
		buf = stackBuf[:0]
	} else {
		buf = make([]byte, 0, len(key))
	}
	for i := 0; i < len(key); i++ {
		c := key[i]
		if c >= 0x80 {
			return isSecretKeyUnicode(key)
		}
		if c == '_' || c == '-' || c == '.' || c == ' ' {
			continue
		}
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		buf = append(buf, c)
	}
	return matchNormalizedSecretKeyBytes(buf)
}

func isSecretKeyUnicode(key string) bool {
	normalized := secretKeyReplacer.Replace(strings.ToLower(key))
	switch normalized {
	case "password", "passphrase", "apppassword", "steamguardpassword",
		"sharedsecret", "identitysecret", "secret1", "revocationcode",
		"token", "accesstoken", "refreshtoken", "oauthtoken", "bearertoken",
		"authorization", "session", "sessionid", "steamlogin", "steamloginsecure",
		"webcookie", "cookie", "setcookie", "qrchallenge", "qrauthchallenge", "challenge":
		return true
	}
	return strings.HasSuffix(normalized, "password") || strings.HasSuffix(normalized, "secret") || strings.HasSuffix(normalized, "token")
}

func matchNormalizedSecretKeyBytes(buf []byte) bool {
	switch string(buf) {
	case "password", "passphrase", "apppassword", "steamguardpassword",
		"sharedsecret", "identitysecret", "secret1", "revocationcode",
		"token", "accesstoken", "refreshtoken", "oauthtoken", "bearertoken",
		"authorization", "session", "sessionid", "steamlogin", "steamloginsecure",
		"webcookie", "cookie", "setcookie", "qrchallenge", "qrauthchallenge", "challenge":
		return true
	}
	return bytes.HasSuffix(buf, suffixPassword) || bytes.HasSuffix(buf, suffixSecret) || bytes.HasSuffix(buf, suffixToken)
}

func safeString(value fmt.Stringer) (result string) {
	defer func() {
		if recover() != nil {
			result = "[STRING VALUE PANICKED]"
		}
	}()
	result = value.String()
	runtime.KeepAlive(value)
	return result
}
