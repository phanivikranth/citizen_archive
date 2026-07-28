package staticfiles

import "embed"

//go:embed app.js styles.css
var FS embed.FS
