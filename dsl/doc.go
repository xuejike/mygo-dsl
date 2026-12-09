// Package dsl 提供 Vue 风格的声明式界面 DSL。
//
// 使用方式：
//
//	doc, err := dsl.Load(fs, files, dsl.WithViewModel("settings", &vm))
//	doc.Render(c, "settings")
package dsl
