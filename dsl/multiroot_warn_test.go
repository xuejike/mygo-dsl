package dsl

import (
	"bytes"
	"log"
	"strings"
	"testing"
	"testing/fstest"
)

// TestMultiRootTemplateWarns 多根模板会渲染为空白，Load 时必须给出警告
func TestMultiRootTemplateWarns(t *testing.T) {
	src := `<template name="a"><row><text>x</text></row><text>y</text></template>`
	fsys := fstest.MapFS{"a.mgv": &fstest.MapFile{Data: []byte(src)}}
	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(old)
	doc, err := Load(fsys, []string{"a.mgv"}, WithLenient())
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range doc.Warnings {
		if strings.Contains(w, "根元素") {
			found = true
		}
	}
	if !found && !strings.Contains(buf.String(), "根元素") {
		t.Errorf("多根模板应产生警告，实际: %q", buf.String())
	}
}


