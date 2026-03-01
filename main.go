package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	ghtml "github.com/yuin/goldmark/renderer/html"
)

const htmlTmpl = `<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<style>
body {
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif;
  font-size: 16px;
  line-height: 1.6;
  color: #24292e;
  padding: 40px;
  max-width: 960px;
  margin: 0 auto;
}
h1, h2, h3, h4, h5, h6 {
  margin-top: 24px;
  margin-bottom: 16px;
  font-weight: 600;
  line-height: 1.25;
}
h1 { font-size: 2em;   border-bottom: 1px solid #eaecef; padding-bottom: 0.3em; }
h2 { font-size: 1.5em; border-bottom: 1px solid #eaecef; padding-bottom: 0.3em; }
h3 { font-size: 1.25em; }
code {
  background: rgba(27,31,35,.05);
  border-radius: 3px;
  font-size: 85%;
  padding: .2em .4em;
  font-family: SFMono-Regular, Consolas, "Liberation Mono", Menlo, monospace;
}
pre {
  background: #f6f8fa;
  border-radius: 6px;
  font-size: 85%;
  line-height: 1.45;
  overflow: auto;
  padding: 16px;
}
pre code { background: transparent; padding: 0; }
blockquote {
  border-left: 4px solid #dfe2e5;
  color: #6a737d;
  margin: 0;
  padding: 0 1em;
}
table { border-collapse: collapse; width: 100%; }
table th, table td {
  border: 1px solid #dfe2e5;
  padding: 6px 13px;
}
table tr:nth-child(even) { background: #f6f8fa; }
img { max-width: 100%; }
.mermaid { text-align: center; margin: 24px 0; }
</style>
</head>
<body>
{{.Content}}
<script src="https://cdn.jsdelivr.net/npm/mermaid@10/dist/mermaid.min.js"></script>
<script>
// Convert <pre><code class="language-mermaid"> to <div class="mermaid">
document.querySelectorAll('pre code.language-mermaid').forEach(function(el) {
  var div = document.createElement('div');
  div.className = 'mermaid';
  div.textContent = el.textContent;
  el.closest('pre').replaceWith(div);
});
mermaid.initialize({ startOnLoad: true, theme: 'default' });
</script>
</body>
</html>`

func main() {
	inputFile := flag.String("i", "", "input markdown file (default: stdin)")
	outputFile := flag.String("o", "output.pdf", "output file (.pdf / .png / .jpg)")
	fmtFlag := flag.String("f", "", "format override: pdf | png | jpg")
	wait := flag.Duration("wait", 3*time.Second, "extra time to wait for Mermaid rendering")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "md2pdf — convert Markdown to PDF or image\n")
		fmt.Fprintln(os.Stderr, "Usage:")
		fmt.Fprintln(os.Stderr, "  md2pdf [flags]")
		fmt.Fprintln(os.Stderr, "  cat README.md | md2pdf -o output.pdf")
		fmt.Fprintln(os.Stderr, "  md2pdf -i README.md -o output.png\n")
		fmt.Fprintln(os.Stderr, "Flags:")
		flag.PrintDefaults()
	}
	flag.Parse()

	// ── Read input ──────────────────────────────────────────────────────────
	var mdBytes []byte
	var err error
	if *inputFile == "" {
		mdBytes, err = io.ReadAll(os.Stdin)
	} else {
		mdBytes, err = os.ReadFile(*inputFile)
	}
	if err != nil {
		fatalf("read input: %v", err)
	}

	// ── Determine output format ─────────────────────────────────────────────
	outFmt := strings.ToLower(*fmtFlag)
	if outFmt == "" {
		switch strings.ToLower(filepath.Ext(*outputFile)) {
		case ".png":
			outFmt = "png"
		case ".jpg", ".jpeg":
			outFmt = "jpg"
		default:
			outFmt = "pdf"
		}
	}

	// ── Markdown → HTML body ────────────────────────────────────────────────
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(ghtml.WithUnsafe()),
	)
	var bodyBuf bytes.Buffer
	if err := md.Convert(mdBytes, &bodyBuf); err != nil {
		fatalf("convert markdown: %v", err)
	}

	// ── Inject into HTML template ───────────────────────────────────────────
	tmpl := template.Must(template.New("page").Parse(htmlTmpl))
	var fullHTML bytes.Buffer
	if err := tmpl.Execute(&fullHTML, map[string]template.HTML{
		"Content": template.HTML(bodyBuf.String()),
	}); err != nil {
		fatalf("render template: %v", err)
	}

	// ── Write temp HTML file ────────────────────────────────────────────────
	tmp, err := os.CreateTemp("", "md2pdf-*.html")
	if err != nil {
		fatalf("create temp file: %v", err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(fullHTML.Bytes()); err != nil {
		fatalf("write temp file: %v", err)
	}
	tmp.Close()

	fileURL := "file://" + tmp.Name()

	// ── Launch headless Chrome ──────────────────────────────────────────────
	ctx, cancel := chromedp.NewContext(context.Background(),
		chromedp.WithLogf(func(string, ...interface{}) {}), // suppress verbose logs
	)
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	fmt.Fprintf(os.Stderr, "rendering %s → %s ...\n", formatLabel(outFmt), *outputFile)

	switch outFmt {
	case "pdf":
		var buf []byte
		if err := chromedp.Run(ctx,
			chromedp.Navigate(fileURL),
			chromedp.Sleep(*wait),
			chromedp.ActionFunc(func(ctx context.Context) error {
				var err error
				buf, _, err = page.PrintToPDF().
					WithPrintBackground(true).
					WithMarginTop(0.5).
					WithMarginBottom(0.5).
					WithMarginLeft(0.5).
					WithMarginRight(0.5).
					Do(ctx)
				return err
			}),
		); err != nil {
			fatalf("generate PDF: %v", err)
		}
		writeOutput(*outputFile, buf)

	case "png", "jpg":
		var buf []byte
		if err := chromedp.Run(ctx,
			chromedp.EmulateViewport(1200, 900),
			chromedp.Navigate(fileURL),
			chromedp.Sleep(*wait),
			chromedp.FullScreenshot(&buf, 100),
		); err != nil {
			fatalf("capture screenshot: %v", err)
		}
		writeOutput(*outputFile, buf)

	default:
		fatalf("unknown format %q (use pdf, png, jpg)", outFmt)
	}

	fmt.Printf("✓ written to %s\n", *outputFile)
}

func writeOutput(path string, data []byte) {
	if err := os.WriteFile(path, data, 0644); err != nil {
		fatalf("write output: %v", err)
	}
}

func formatLabel(f string) string {
	switch f {
	case "pdf":
		return "PDF"
	case "png":
		return "PNG"
	case "jpg":
		return "JPEG"
	}
	return f
}

func fatalf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
