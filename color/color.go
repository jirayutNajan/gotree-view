package color

var Color = map[string]string{
	// Directory
	"dir": "\033[1;31m", // Red

	// Systems & Compiled
	"c":     "\033[34m", // Blue
	"h":     "\033[94m", // Bright Blue
	"cpp":   "\033[34m", // Blue
	"cc":    "\033[34m", // Blue
	"hpp":   "\033[94m", // Bright Blue
	"cs":    "\033[32m", // Green
	"go":    "\033[36m", // Cyan
	"mod":   "\033[96m", // Bright Cyan
	"sum":   "\033[96m", // Bright Cyan
	"rs":    "\033[31m", // Red
	"zig":   "\033[33m", // Yellow
	"swift": "\033[91m", // Bright Red

	// JVM & Mobile
	"java":   "\033[31m", // Red
	"class":  "\033[90m", // Dark Gray
	"jar":    "\033[31m", // Red
	"kt":     "\033[35m", // Magenta
	"kts":    "\033[35m", // Magenta
	"scala":  "\033[31m", // Red
	"groovy": "\033[36m", // Cyan
	"gradle": "\033[36m", // Cyan
	"dart":   "\033[36m", // Cyan

	// Web & Frontend
	"html":   "\033[31m", // Red
	"htm":    "\033[31m", // Red
	"css":    "\033[35m", // Magenta
	"scss":   "\033[95m", // Bright Magenta
	"sass":   "\033[95m", // Bright Magenta
	"less":   "\033[34m", // Blue
	"js":     "\033[33m", // Yellow
	"mjs":    "\033[33m", // Yellow
	"cjs":    "\033[33m", // Yellow
	"jsx":    "\033[93m", // Bright Yellow
	"ts":     "\033[34m", // Blue
	"mts":    "\033[34m", // Blue
	"cts":    "\033[34m", // Blue
	"tsx":    "\033[36m", // Cyan
	"vue":    "\033[32m", // Green
	"svelte": "\033[91m", // Bright Red
	"astro":  "\033[95m", // Bright Magenta

	// Backend, Scripting & Functional
	"py":    "\033[32m", // Green
	"ipynb": "\033[93m", // Bright Yellow
	"php":   "\033[35m", // Magenta
	"rb":    "\033[31m", // Red
	"erb":   "\033[31m", // Red
	"lua":   "\033[34m", // Blue
	"pl":    "\033[36m", // Cyan
	"ex":    "\033[35m", // Magenta
	"exs":   "\033[35m", // Magenta
	"erl":   "\033[31m", // Red
	"hs":    "\033[35m", // Magenta
	"clj":   "\033[32m", // Green
	"r":     "\033[34m", // Blue

	// Shell, DevOps & Infrastructure
	"sh":         "\033[32m", // Green
	"bash":       "\033[32m", // Green
	"zsh":        "\033[32m", // Green
	"fish":       "\033[32m", // Green
	"ps1":        "\033[34m", // Blue
	"bat":        "\033[32m", // Green
	"cmd":        "\033[32m", // Green
	"dockerfile": "\033[36m", // Cyan
	"tf":         "\033[35m", // Magenta
	"tfvars":     "\033[35m", // Magenta
	"hcl":        "\033[35m", // Magenta
	"makefile":   "\033[33m", // Yellow

	// Data, Schema & Query
	"sql":     "\033[33m", // Yellow
	"graphql": "\033[95m", // Bright Magenta
	"gql":     "\033[95m", // Bright Magenta
	"proto":   "\033[36m", // Cyan
	"prisma":  "\033[36m", // Cyan
	"csv":     "\033[32m", // Green

	// Config, Lock & Docs
	"json":  "\033[33m", // Yellow
	"jsonc": "\033[33m", // Yellow
	"yaml":  "\033[31m", // Red
	"yml":   "\033[31m", // Red
	"toml":  "\033[33m", // Yellow
	"xml":   "\033[33m", // Yellow
	"ini":   "\033[37m", // White
	"conf":  "\033[37m", // White
	"env":   "\033[91m", // Bright Red
	"lock":  "\033[90m", // Dark Gray
	"md":    "\033[35m", // Magenta
	"mdx":   "\033[95m", // Bright Magenta
	"txt":   "\033[37m", // White
	"log":   "\033[90m", // Dark Gray

	// Reset
	"reset": "\033[0m", // Reset
}
