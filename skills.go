// Package mcpserverguide embeds the Bitly MCP skills from this repository so Go
// consumers can import them directly without duplicating the markdown files.
package mcpserverguide

import "embed"

// Skills contains the skills/ directory from this repository.
//
//go:embed skills
var Skills embed.FS
