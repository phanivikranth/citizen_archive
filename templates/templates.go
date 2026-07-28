package templates

import (
	"embed"
	"html/template"
)

//go:embed layout.html index.html fragments/*.html
var files embed.FS

func Parse() (*template.Template, error) {
	funcMap := template.FuncMap{
		"photoImageURL": func(id int64) string {
			return "/photos/" + itoa(id) + "/image"
		},
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
		"ge":  func(a, b int) bool { return a >= b },
		"le":  func(a, b int) bool { return a <= b },
		"slice": func(vals ...int) []int { return vals },
		"truncate": func(s string, n int) string {
			if n <= 0 || len(s) <= n {
				return s
			}
			return s[:n-1] + "…"
		},
	}
	return template.New("layout.html").Funcs(funcMap).ParseFS(files, "layout.html", "index.html", "fragments/*.html")
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
