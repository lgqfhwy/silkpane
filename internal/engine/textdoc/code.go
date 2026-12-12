package textdoc

import "strings"

// CodeSymbol names a declaration and its zero-based source line.
type CodeSymbol struct {
	Name string
	Line int
}

// CodeOutline scans declarations a line at a time. It can read directly from
// an editor snapshot without flattening the source or imposing a line limit.
func CodeOutline(lang string, count int, lineAt func(int) string) []CodeSymbol {
	out := []CodeSymbol{}
	blockEnd := ""
	for i := range count {
		raw := lineAt(i)
		line := strings.TrimSpace(raw)
		if blockEnd != "" {
			_, tail, ok := strings.Cut(line, blockEnd)
			if !ok {
				continue
			}
			line, blockEnd = strings.TrimSpace(tail), ""
		}
		switch {
		case strings.HasPrefix(line, "/*"):
			blockEnd = "*/"
		case lang == "Python" && strings.HasPrefix(line, "\"\"\""):
			blockEnd = "\"\"\""
		case lang == "Python" && strings.HasPrefix(line, "'''"):
			blockEnd = "'''"
		}
		if blockEnd != "" {
			_, tail, ok := strings.Cut(line[len(blockEnd):], blockEnd)
			if !ok {
				continue
			}
			line, blockEnd = strings.TrimSpace(tail), ""
		}
		if line == "" {
			continue
		}
		if lang == "Makefile" {
			if strings.HasPrefix(raw, "\t") || strings.HasPrefix(line, "#") {
				continue
			}
			targets, deps, ok := strings.Cut(line, ":")
			if !ok || strings.ContainsAny(targets, "=$") || strings.HasPrefix(deps, "=") || strings.HasPrefix(deps, ":=") {
				continue
			}
			for target := range strings.FieldsSeq(targets) {
				if target != ".PHONY" {
					out = append(out, CodeSymbol{target, i})
				}
			}
			continue
		}
		name := declarationName(lang, raw, line)
		if name != "" {
			out = append(out, CodeSymbol{name, i})
		}
	}
	return out
}

func declarationName(lang, raw, line string) string {
	if lang == "Markdown" {
		title := strings.TrimLeft(line, "#")
		level := len(line) - len(title)
		if level > 0 && level <= 6 && strings.HasPrefix(title, " ") {
			return strings.TrimSpace(title)
		}
		return ""
	}
	if lang == "YAML" {
		if raw[0] == ' ' || raw[0] == '\t' || strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "#") {
			return ""
		}
		for i := range len(line) {
			if line[i] == ':' && (i+1 == len(line) || line[i+1] == ' ' || line[i+1] == '\t') {
				return strings.Trim(strings.TrimSpace(line[:i]), "\"'")
			}
		}
		return ""
	}
	if lang == "SQL" {
		return sqlTable(line)
	}

	word, rest := declarationHead(lang, line)
	switch word {
	case "func":
		if lang == "Go" && strings.HasPrefix(rest, "(") {
			_, rest, _ = strings.Cut(rest, ")")
		}
	case "def", "fn", "fun", "function", "class", "struct", "interface", "enum", "trait", "type", "protocol", "object":
	case "const", "let", "var":
		if (lang != "JavaScript" && lang != "TypeScript") || !strings.Contains(rest, "=>") {
			return ""
		}
	case "":
		return ""
	default:
		switch lang {
		case "Shell":
			if strings.HasPrefix(rest, "()") {
				return word
			}
		case "C", "C++", "C#", "Java", "Kotlin", "Swift", "JavaScript", "TypeScript":
			return methodName(word, rest)
		}
		return ""
	}
	name, _ := codeWord(strings.TrimSpace(strings.TrimPrefix(rest, "*")))
	return name
}

// declarationHead skips visibility and other modifiers before the declaration.
func declarationHead(lang, line string) (string, string) {
	word, rest := codeWord(line)
	for {
		switch word {
		case "pub":
			if strings.HasPrefix(rest, "(") {
				_, rest, _ = strings.Cut(rest, ")")
			}
		case "const":
			if lang != "Rust" && lang != "C" && lang != "C++" {
				return word, rest
			}
		case "export", "default", "declare", "async", "public", "protected", "private", "internal",
			"static", "abstract", "final", "open", "override", "data", "suspend", "inline", "unsafe", "virtual", "typedef":
		default:
			return word, rest
		}
		word, rest = codeWord(strings.TrimSpace(rest))
	}
}

// codeWord consumes a source identifier and the space before the next token.
func codeWord(s string) (string, string) {
	i := 0
	for i < len(s) {
		c := s[i]
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c == '_' || c == '$' || c >= 0x80 || i > 0 && c >= '0' && c <= '9') {
			break
		}
		i++
	}
	return s[:i], strings.TrimLeft(s[i:], " \t")
}

// methodName recognizes a typed declaration or a method followed by its body.
func methodName(first, rest string) string {
	switch first {
	case "if", "while", "for", "switch", "catch", "return", "throw", "new", "else", "case", "do", "sizeof":
		return ""
	}
	prefix, args, ok := strings.Cut(rest, "(")
	if !ok || !strings.Contains(args, ")") || strings.ContainsAny(prefix, "=;{}.+-!") {
		return ""
	}
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		if strings.Contains(args, "{") {
			return first
		}
		return ""
	}
	// The last identifier before '(' follows the return type (or C++ scope).
	end := strings.LastIndexAny(prefix, " \t*&:>")
	name, tail := codeWord(prefix[end+1:])
	if tail == "" {
		return name
	}
	return ""
}

func sqlTable(line string) string {
	word, rest := codeWord(line)
	if !strings.EqualFold(word, "create") {
		return ""
	}
	word, rest = codeWord(rest)
	if strings.EqualFold(word, "temp") || strings.EqualFold(word, "temporary") {
		word, rest = codeWord(rest)
	}
	if !strings.EqualFold(word, "table") {
		return ""
	}
	if word, tail := codeWord(rest); strings.EqualFold(word, "if") {
		for _, want := range []string{"not", "exists"} {
			word, tail = codeWord(tail)
			if !strings.EqualFold(word, want) {
				return ""
			}
		}
		rest = tail
	}
	if rest == "" {
		return ""
	}
	if strings.ContainsRune("\"`[", rune(rest[0])) {
		end := rest[0]
		if end == '[' {
			end = ']'
		}
		if i := strings.IndexByte(rest[1:], end); i >= 0 {
			return rest[1 : i+1]
		}
		return ""
	}
	end := strings.IndexAny(rest, " \t(;")
	if end < 0 {
		return rest
	}
	return rest[:end]
}
