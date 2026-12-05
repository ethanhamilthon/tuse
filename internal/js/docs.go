package js

import (
	"embed"

	"github.com/dop251/goja"

	"tusev3/internal/entities"
)

//go:embed docs/*.md
var docsFS embed.FS

const docsName = "docs"

var docNames = []string{"main", "config", "cli"}

func Doc(name string) string {
	text, _ := docsFS.ReadFile(docsName + "/" + name + ".md")
	return string(text)
}

func (v *VM) bindDocs(rt *goja.Runtime) {
	docs := rt.NewObject()
	for _, name := range docNames {
		text := rt.ToValue(Doc(name))
		get := rt.ToValue(func(goja.FunctionCall) goja.Value {
			v.report(entities.Op{Kind: entities.OpDocs, Target: name})
			return text
		})
		if err := docs.DefineAccessorProperty(name, get, nil, goja.FLAG_FALSE, goja.FLAG_TRUE); err != nil {
			panic(err)
		}
	}
	freeze, _ := goja.AssertFunction(rt.Get("Object").ToObject(rt).Get("freeze"))
	_, _ = freeze(nil, docs)
	rt.GlobalObject().DefineDataProperty(docsName, docs, goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_TRUE)
}
