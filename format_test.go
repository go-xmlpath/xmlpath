package xmlpath_test

import (
	"fmt"
	"strings"
	"testing"

	"gopkg.in/xmlpath.v2"
)

func TestNodeGoString(t *testing.T) {
	root, err := xmlpath.Parse(strings.NewReader("<root>text</root>"))
	if err != nil {
		t.Fatal(err)
	}
	iter := xmlpath.MustCompile("/root").Iter(root)
	if !iter.Next() {
		t.Fatal("missing root element")
	}
	node := iter.Node()
	for _, value := range []interface{}{node, *node} {
		if _, ok := value.(fmt.GoStringer); !ok {
			t.Fatalf("%T does not implement fmt.GoStringer", value)
		}
		if got := fmt.Sprintf("%#v", value); !strings.Contains(got, "root") {
			t.Errorf("missing element name in %q", got)
		}
	}
}
