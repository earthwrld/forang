package agent

// scripts_embed.go — insideembedscreenshot助handscriptthis（webshot/annotate），runwhenreleasetoworkdirectory。

import (
	_ "embed"
)

//go:embed scripts/webshot.py
var webshotScript string

//go:embed scripts/annotate.py
var annotateScript string
