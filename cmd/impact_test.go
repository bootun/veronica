package cmd

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/bootun/veronica/astdiff"
	"github.com/bootun/veronica/parser"
)

func TestServiceMethodWildcard(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOWORK", "off")
	for file, src := range map[string]string{
		"go.mod": "module example.com/svc\n\ngo 1.20\n",
		"grpc.go": `package svc
type FooServer struct{}
func (*FooServer) Get() { helper() }
func (*FooServer) List() { helper() }
func (FooServer) Value() {}
func helper() {}
`,
		"other.go": "package svc\nfunc (*FooServer) Other() {}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	pkgs, err := parser.LoadPackages(dir)
	if err != nil {
		t.Fatal(err)
	}
	deps, err := parser.BuildDependency(pkgs)
	if err != nil {
		t.Fatal(err)
	}

	const prefix = "example.com/svc/"
	services := map[string]parser.Service{
		prefix + "grpc.go:(*FooServer).*":   {Name: "foo"},
		prefix + "grpc.go:(*FooServer).Get": {Name: "get"},
	}
	for _, tc := range []struct {
		id   string
		kind astdiff.ChangeType
		want []string
	}{
		{"grpc.go:helper", astdiff.ChangeTypeModified, []string{"foo", "get"}},
		{"grpc.go:(*FooServer).Get", astdiff.ChangeTypeAdded, []string{"foo", "get"}},
		{"grpc.go:(*FooServer).List", astdiff.ChangeTypeRemoved, []string{"foo"}},
		{"grpc.go:(FooServer).Value", astdiff.ChangeTypeModified, []string{}},
		{"other.go:(*FooServer).Other", astdiff.ChangeTypeModified, []string{}},
	} {
		changes := []astdiff.Change{{ObjectID: prefix + tc.id, Type: tc.kind}}
		got := getEffectedServices(services, deps, deps, changes)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.id, got, tc.want)
		}
	}
}
