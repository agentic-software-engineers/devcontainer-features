package check

import (
	"encoding/json"

	"github.com/agentic-software-engineers/devcontainer-features/internal/feature"
)

// entryField returns a field of an object entry, and nil for any other entry.
func entryField(entry any, name string) any {
	object, isObject := entry.(*feature.Object)
	// Read fields from an object only
	if !isObject {
		return nil
	}
	value, _ := object.Get(name)
	return value
}

// empty reports whether a value is null, false, zero, an empty text or an empty list.
func empty(value any) bool {
	// Compare the value with the empty value of its type
	switch value := value.(type) {
	case nil:
		return true
	case bool:
		return !value
	case string:
		return value == ""
	case []any:
		return len(value) == 0
	case json.Number:
		number, err := value.Float64()
		return err == nil && number == 0
	}
	return false
}

// text returns a value as text, with a text as it is and any other value in its JSON spelling.
func text(value any) string {
	// Take a text as it is
	if value, isString := value.(string); isString {
		return value
	}
	out, _ := json.Marshal(value)
	return string(out)
}
