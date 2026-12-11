package gui

import (
	_ "embed"
	"strings"
)

//go:embed ui.html
var uiHTML string

//go:embed style.css
var styleCSS string

//go:embed studio.js
var studioJS string

type App struct {
	page string
	call func(string, string, string) (int, string)
}

// Injektion des CSS in ui.html
func GetStudioHTML() string {
	page := strings.Replace(uiHTML, "{{CSS_CONTENT}}", styleCSS, 1)
	return strings.Replace(page, "{{JS_CONTENT}}", studioJS, 1)
}

func NewApp(page string, call func(string, string, string) (int, string)) *App {
	return &App{page: page, call: call}
}
