package inspector

import (
	"bytes"
	"html/template"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

func syntaxHighlightCodeHTML(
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

	style, err := style.Builder().Add(chroma.LineHighlight, highlightColor).Build()
	if err != nil {
		return plainCodeHTML(source)
	}

	formatter := html.New(
		html.WithLineNumbers(true),
		html.HighlightLines([][2]int{{highlightLine, highlightLine}}),
		html.LineNumbersInTable(true),
		html.WithClasses(false),
	)

	iterator, err := lexer.Tokenise(nil, source)
	if err != nil {
		return plainCodeHTML(source)
	}

	var buf bytes.Buffer
	err = formatter.Format(&buf, style, iterator)
	if err != nil {
		return plainCodeHTML(source)
	}

	return template.HTML(buf.String())
}

func plainCodeHTML(source string) template.HTML {
	return template.HTML("<pre>" + template.HTMLEscapeString(source) + "</pre>")
}
