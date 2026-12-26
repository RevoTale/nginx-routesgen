// Package nginx embeds the shared configuration shipped with the routesgen binary.
package nginx

import "embed"

// Files contains the base configuration relative to /etc/nginx.
//
//go:embed nginx.conf includes/*.conf
var Files embed.FS
