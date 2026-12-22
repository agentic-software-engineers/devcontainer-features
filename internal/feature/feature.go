// Package feature reads the features of the repository: their folders, their metadata in key order,
// and the shared scripts their own scripts source.
package feature

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// MetadataFile is the name of the file that describes a feature.
const MetadataFile = "devcontainer-feature.json"

// Feature is one feature of the repository.
type Feature struct {
	// Name is the feature's folder name below src.
	Name string
	// Dir is the feature's folder.
	Dir string
	// Path is the feature's metadata file, relative to the repository root.
	Path string
	// Raw is the text of the metadata file.
	Raw []byte
	// Metadata is the decoded metadata, in the key order of the file.
	Metadata *Object
}

// Load reads every feature below the root's src folder, in name order.
func Load(root string) ([]Feature, error) {
	paths, err := filepath.Glob(filepath.Join(root, "src", "*", MetadataFile))
	// Hand back a feature pattern that fails to match
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)

	features := make([]Feature, 0, len(paths))
	// Read and decode each feature's metadata
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		// Hand back metadata that fails to read
		if err != nil {
			return nil, err
		}
		doc, err := Decode(raw)
		// Hand the error back with what it concerns
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		dir := filepath.Dir(path)
		name := filepath.Base(dir)
		features = append(features, Feature{
			Name:     name,
			Dir:      dir,
			Path:     filepath.Join("src", name, MetadataFile),
			Raw:      raw,
			Metadata: doc,
		})
	}
	return features, nil
}

// Sources reports whether the feature's script sources the named shared script.
func (f Feature) Sources(script, shared string) bool {
	text, err := os.ReadFile(filepath.Join(f.Dir, script))
	return err == nil && strings.Contains(string(text), "/"+shared+`"`)
}

// Ships reports whether the feature's folder holds the named file.
func (f Feature) Ships(name string) bool {
	info, err := os.Stat(filepath.Join(f.Dir, name))
	return err == nil && info.Mode().IsRegular()
}

// Object is a JSON object that keeps its keys in the order they arrived.
type Object struct {
	keys   []string
	values map[string]any
}

// Keys returns the object's keys in order.
func (o *Object) Keys() []string { return o.keys }

// Get follows the keys through nested objects and returns the value at the end.
func (o *Object) Get(keys ...string) (any, bool) {
	var value any = o
	// Step into one nested object per key
	for _, key := range keys {
		object, isObject := value.(*Object)
		// Find the path's end inside an object
		if !isObject {
			return nil, false
		}
		next, present := object.values[key]
		// Find each key the path names
		if !present {
			return nil, false
		}
		value = next
	}
	return value, true
}

// Set puts the value at the end of the keys, adding each object the path needs.
func (o *Object) Set(value any, keys ...string) {
	object := o
	// Step into, or add, one nested object per key before the last
	for _, key := range keys[:len(keys)-1] {
		next, isObject := object.values[key].(*Object)
		// Add an object where the path needs one
		if !isObject {
			next = &Object{values: map[string]any{}}
			object.put(key, next)
		}
		object = next
	}
	object.put(keys[len(keys)-1], value)
}

// put sets a key, appending it to the order when it is new.
func (o *Object) put(key string, value any) {
	// Append a new key to the order
	if _, present := o.values[key]; !present {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
}

// MarshalJSON writes the object with its keys in order.
func (o *Object) MarshalJSON() ([]byte, error) {
	var out bytes.Buffer
	out.WriteByte('{')
	// Write each member in order
	for i, key := range o.keys {
		// Separate this member from the one before
		if i > 0 {
			out.WriteByte(',')
		}
		name, err := marshal(key)
		// Hand back a key that fails to encode
		if err != nil {
			return nil, err
		}
		value, err := marshal(o.values[key])
		// Hand back a value that fails to encode
		if err != nil {
			return nil, err
		}
		out.Write(name)
		out.WriteByte(':')
		out.Write(value)
	}
	out.WriteByte('}')
	return out.Bytes(), nil
}

// Decode reads a JSON document whose top level is an object, keeping key order and number spelling.
func Decode(data []byte) (*Object, error) {
	value, err := DecodeValue(data)
	// Hand back a document that fails to decode
	if err != nil {
		return nil, err
	}
	object, isObject := value.(*Object)
	// Ask for an object at the top level
	if !isObject {
		return nil, fmt.Errorf("the document holds a %T at its top level, where an object belongs", value)
	}
	return object, nil
}

// DecodeValue reads a JSON document of any kind, with each object in key order and each number as spelled.
func DecodeValue(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	value, err := decodeValue(decoder)
	// Hand back a document that fails to decode
	if err != nil {
		return nil, err
	}
	// Take the document as one value followed by its end
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("the document continues after its first value")
	}
	return value, nil
}

// decodeValue reads one value: an ordered object, a list, or a scalar.
func decodeValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	// Hand back a token that fails to read
	if err != nil {
		return nil, err
	}
	delim, isDelim := token.(json.Delim)
	// Hand a scalar back as it is
	if !isDelim {
		return token, nil
	}
	// Read the members of an object in order
	if delim == '{' {
		object := &Object{values: map[string]any{}}
		// Read each key and its value until the object closes
		for decoder.More() {
			keyToken, err := decoder.Token()
			// Hand back a key that fails to read
			if err != nil {
				return nil, err
			}
			value, err := decodeValue(decoder)
			// Hand back an object value that fails to decode
			if err != nil {
				return nil, err
			}
			key := keyToken.(string)
			// Take each key once, so every value of the document reaches the checks
			if _, present := object.values[key]; present {
				return nil, fmt.Errorf("the object holds the key %q twice", key)
			}
			object.put(key, value)
		}
		_, err := decoder.Token()
		return object, err
	}
	list := []any{}
	// Read each item until the list closes
	for decoder.More() {
		value, err := decodeValue(decoder)
		// Hand back a list item that fails to decode
		if err != nil {
			return nil, err
		}
		list = append(list, value)
	}
	_, err = decoder.Token()
	return list, err
}

// Encode writes a document in the repository's format: two-space indents, characters as they are,
// and a closing newline.
func Encode(doc *Object) ([]byte, error) {
	compact, err := marshal(doc)
	// Hand back a document that fails to encode
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	// Hand back JSON that fails to indent
	if err := json.Indent(&out, compact, "", "  "); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	return out.Bytes(), nil
}

// marshal writes one value with characters as they are.
func marshal(value any) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	// Hand back a value that fails to encode
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimRight(out.Bytes(), "\n"), nil
}
