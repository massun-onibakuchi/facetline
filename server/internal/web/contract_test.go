package web_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

const contracts = "https://facetline.test/api/"

// contract checks answers against api/openapi.yaml.
type contract struct {
	mu       sync.Mutex
	compiler *jsonschema.Compiler
	compiled map[string]*jsonschema.Schema
	paths    map[string]map[string]any
}

func readContract(t *testing.T) *contract {
	c := &contract{compiler: jsonschema.NewCompiler(), compiled: map[string]*jsonschema.Schema{}}
	c.compiler.AssertFormat()
	for _, name := range []string{"openapi.yaml", "bot-protocol.schema.yaml"} {
		text, err := os.ReadFile("../../../api/" + name)
		if err != nil {
			t.Fatal(err)
		}
		var tree any
		if err := yaml.Unmarshal(text, &tree); err != nil {
			t.Fatal(err)
		}
		plain, err := json.Marshal(tree)
		if err != nil {
			t.Fatal(err)
		}
		document, err := jsonschema.UnmarshalJSON(bytes.NewReader(plain))
		if err != nil {
			t.Fatal(err)
		}
		if err := c.compiler.AddResource(contracts+name, document); err != nil {
			t.Fatal(err)
		}
		if name == "openapi.yaml" {
			var api struct{ Paths map[string]map[string]any }
			if err := json.Unmarshal(plain, &api); err != nil {
				t.Fatal(err)
			}
			c.paths = api.Paths
		}
	}
	return c
}

func (c *contract) schema(t *testing.T, pointer string) *jsonschema.Schema {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	if s := c.compiled[pointer]; s != nil {
		return s
	}
	s, err := c.compiler.Compile(contracts + "openapi.yaml#" + pointer)
	if err != nil {
		t.Fatalf("%s: %v", pointer, err)
	}
	c.compiled[pointer] = s
	return s
}

func (c *contract) check(t *testing.T, pointer string, body []byte) {
	t.Helper()
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(body))
	if err != nil {
		t.Errorf("%s: %v in %.200s", pointer, err, body)
		return
	}
	if err := c.schema(t, pointer).Validate(value); err != nil {
		t.Errorf("%s: %v\n%.600s", pointer, err, body)
	}
}

// answer checks the answer to an operation, given by method and path template.
func (c *contract) answer(t *testing.T, method, template string, status int, body []byte) {
	t.Helper()
	operation := c.paths[template][strings.ToLower(method)]
	if operation == nil {
		t.Fatalf("the contract has no %s %s", method, template)
	}
	if status >= 400 {
		c.check(t, "/components/schemas/Problem", body)
		return
	}
	responses := operation.(map[string]any)["responses"].(map[string]any)
	response, ok := responses[strconv.Itoa(status)].(map[string]any)
	if !ok {
		t.Errorf("%s %s: the contract knows no %d", method, template, status)
		return
	}
	if response["content"] == nil {
		if len(body) > 0 {
			t.Errorf("%s %s: a body where there should be none: %.200s", method, template, body)
		}
		return
	}
	escape := strings.NewReplacer("~", "~0", "/", "~1")
	c.check(t, "/paths/"+escape.Replace(template)+"/"+strings.ToLower(method)+"/responses/"+strconv.Itoa(status)+"/content/application~1json/schema", body)
}
