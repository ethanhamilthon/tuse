package agent

import (
	"embed"

	"github.com/dop251/goja"
)

//go:embed docs/*.md
var docsFS embed.FS

func bindDocs(vm *goja.Runtime) {
	docs := vm.NewObject()
	for _, name := range []string{"main", "config", "cli"} {
		text, _ := docsFS.ReadFile("docs/" + name + ".md")
		docs.DefineDataProperty(name, vm.ToValue(string(text)), goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_TRUE)
	}
	freeze, _ := goja.AssertFunction(vm.Get("Object").ToObject(vm).Get("freeze"))
	freeze(nil, docs)
	vm.GlobalObject().DefineDataProperty("docs", docs, goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_TRUE)
}
