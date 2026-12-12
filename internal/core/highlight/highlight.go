// Package highlight tokenizes visible lines of large files into reusable byte spans.
package highlight

import "strings"

// Kind categorizes a syntax token for theme coloring.
type Kind uint8

const (
	Plain Kind = iota
	Keyword
	String
	Number
	Comment
	Key     // JSON keys, HTML attributes, YAML keys
	Tag     // HTML/XML tags, Markdown headings
	Punct   // Braces, brackets, operators
	Literal // true, false, null, nil
)

// Span is a byte range [Start, End) within a line with a token Kind.
type Span struct {
	Start int
	End   int
	Kind  Kind
}

// Language identifies a supported highlighting mode.
type Language uint8

const (
	LangPlain Language = iota
	LangJSON
	LangHTML
	LangMarkdown
	LangCode
)

// Detect returns the highlighter language from a filename or extension.
func Detect(filename string) Language {
	base := filename[strings.LastIndexAny(filename, "/\\")+1:]
	switch base {
	case "Dockerfile", "Containerfile", "Makefile", "makefile", "GNUmakefile", "Gemfile", "Rakefile", "Podfile", "Fastfile",
		"SConstruct", "SConscript", "PKGBUILD", "Cargo.lock", ".gitconfig", ".npmrc", ".Rprofile", ".bashrc",
		".zshrc", ".profile", ".bash_profile", ".envrc", ".clang-format":
		return LangCode
	case "README", "CHANGELOG":
		return LangMarkdown
	case ".babelrc", ".eslintrc":
		return LangJSON
	}
	dot := strings.LastIndexByte(base, '.')
	if dot < 0 {
		return LangPlain
	}
	var ext [16]byte
	n := len(base) - dot - 1
	if n > len(ext) {
		return LangPlain
	}
	for i := range n {
		b := base[dot+1+i]
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		ext[i] = b
	}
	switch string(ext[:n]) {
	case "json", "jsonc", "jsonl", "ndjson", "json5", "webmanifest":
		return LangJSON
	case "html", "htm", "xhtml", "vue", "xml", "svg", "plist", "xsd", "xsl", "rss", "atom", "csproj", "storyboard", "xib", "svelte":
		return LangHTML
	case "md", "markdown", "mdown", "mdx", "mkd":
		return LangMarkdown
	case "go", "js", "mjs", "cjs", "jsx", "ts", "mts", "cts", "tsx", "py", "pyi", "pyw", "rs", "c", "h",
		"cpp", "cc", "cxx", "hpp", "hh", "hxx", "ino", "mm", "m", "java", "kt", "kts", "scala", "sc", "sbt",
		"swift", "dart", "cs", "csx", "sh", "bash", "zsh", "fish", "ksh", "command", "yaml", "yml", "toml", "ini",
		"cfg", "conf", "properties", "editorconfig", "sql", "r", "rb", "rake", "gemspec", "rbs", "lua", "php",
		"css", "scss", "less", "sass", "pcss", "diff", "patch", "rej", "dockerfile", "mk", "mak", "proto",
		"graphql", "gql", "graphqls", "zig", "zon", "nix", "hcl", "tf", "tfvars", "erb", "rhtml", "tt", "j2", "jinja", "jinja2":
		return LangCode
	default:
		return LangPlain
	}
}

// HighlightLine tokenizes a single line into dst (reusing its backing array for zero allocations).
func HighlightLine(lang Language, line string, dst []Span) []Span {
	dst = dst[:0]
	if len(line) == 0 {
		return dst
	}
	switch lang {
	case LangJSON:
		return highlightJSON(line, dst)
	case LangHTML:
		return highlightHTML(line, dst)
	case LangMarkdown:
		return highlightMarkdown(line, dst)
	case LangCode:
		return highlightCode(line, dst)
	default:
		return append(dst, Span{0, len(line), Plain})
	}
}

func highlightJSON(s string, dst []Span) []Span {
	n := len(s)
	for i := 0; i < n; {
		c := s[i]
		switch {
		case c == ' ' || c == '\t':
			start := i
			for i < n && (s[i] == ' ' || s[i] == '\t') {
				i++
			}
			dst = append(dst, Span{start, i, Plain})
		case c == '"':
			start := i
			i++
			for i < n {
				if s[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if s[i] == '"' {
					i++
					break
				}
				i++
			}
			// Peek ahead past whitespace: if followed by ':', this string is an object key.
			j := i
			for j < n && (s[j] == ' ' || s[j] == '\t') {
				j++
			}
			kind := String
			if j < n && s[j] == ':' {
				kind = Key
			}
			dst = append(dst, Span{start, i, kind})
		case c == '/' && i+1 < n && s[i+1] == '/': // JSONC line comment
			dst = append(dst, Span{i, n, Comment})
			i = n
		case (c >= '0' && c <= '9') || (c == '-' && i+1 < n && s[i+1] >= '0' && s[i+1] <= '9'):
			start := i
			i++
			for i < n && isNumChar(s[i]) {
				i++
			}
			dst = append(dst, Span{start, i, Number})
		case c == '{' || c == '}' || c == '[' || c == ']' || c == ':' || c == ',':
			dst = append(dst, Span{i, i + 1, Punct})
			i++
		case isAlpha(c):
			start := i
			for i < n && isAlpha(s[i]) {
				i++
			}
			tok := s[start:i]
			kind := Plain
			if tok == "true" || tok == "false" || tok == "null" {
				kind = Literal
			}
			dst = append(dst, Span{start, i, kind})
		default:
			dst = append(dst, Span{i, i + 1, Plain})
			i++
		}
	}
	return dst
}

func highlightHTML(s string, dst []Span) []Span {
	n := len(s)
	for i := 0; i < n; {
		if strings.HasPrefix(s[i:], "<!--") {
			end := strings.Index(s[i+4:], "-->")
			if end < 0 {
				dst = append(dst, Span{i, n, Comment})
				return dst
			}
			dst = append(dst, Span{i, i + 4 + end + 3, Comment})
			i += 4 + end + 3
			continue
		}
		if s[i] == '<' {
			// Emit '<' or '</'
			start := i
			i++
			if i < n && (s[i] == '/' || s[i] == '!' || s[i] == '?') {
				i++
			}
			dst = append(dst, Span{start, i, Punct})
			// Tag name
			tagStart := i
			for i < n && isTagChar(s[i]) {
				i++
			}
			if i > tagStart {
				dst = append(dst, Span{tagStart, i, Tag})
			}
			// Attributes until '>'
			for i < n && s[i] != '>' {
				c := s[i]
				switch {
				case c == '"' || c == '\'':
					q := c
					qs := i
					i++
					for i < n && s[i] != q {
						i++
					}
					if i < n {
						i++
					}
					dst = append(dst, Span{qs, i, String})
				case c == '=' || c == '/':
					dst = append(dst, Span{i, i + 1, Punct})
					i++
				case isTagChar(c):
					as := i
					for i < n && isTagChar(s[i]) {
						i++
					}
					dst = append(dst, Span{as, i, Key})
				default:
					ws := i
					for i < n && s[i] != '>' && s[i] != '"' && s[i] != '\'' && s[i] != '=' && s[i] != '/' && !isTagChar(s[i]) {
						i++
					}
					dst = append(dst, Span{ws, i, Plain})
				}
			}
			if i < n && s[i] == '>' {
				dst = append(dst, Span{i, i + 1, Punct})
				i++
			}
			continue
		}
		start := i
		for i < n && s[i] != '<' {
			i++
		}
		dst = append(dst, Span{start, i, Plain})
	}
	return dst
}

func highlightMarkdown(s string, dst []Span) []Span {
	trimmed := strings.TrimLeft(s, " \t")
	if strings.HasPrefix(trimmed, "#") {
		return append(dst, Span{0, len(s), Tag})
	}
	if strings.HasPrefix(trimmed, "```") {
		return append(dst, Span{0, len(s), Comment})
	}
	if strings.HasPrefix(trimmed, ">") {
		return append(dst, Span{0, len(s), Comment})
	}
	// Inline code spans
	n := len(s)
	for i := 0; i < n; {
		if s[i] == '`' {
			end := strings.IndexByte(s[i+1:], '`')
			if end >= 0 {
				dst = append(dst, Span{i, i + 1 + end + 1, String})
				i += 1 + end + 1
				continue
			}
		}
		start := i
		i++
		for i < n && s[i] != '`' {
			i++
		}
		dst = append(dst, Span{start, i, Plain})
	}
	return dst
}

func codeKeyword(word string) bool {
	switch word {
	case "func", "return", "if", "else", "for", "range", "switch", "case", "default", "break", "continue",
		"type", "struct", "interface", "package", "import", "var", "const", "defer", "go", "select", "chan",
		"map", "def", "class", "from", "as", "async", "await", "let", "function", "export", "lambda", "yield",
		"fn", "pub", "impl", "trait", "enum", "match", "mut", "use", "mod", "where", "in", "self",
		"public", "private", "protected", "static", "final", "fun", "val", "protocol", "extension", "new",
		"void", "int", "namespace", "template", "local", "end", "do", "then", "fi", "done",
		"message", "syntax", "query", "resource", "variable", "FROM", "RUN", "COPY", "CMD":
		return true
	}
	// SQL keywords are case-insensitive. Fold only short candidate words on the stack.
	var upper [8]byte
	if len(word) > len(upper) {
		return false
	}
	for i := range len(word) {
		b := word[i]
		if b >= 'a' && b <= 'z' {
			b -= 'a' - 'A'
		}
		upper[i] = b
	}
	switch string(upper[:len(word)]) {
	case "SELECT", "FROM", "WHERE", "INSERT", "UPDATE", "DELETE", "CREATE", "TABLE", "JOIN", "ALTER", "DROP",
		"INTO", "VALUES", "ORDER", "GROUP", "BY", "ON", "AND", "OR", "AS", "NOT", "EXISTS", "LIMIT":
		return true
	}
	return false
}

func highlightCode(s string, dst []Span) []Span {
	n := len(s)
	for i := 0; i < n; {
		c := s[i]
		switch {
		case strings.HasPrefix(s[i:], "//") ||
			((c == '#' || strings.HasPrefix(s[i:], "--")) && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t')):
			dst = append(dst, Span{i, n, Comment})
			return dst
		case c == '"' || c == '\'' || c == '`':
			q := c
			start := i
			i++
			for i < n {
				if q != '`' && s[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if s[i] == q {
					i++
					break
				}
				i++
			}
			dst = append(dst, Span{start, i, String})
		case c >= '0' && c <= '9':
			start := i
			for i < n && isNumChar(s[i]) {
				i++
			}
			dst = append(dst, Span{start, i, Number})
		case isAlpha(c) || c == '_':
			start := i
			for i < n && (isAlpha(s[i]) || (s[i] >= '0' && s[i] <= '9') || s[i] == '_') {
				i++
			}
			tok := s[start:i]
			kind := Plain
			if codeKeyword(tok) {
				kind = Keyword
			} else if tok == "true" || tok == "false" || tok == "nil" || tok == "null" || tok == "None" {
				kind = Literal
			}
			dst = append(dst, Span{start, i, kind})
		default:
			start := i
			i++
			for i < n && !isAlpha(s[i]) && s[i] != '_' && s[i] != '"' && s[i] != '\'' && s[i] != '`' && (s[i] < '0' || s[i] > '9') && s[i] != '/' && s[i] != '#' && s[i] != '-' {
				i++
			}
			dst = append(dst, Span{start, i, Plain})
		}
	}
	return dst
}

func isAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isTagChar(c byte) bool {
	return isAlpha(c) || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == ':'
}

func isNumChar(c byte) bool {
	return (c >= '0' && c <= '9') || c == '.' || c == 'e' || c == 'E' || c == '+' || c == '-' || c == 'x' || c == 'X' || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}
