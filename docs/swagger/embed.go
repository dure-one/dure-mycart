package swagger

import "embed"

//go:embed index.html index.css oauth2-redirect.html swagger-initializer.js
//go:embed swagger-ui-bundle.js swagger-ui-bundle.js.map
//go:embed swagger-ui-standalone-preset.js swagger-ui-standalone-preset.js.map
//go:embed swagger-ui.css swagger-ui.css.map
//go:embed swagger.json swagger.yaml
//go:embed favicon-16x16.png favicon-32x32.png
var FS embed.FS
