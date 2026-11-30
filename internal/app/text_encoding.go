package app

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"github.com/saintfish/chardet"
	"golang.org/x/text/encoding/htmlindex"
)

var (
	utf16LEBOM = []byte{0xff, 0xfe}
	utf16BEBOM = []byte{0xfe, 0xff}
)

// decodeText converts one-shot command output to Unicode. Valid UTF-8 is kept
// byte-for-byte; legacy encodings are detected only after UTF-8, BOM, and
// known non-UTF-8 target locale checks. Unknown locales use detection first.
func decodeText(data []byte, localeHint ...string) string {
	if len(data) == 0 {
		return ""
	}
	if utf8.Valid(data) {
		return string(data)
	}

	if bytes.HasPrefix(data, utf16LEBOM) {
		if decoded, ok := decodeWithEncoding("utf-16le", data[len(utf16LEBOM):]); ok {
			return decoded
		}
	}
	if bytes.HasPrefix(data, utf16BEBOM) {
		if decoded, ok := decodeWithEncoding("utf-16be", data[len(utf16BEBOM):]); ok {
			return decoded
		}
	}

	for _, hint := range localeHint {
		if strings.TrimSpace(hint) == "" {
			continue
		}
		name := localeToEncoding(hint)
		if name != "utf-8" {
			if decoded, ok := decodeWithEncoding(name, data); ok {
				return decoded
			}
		}
		break
	}

	if result, err := chardet.NewTextDetector().DetectBest(data); err == nil && result != nil {
		if decoded, ok := decodeWithEncoding(result.Charset, data); ok {
			return decoded
		}
	}

	for _, hint := range localeHint {
		if strings.TrimSpace(hint) == "" {
			continue
		}
		if decoded, ok := decodeWithEncoding(localeToEncoding(hint), data); ok {
			return decoded
		}
		break
	}

	// The result must always be safe to hand to Wails/JSON even when the input
	// is truncated or no detector recognizes it.
	return strings.ToValidUTF8(string(data), "\ufffd")
}

func decodeWithEncoding(name string, data []byte) (string, bool) {
	// chardet reports the IANA spelling; WHATWG/htmlindex uses "gb18030".
	if strings.EqualFold(name, "GB-18030") {
		name = "gb18030"
	}
	enc, err := htmlindex.Get(name)
	if err != nil {
		return "", false
	}
	decoded, err := enc.NewDecoder().String(string(data))
	if err != nil || !utf8.ValidString(decoded) {
		return "", false
	}
	return decoded, true
}

// sessionTextEncoding selects a streaming shell decoder from target metadata.
// Explicit codesets are authoritative. Bare IETF tags imply a legacy code page
// only on Windows; Unix targets commonly report the same tags for UTF-8.
func sessionTextEncoding(goos, locale string) string {
	if name, ok := explicitLocaleEncoding(locale); ok {
		return name
	}
	if strings.Contains(strings.ToLower(goos), "windows") {
		return localeToEncoding(locale)
	}
	return "utf-8"
}

// localeToEncoding maps a target locale to a canonical WHATWG encoding name.
// It deliberately knows nothing about the operator's UI language. Task 2 uses
// the same names to construct streaming TextDecoder instances for shell output.
func localeToEncoding(locale string) string {
	locale = strings.TrimSpace(locale)
	if locale == "" {
		return "utf-8"
	}

	// An explicit codeset is more precise than a language default, for example
	// ja_JP.EUC-JP or ru_RU.CP1251.
	if name, ok := explicitLocaleEncoding(locale); ok {
		return name
	}

	normalized := strings.ToLower(strings.ReplaceAll(locale, "_", "-"))
	if dot := strings.IndexByte(normalized, '.'); dot >= 0 {
		normalized = normalized[:dot]
	}
	if at := strings.IndexByte(normalized, '@'); at >= 0 {
		normalized = normalized[:at]
	}
	if normalized == "c" || normalized == "posix" {
		return "utf-8"
	}

	language := normalized
	if dash := strings.IndexByte(normalized, '-'); dash >= 0 {
		language = normalized[:dash]
	}
	switch language {
	case "zh":
		if strings.Contains(normalized, "hant") || strings.HasPrefix(normalized, "zh-tw") ||
			strings.HasPrefix(normalized, "zh-hk") || strings.HasPrefix(normalized, "zh-mo") {
			return "big5"
		}
		return "gb18030"
	case "ja":
		return "shift_jis"
	case "ko":
		return "euc-kr"
	case "ru", "uk", "be", "bg", "kk", "ky", "mk", "mn", "sr", "tg", "tt":
		return "windows-1251"
	case "cs", "hu", "pl", "sk", "sl", "hr", "bs", "ro", "sq":
		return "windows-1250"
	case "el":
		return "windows-1253"
	case "tr", "az", "ku":
		return "windows-1254"
	case "he":
		return "windows-1255"
	case "ar", "fa", "ur":
		return "windows-1256"
	case "et", "lt", "lv":
		return "windows-1257"
	case "vi":
		return "windows-1258"
	case "th":
		return "windows-874"
	case "en", "de", "fr", "es", "it", "pt", "nl", "ca", "da", "fi", "is", "no", "sv", "id", "ms":
		return "windows-1252"
	default:
		return "utf-8"
	}
}

func explicitLocaleEncoding(locale string) (string, bool) {
	dot := strings.IndexByte(locale, '.')
	if dot < 0 {
		return "", false
	}
	codeset := locale[dot+1:]
	if at := strings.IndexByte(codeset, '@'); at >= 0 {
		codeset = codeset[:at]
	}
	return canonicalEncodingName(codeset)
}

func canonicalEncodingName(name string) (string, bool) {
	enc, err := htmlindex.Get(name)
	if err != nil {
		return "", false
	}
	canonical, err := htmlindex.Name(enc)
	if err != nil {
		return "", false
	}
	return canonical, true
}
