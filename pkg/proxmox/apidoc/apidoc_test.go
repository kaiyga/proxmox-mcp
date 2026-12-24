package apidoc

import (
	"strings"
	"testing"
)

const sample = `const apiSchema = [
 {"path":"/nodes","text":"nodes","info":{"GET":{"description":"Node index.","parameters":{"properties":{}}}},
  "children":[{"path":"/nodes/_upgrade_","info":{"GET":{"description":"protocol","parameters":{"properties":{}}}}},
   {"path":"/nodes/{node}/start","info":{"POST":{"description":"Start.","parameters":{"properties":{
     "node":{"type":"string","description":"The node."},
     "mode":{"type":"string","optional":1,"enum":["a","b"],"description":"Mode."}}}}}}]}
];
Ext.onReady(function() { var x = [1,2]; });
`

func TestParse(t *testing.T) {
	routes, err := Parse(strings.NewReader(sample))
	if err != nil || len(routes) != 2 {
		t.Fatalf("got %v, %v", routes, err)
	}
	if routes[0].Path != "/nodes" || routes[1].Method != "POST" || len(routes[1].Params) != 2 {
		t.Fatalf("unexpected: %+v", routes)
	}
	mode, node := routes[1].Params[0], routes[1].Params[1]
	if mode.Name != "mode" || mode.Required || len(mode.Enum) != 2 || !node.Required {
		t.Fatalf("params: %+v %+v", mode, node)
	}
}

func TestParseErrors(t *testing.T) {
	if _, err := Parse(strings.NewReader("nothing here")); err == nil {
		t.Error("want error")
	}
}
