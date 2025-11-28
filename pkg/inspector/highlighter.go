package inspector

import (
	"bytes"
	"html/template"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

func highlightSource(
	source string,
	lang string,
	highlightLine int,
	dark bool,
) template.HTML {
	lexer := lexers.Get(lang)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)

	styleName := "github"
	if dark {
		styleName = "github-dark"
	}

	style := styles.Get(styleName)
	if style == nil {
		style = styles.Fallback
	}

	highlightColor := "bg:#fff8c5"
	if dark {
		highlightColor = "bg:#2d2610"
	}
	customStyle, _ := style.Builder().Add(chroma.LineHighlight, highlightColor).Build()

	formatter := html.New(
		html.WithLineNumbers(true),
		html.HighlightLines([][2]int{{highlightLine, highlightLine}}),
		html.LineNumbersInTable(true),
		html.WithClasses(false),
	)

	style = customStyle

	iterator, err := lexer.Tokenise(nil, source)
	if err != nil {
		return template.HTML("<pre>" + template.HTMLEscapeString(source) + "</pre>")
	}

	var buf bytes.Buffer
	err = formatter.Format(&buf, style, iterator)
	if err != nil {
		return template.HTML("<pre>" + template.HTMLEscapeString(source) + "</pre>")
	}

	return template.HTML(buf.String())
}
