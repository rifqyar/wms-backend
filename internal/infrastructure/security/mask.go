package security

import (
	"encoding/json"
	"strings"
)

const MaskValue = "***MASKED***"

var sensitiveKeyFragments = []string{
	"password", "passwd", "secret", "token", "apikey", "api_key", "authorization",
	"cookie", "session", "credential", "private_key", "client_secret", "access_key",
}

func MaskSensitiveJSON(raw []byte) []byte {
	if len(raw) == 0 {
		return []byte("{}")
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return []byte(`{"masked":true}`)
	}
	out, err := json.Marshal(MaskSensitiveValue(value))
	if err != nil || len(out) == 0 {
		return []byte("{}")
	}
	return out
}

func MaskSensitiveValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, nested := range v {
			if IsSensitiveKey(key) {
				out[key] = MaskValue
				continue
			}
			out[key] = MaskSensitiveValue(nested)
		}
		return out
	case []any:
		out := make([]any, 0, len(v))
		for _, nested := range v {
			out = append(out, MaskSensitiveValue(nested))
		}
		return out
	default:
		return v
	}
}

func MustMaskedJSON(value any, fallback any) []byte {
	out, err := json.Marshal(value)
	if err != nil || len(out) == 0 || string(out) == "null" {
		out, _ = json.Marshal(fallback)
	}
	return MaskSensitiveJSON(out)
}

func IsSensitiveKey(key string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(key), "-", "_"))
	for _, fragment := range sensitiveKeyFragments {
		if strings.Contains(normalized, fragment) {
			return true
		}
	}
	return false
}
