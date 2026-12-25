package harness

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// Contract is the published OpenAPI document. Every request made through
// Client is checked against it, so the document cannot drift from the server.
type Contract struct {
	document map[string]any
	paths    []contractPath
}

type contractPath struct {
	template string
	pattern  *regexp.Regexp
	literal  int
	methods  map[string]any
}

// LoadContract parses api/openapi.yaml once.
var LoadContract = sync.OnceValues(func() (*Contract, error) {
	_, file, _, _ := runtime.Caller(0)
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(file), "../../../api/openapi.yaml"))
	if err != nil {
		return nil, err
	}
	contract := &Contract{}
	if err := yaml.Unmarshal(raw, &contract.document); err != nil {
		return nil, err
	}
	parameter := regexp.MustCompile(`\\\{\w+\\\}`)
	for template, methods := range object(contract.document["paths"]) {
		expression := parameter.ReplaceAllString(regexp.QuoteMeta(template), `[^/]+`)
		contract.paths = append(contract.paths, contractPath{template: template, pattern: regexp.MustCompile("^" + expression + "$"), literal: strings.Count(template, "/")*10 - strings.Count(template, "{"), methods: object(methods)})
	}
	slices.SortFunc(contract.paths, func(a, b contractPath) int { return b.literal - a.literal })
	return contract, nil
})

func object(value any) map[string]any {
	output, _ := value.(map[string]any)
	return output
}

// Operations lists "METHOD /path" for every documented operation.
func (c *Contract) Operations() []string {
	output := []string{}
	for _, path := range c.paths {
		for method := range path.methods {
			output = append(output, strings.ToUpper(method)+" "+path.template)
		}
	}
	slices.Sort(output)
	return output
}

func (c *Contract) resolve(schema map[string]any) map[string]any {
	for {
		reference, ok := schema["$ref"].(string)
		if !ok {
			return schema
		}
		current := any(c.document)
		for part := range strings.SplitSeq(strings.TrimPrefix(reference, "#/"), "/") {
			current = object(current)[part]
		}
		schema = object(current)
	}
}

// Check compares one exchange with the document.
func (c *Contract) Check(request *http.Request, requestBody []byte, response Response) error {
	var operation map[string]any
	var template string
	for _, path := range c.paths {
		if path.pattern.MatchString(request.URL.Path) {
			operation, template = object(path.methods[strings.ToLower(request.Method)]), path.template
			break
		}
	}
	if operation == nil {
		if response.Status == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("%s %s is not documented", request.Method, request.URL.Path)
	}
	where := request.Method + " " + template
	responses := object(operation["responses"])
	documented, ok := responses[fmt.Sprint(response.Status)]
	if !ok {
		if response.Status < 400 {
			return fmt.Errorf("%s returns undocumented status %d", where, response.Status)
		}
		documented = responses["default"]
	}
	content := object(c.resolve(object(documented))["content"])
	mediaType, _, _ := strings.Cut(response.Header.Get("Content-Type"), ";")
	switch {
	case len(content) == 0:
		if len(response.Body) != 0 {
			return fmt.Errorf("%s returns an undocumented body for %d", where, response.Status)
		}
	case content[mediaType] == nil:
		return fmt.Errorf("%s returns undocumented media type %q for %d", where, mediaType, response.Status)
	case mediaType == "application/json":
		if err := c.validateJSON(object(object(content[mediaType])["schema"]), response.Body); err != nil {
			return fmt.Errorf("%s response %d: %w", where, response.Status, err)
		}
	}
	if response.Status >= 300 {
		return nil
	}
	for name := range request.URL.Query() {
		if !slices.ContainsFunc(list(operation["parameters"]), func(item any) bool {
			parameter := c.resolve(object(item))
			return parameter["in"] == "query" && parameter["name"] == name
		}) {
			return fmt.Errorf("%s accepts undocumented query parameter %q", where, name)
		}
	}
	if body := object(operation["requestBody"]); body != nil {
		if err := c.validateJSON(object(object(object(body["content"])["application/json"])["schema"]), requestBody); err != nil {
			return fmt.Errorf("%s request: %w", where, err)
		}
	}
	return nil
}

func (c *Contract) validateJSON(schema map[string]any, raw []byte) error {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	return c.validate(schema, value, "$")
}

func list(value any) []any {
	output, _ := value.([]any)
	return output
}

func kinds(value any) []any {
	if values, ok := value.([]any); ok {
		return values
	}
	return []any{value}
}

func matches(kind any, value any) bool {
	switch typed := value.(type) {
	case nil:
		return kind == "null"
	case string:
		return kind == "string"
	case bool:
		return kind == "boolean"
	case float64:
		return kind == "number" || kind == "integer" && typed == float64(int64(typed))
	case []any:
		return kind == "array"
	case map[string]any:
		return kind == "object"
	}
	return false
}

// validate covers the JSON Schema keywords the document uses.
func (c *Contract) validate(schema map[string]any, value any, path string) error {
	schema = c.resolve(schema)
	if options := list(schema["anyOf"]); options != nil {
		var last error
		for _, option := range options {
			if last = c.validate(object(option), value, path); last == nil {
				return nil
			}
		}
		return last
	}
	if kind := schema["type"]; kind != nil && !slices.ContainsFunc(kinds(kind), func(item any) bool { return matches(item, value) }) {
		return fmt.Errorf("%s is %T, want %v", path, value, kind)
	}
	if allowed := list(schema["enum"]); allowed != nil && !slices.Contains(allowed, value) {
		return fmt.Errorf("%s = %v is not one of %v", path, value, allowed)
	}
	switch typed := value.(type) {
	case []any:
		for index, item := range typed {
			if err := c.validate(object(schema["items"]), item, fmt.Sprintf("%s[%d]", path, index)); err != nil {
				return err
			}
		}
	case map[string]any:
		properties := object(schema["properties"])
		for _, name := range list(schema["required"]) {
			if _, present := typed[name.(string)]; !present {
				return fmt.Errorf("%s.%s is missing", path, name)
			}
		}
		for name, item := range typed {
			if property, known := properties[name]; known {
				if err := c.validate(object(property), item, path+"."+name); err != nil {
					return err
				}
				continue
			}
			switch extra := schema["additionalProperties"].(type) {
			case bool:
				if !extra {
					return fmt.Errorf("%s.%s is not documented", path, name)
				}
			case map[string]any:
				if err := c.validate(extra, item, path+"."+name); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
