package js

import (
	"embed"

	"github.com/dop251/goja"
)

//go:embed docs/*.md
var docsFS embed.FS

const docsName = "docs"

var docNames = []string{"main", "config", "cli"}

func Doc(name string) string {
	text, _ := docsFS.ReadFile(docsName + "/" + name + ".md")
	return string(text)
}

func bindDocs(rt *goja.Runtime) {
	docs := rt.NewObject()
	for _, name := range docNames {
		docs.DefineDataProperty(name, rt.ToValue(Doc(name)), goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_TRUE)
	}
	freeze, _ := goja.AssertFunction(rt.Get("Object").ToObject(rt).Get("freeze"))
	_, _ = freeze(nil, docs)
	rt.GlobalObject().DefineDataProperty(docsName, docs, goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_TRUE)
}
