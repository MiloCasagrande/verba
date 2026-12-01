// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package extractor

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/MiloCasagrande/verba/internal/config"
)

// Engine orchestrates multi-language source code extraction.
type Engine struct {
	cfg *config.Config
}

// NewEngine creates an extraction engine with the provided config.
func NewEngine(cfg *config.Config) *Engine {
	if cfg == nil {
		cfg = config.DefaultConfig()
	}
	return &Engine{cfg: cfg}
}

type commentEntry struct {
	line       int
	translator string
	latentVars []string
}

func parseCommentLine(text string) (translatorComment string, latentVars []string) {
	trimmed := strings.TrimSpace(text)
	if strings.HasPrefix(trimmed, "/*") {
		trimmed = strings.TrimPrefix(trimmed, "/*")
		trimmed = strings.TrimSuffix(trimmed, "*/")
		trimmed = strings.TrimSpace(trimmed)
	}

	// Check for verba:vars
	if idx := strings.Index(trimmed, "verba:vars"); idx != -1 {
		varsPart := trimmed[idx+len("verba:vars"):]
		varsPart = strings.TrimPrefix(varsPart, ":")
		parts := strings.Split(varsPart, ",")
		for _, p := range parts {
			v := strings.TrimSpace(p)
			if v != "" {
				latentVars = append(latentVars, v)
			}
		}
	}

	// Check translator comment prefixes
	if strings.HasPrefix(trimmed, "//.") {
		translatorComment = strings.TrimSpace(strings.TrimPrefix(trimmed, "//."))
	} else if strings.HasPrefix(trimmed, "///") {
		translatorComment = strings.TrimSpace(strings.TrimPrefix(trimmed, "///"))
	} else if strings.HasPrefix(trimmed, "// i18n:") {
		translatorComment = strings.TrimSpace(strings.TrimPrefix(trimmed, "// i18n:"))
	} else if strings.HasPrefix(trimmed, "#.") {
		translatorComment = strings.TrimSpace(strings.TrimPrefix(trimmed, "#."))
	} else if strings.HasPrefix(trimmed, "# .") {
		translatorComment = strings.TrimSpace(strings.TrimPrefix(trimmed, "# ."))
	} else if strings.HasPrefix(trimmed, "# i18n:") {
		translatorComment = strings.TrimSpace(strings.TrimPrefix(trimmed, "# i18n:"))
	}

	return translatorComment, latentVars
}

func matchPrecedingComments(comments []commentEntry, callLine int) (string, []string) {
	if len(comments) == 0 {
		return "", nil
	}
	var matched []commentEntry
	targetLine := callLine - 1

	for i := len(comments) - 1; i >= 0; i-- {
		c := comments[i]
		if c.line == targetLine {
			matched = append([]commentEntry{c}, matched...)
			targetLine = c.line - 1
		} else if c.line < targetLine {
			// Allow 1 blank line gap if we haven't matched anything yet
			if len(matched) == 0 && c.line == callLine-2 {
				matched = append([]commentEntry{c}, matched...)
				targetLine = c.line - 1
			} else {
				break
			}
		}
	}

	var translators []string
	var latentVars []string
	for _, c := range matched {
		if c.translator != "" {
			translators = append(translators, c.translator)
		}
		if len(c.latentVars) > 0 {
			latentVars = append(latentVars, c.latentVars...)
		}
	}
	return strings.Join(translators, " "), latentVars
}

func (e *Engine) isMarker(name string, fullName string) bool {
	markers := e.cfg.Markers
	if len(markers) == 0 {
		markers = config.DefaultConfig().Markers
	}
	for _, m := range markers {
		if m == name {
			return true
		}
		if fullName != "" && m == fullName {
			return true
		}
		if fullName != "" && strings.HasSuffix(fullName, "."+m) {
			return true
		}
	}
	return false
}

func isIdentStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_' || b == '$'
}

func isIdentChar(b byte) bool {
	return isIdentStart(b) || (b >= '0' && b <= '9')
}

func parseStringLiteral(s string) string {
	if len(s) < 2 {
		return s
	}

	// Python triple-quotes
	if len(s) >= 6 && ((strings.HasPrefix(s, `"""`) && strings.HasSuffix(s, `"""`)) ||
		(strings.HasPrefix(s, `'''`) && strings.HasSuffix(s, `'''`))) {
		s = s[3 : len(s)-3]
		return unescapeString(s)
	}

	quote := s[0]
	if (quote == '"' || quote == '\'' || quote == '`') && s[len(s)-1] == quote {
		content := s[1 : len(s)-1]
		if quote == '`' {
			return content
		}
		return unescapeString(content)
	}
	return s
}

func unescapeString(content string) string {
	var sb strings.Builder
	for i := 0; i < len(content); i++ {
		if content[i] == '\\' && i+1 < len(content) {
			switch content[i+1] {
			case 'n':
				sb.WriteByte('\n')
				i++
			case 't':
				sb.WriteByte('\t')
				i++
			case 'r':
				sb.WriteByte('\r')
				i++
			case '\\':
				sb.WriteByte('\\')
				i++
			case '"':
				sb.WriteByte('"')
				i++
			case '\'':
				sb.WriteByte('\'')
				i++
			default:
				sb.WriteByte(content[i+1])
				i++
			}
		} else {
			sb.WriteByte(content[i])
		}
	}
	return sb.String()
}

var jsContextRegex = regexp.MustCompile(`(?i)(?:['"]?context['"]?\s*:\s*)(?:"([^"\\]*(?:\\.[^"\\]*)*)"|'([^'\\]*(?:\\.[^'\\]*)*)'|` + "`([^`" + `\\]*(?:\\.[^` + "`" + `\\]*)*)` + "`" + `)`)
var pyContextRegex = regexp.MustCompile(`(?i)(?:context\s*=\s*)(?:"""((?:\\.|[^"\\])*?)"""|'''((?:\\.|[^'\\])*?)'''|"([^"\\]*(?:\\.[^"\\]*)*)"|'([^'\\]*(?:\\.[^'\\]*)*)')`)

func extractContextFromJSObject(objStr string) string {
	matches := jsContextRegex.FindStringSubmatch(objStr)
	for i := 1; i < len(matches); i++ {
		if matches[i] != "" {
			return unescapeString(matches[i])
		}
	}
	return ""
}

// ExtractSource parses a single file's source code and extracts translatable messages.
func (e *Engine) ExtractSource(filename string, src []byte) ([]Message, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".go":
		return e.extractGo(filename, src)
	case ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs":
		return e.extractJSTS(filename, src)
	case ".py":
		return e.extractPython(filename, src)
	default:
		return nil, nil
	}
}

func (e *Engine) extractGo(filename string, src []byte) ([]Message, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parsing Go source %s: %w", filename, err)
	}

	var comments []commentEntry
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			tc, lv := parseCommentLine(c.Text)
			line := fset.Position(c.Pos()).Line
			comments = append(comments, commentEntry{
				line:       line,
				translator: tc,
				latentVars: lv,
			})
		}
	}

	var messages []Message
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		var ident string
		var fullName string
		switch fun := call.Fun.(type) {
		case *ast.Ident:
			ident = fun.Name
		case *ast.SelectorExpr:
			ident = fun.Sel.Name
			if xIdent, ok := fun.X.(*ast.Ident); ok {
				fullName = xIdent.Name + "." + fun.Sel.Name
			}
		}

		if !e.isMarker(ident, fullName) {
			return true
		}

		if len(call.Args) == 0 {
			return true
		}

		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}

		msgID, err := strconv.Unquote(lit.Value)
		if err != nil {
			msgID = lit.Value
		}

		var msgContext string
		if len(call.Args) > 1 {
			if lit2, ok := call.Args[1].(*ast.BasicLit); ok && lit2.Kind == token.STRING {
				msgContext, err = strconv.Unquote(lit2.Value)
				if err != nil {
					msgContext = lit2.Value
				}
			}
		}

		callLine := fset.Position(call.Pos()).Line
		comment, latentVars := matchPrecedingComments(comments, callLine)

		messages = append(messages, Message{
			ID:         msgID,
			Context:    msgContext,
			SourceFile: filename,
			Line:       callLine,
			Comment:    comment,
			LatentVars: latentVars,
		})

		return true
	})

	return messages, nil
}

func (e *Engine) extractJSTS(filename string, src []byte) ([]Message, error) {
	n := len(src)
	i := 0
	line := 1
	var comments []commentEntry
	var messages []Message

	for i < n {
		// Single-line comment
		if i+1 < n && src[i] == '/' && src[i+1] == '/' {
			startLine := line
			start := i
			for i < n && src[i] != '\n' {
				i++
			}
			commentText := string(src[start:i])
			tc, lv := parseCommentLine(commentText)
			comments = append(comments, commentEntry{line: startLine, translator: tc, latentVars: lv})
			continue
		}

		// Multi-line comment
		if i+1 < n && src[i] == '/' && src[i+1] == '*' {
			startLine := line
			i += 2
			start := i
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				if src[i] == '\n' {
					line++
				}
				i++
			}
			commentText := string(src[start:i])
			if i+1 < n {
				i += 2
			}
			tc, lv := parseCommentLine(commentText)
			comments = append(comments, commentEntry{line: startLine, translator: tc, latentVars: lv})
			continue
		}

		// Strings outside calls
		if src[i] == '"' || src[i] == '\'' || src[i] == '`' {
			q := src[i]
			i++
			for i < n && src[i] != q {
				if src[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if src[i] == '\n' {
					line++
				}
				i++
			}
			if i < n {
				i++
			}
			continue
		}

		// Newline
		if src[i] == '\n' {
			line++
			i++
			continue
		}

		// Identifier
		if isIdentStart(src[i]) {
			idStart := i
			for i < n && isIdentChar(src[i]) {
				i++
			}
			ident := string(src[idStart:i])
			fullName := ident
			if i < n && src[i] == '.' && i+1 < n && isIdentStart(src[i+1]) {
				i++
				pStart := i
				for i < n && isIdentChar(src[i]) {
					i++
				}
				fullName = ident + "." + string(src[pStart:i])
			}

			if e.isMarker(ident, fullName) {
				wsI := i
				wsLine := line
				for wsI < n && (src[wsI] == ' ' || src[wsI] == '\t' || src[wsI] == '\r' || src[wsI] == '\n') {
					if src[wsI] == '\n' {
						wsLine++
					}
					wsI++
				}

				if wsI < n && src[wsI] == '(' {
					callLine := wsLine
					i = wsI + 1
					line = wsLine

					// Skip whitespace to 1st arg
					for i < n && (src[i] == ' ' || src[i] == '\t' || src[i] == '\r' || src[i] == '\n') {
						if src[i] == '\n' {
							line++
						}
						i++
					}

					if i < n && (src[i] == '"' || src[i] == '\'' || src[i] == '`') {
						q := src[i]
						strStart := i
						i++
						for i < n && src[i] != q {
							if src[i] == '\\' && i+1 < n {
								i += 2
								continue
							}
							if src[i] == '\n' {
								line++
							}
							i++
						}
						if i < n {
							i++
						}
						msgID := parseStringLiteral(string(src[strStart:i]))
						interpolated := q == '`' && strings.Contains(msgID, "${")

						// Look for comma
						for i < n && (src[i] == ' ' || src[i] == '\t' || src[i] == '\r' || src[i] == '\n') {
							if src[i] == '\n' {
								line++
							}
							i++
						}

						// Only a lone literal is a static message ID; "a" + b or `${x}` is not.
						static := !interpolated && i < n && (src[i] == ',' || src[i] == ')')

						var msgContext string
						if i < n && src[i] == ',' {
							i++
							for i < n && (src[i] == ' ' || src[i] == '\t' || src[i] == '\r' || src[i] == '\n') {
								if src[i] == '\n' {
									line++
								}
								i++
							}

							if i < n && (src[i] == '"' || src[i] == '\'' || src[i] == '`') {
								q2 := src[i]
								strStart2 := i
								i++
								for i < n && src[i] != q2 {
									if src[i] == '\\' && i+1 < n {
										i += 2
										continue
									}
									if src[i] == '\n' {
										line++
									}
									i++
								}
								if i < n {
									i++
								}
								msgContext = parseStringLiteral(string(src[strStart2:i]))
							} else if i < n && src[i] == '{' {
								i++
								braceDepth := 1
								objStart := i
								for i < n && braceDepth > 0 {
									if src[i] == '{' {
										braceDepth++
									} else if src[i] == '}' {
										braceDepth--
									} else if src[i] == '"' || src[i] == '\'' || src[i] == '`' {
										qObj := src[i]
										i++
										for i < n && src[i] != qObj {
											if src[i] == '\\' && i+1 < n {
												i += 2
												continue
											}
											if src[i] == '\n' {
												line++
											}
											i++
										}
									} else if src[i] == '\n' {
										line++
									}
									if braceDepth > 0 {
										i++
									}
								}
								objStr := string(src[objStart:i])
								msgContext = extractContextFromJSObject(objStr)
								if i < n && src[i] == '}' {
									i++
								}
							}
						}

						// Scan until call closing ')'
						parenDepth := 1
						for i < n && parenDepth > 0 {
							if src[i] == '(' {
								parenDepth++
							} else if src[i] == ')' {
								parenDepth--
							} else if src[i] == '"' || src[i] == '\'' || src[i] == '`' {
								q3 := src[i]
								i++
								for i < n && src[i] != q3 {
									if src[i] == '\\' && i+1 < n {
										i += 2
										continue
									}
									if src[i] == '\n' {
										line++
									}
									i++
								}
							} else if src[i] == '\n' {
								line++
							}
							if parenDepth > 0 {
								i++
							}
						}
						if i < n && src[i] == ')' {
							i++
						}

						if !static {
							continue
						}

						comment, latentVars := matchPrecedingComments(comments, callLine)
						messages = append(messages, Message{
							ID:         msgID,
							Context:    msgContext,
							SourceFile: filename,
							Line:       callLine,
							Comment:    comment,
							LatentVars: latentVars,
						})
						continue
					}
				}
			}
			continue
		}

		i++
	}

	return messages, nil
}

func (e *Engine) extractPython(filename string, src []byte) ([]Message, error) {
	n := len(src)
	i := 0
	line := 1
	var comments []commentEntry
	var messages []Message

	for i < n {
		// Single-line comment
		if src[i] == '#' {
			startLine := line
			start := i
			for i < n && src[i] != '\n' {
				i++
			}
			commentText := string(src[start:i])
			tc, lv := parseCommentLine(commentText)
			comments = append(comments, commentEntry{line: startLine, translator: tc, latentVars: lv})
			continue
		}

		// Triple-quoted strings outside calls
		if i+2 < n && (string(src[i:i+3]) == `"""` || string(src[i:i+3]) == `'''`) {
			q := string(src[i : i+3])
			i += 3
			for i+2 < n && string(src[i:i+3]) != q {
				if src[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if src[i] == '\n' {
					line++
				}
				i++
			}
			if i+2 < n {
				i += 3
			}
			continue
		}

		// Single/double quoted strings outside calls
		if src[i] == '"' || src[i] == '\'' {
			q := src[i]
			i++
			for i < n && src[i] != q {
				if src[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if src[i] == '\n' {
					line++
				}
				i++
			}
			if i < n {
				i++
			}
			continue
		}

		// Newline
		if src[i] == '\n' {
			line++
			i++
			continue
		}

		// Identifier
		if isIdentStart(src[i]) {
			idStart := i
			for i < n && isIdentChar(src[i]) {
				i++
			}
			ident := string(src[idStart:i])
			fullName := ident
			if i < n && src[i] == '.' && i+1 < n && isIdentStart(src[i+1]) {
				i++
				pStart := i
				for i < n && isIdentChar(src[i]) {
					i++
				}
				fullName = ident + "." + string(src[pStart:i])
			}

			if e.isMarker(ident, fullName) {
				wsI := i
				wsLine := line
				for wsI < n && (src[wsI] == ' ' || src[wsI] == '\t' || src[wsI] == '\r' || src[wsI] == '\n') {
					if src[wsI] == '\n' {
						wsLine++
					}
					wsI++
				}

				if wsI < n && src[wsI] == '(' {
					callLine := wsLine
					i = wsI + 1
					line = wsLine

					// Skip whitespace to 1st arg
					for i < n && (src[i] == ' ' || src[i] == '\t' || src[i] == '\r' || src[i] == '\n') {
						if src[i] == '\n' {
							line++
						}
						i++
					}

					var isString bool
					var isTriple bool
					var qTriple string
					var qSingle byte

					if i+2 < n && (string(src[i:i+3]) == `"""` || string(src[i:i+3]) == `'''`) {
						isString = true
						isTriple = true
						qTriple = string(src[i : i+3])
					} else if i < n && (src[i] == '"' || src[i] == '\'') {
						isString = true
						qSingle = src[i]
					}

					if isString {
						strStart := i
						if isTriple {
							i += 3
							for i+2 < n && string(src[i:i+3]) != qTriple {
								if src[i] == '\\' && i+1 < n {
									i += 2
									continue
								}
								if src[i] == '\n' {
									line++
								}
								i++
							}
							if i+2 < n {
								i += 3
							}
						} else {
							i++
							for i < n && src[i] != qSingle {
								if src[i] == '\\' && i+1 < n {
									i += 2
									continue
								}
								if src[i] == '\n' {
									line++
								}
								i++
							}
							if i < n {
								i++
							}
						}
						msgID := parseStringLiteral(string(src[strStart:i]))

						// Scan remainder of call args
						parenDepth := 1
						argStart := i
						for i < n && parenDepth > 0 {
							if src[i] == '(' {
								parenDepth++
							} else if src[i] == ')' {
								parenDepth--
							} else if i+2 < n && (string(src[i:i+3]) == `"""` || string(src[i:i+3]) == `'''`) {
								qT := string(src[i : i+3])
								i += 3
								for i+2 < n && string(src[i:i+3]) != qT {
									if src[i] == '\\' && i+1 < n {
										i += 2
										continue
									}
									if src[i] == '\n' {
										line++
									}
									i++
								}
								if i+2 < n {
									i += 2
								}
							} else if src[i] == '"' || src[i] == '\'' {
								qS := src[i]
								i++
								for i < n && src[i] != qS {
									if src[i] == '\\' && i+1 < n {
										i += 2
										continue
									}
									if src[i] == '\n' {
										line++
									}
									i++
								}
							} else if src[i] == '\n' {
								line++
							}
							if parenDepth > 0 {
								i++
							}
						}
						argRest := string(src[argStart:i])
						if i < n && src[i] == ')' {
							i++
						}

						// Only a lone literal is a static message ID; "a" + b or 'a' 'b' is not.
						if rest := strings.TrimSpace(argRest); rest != "" && !strings.HasPrefix(rest, ",") {
							continue
						}

						var msgContext string
						// Check keyword argument: context="checkout"
						matches := pyContextRegex.FindStringSubmatch(argRest)
						for k := 1; k < len(matches); k++ {
							if matches[k] != "" {
								msgContext = unescapeString(matches[k])
								break
							}
						}
						if msgContext == "" {
							// Check positional 2nd argument
							// e.g. , "action"
							trimmedArgs := strings.TrimSpace(argRest)
							if strings.HasPrefix(trimmedArgs, ",") {
								trimmedArgs = strings.TrimSpace(strings.TrimPrefix(trimmedArgs, ","))
								if len(trimmedArgs) > 0 && (trimmedArgs[0] == '"' || trimmedArgs[0] == '\'') {
									q := trimmedArgs[0]
									end := strings.IndexByte(trimmedArgs[1:], q)
									if end != -1 {
										msgContext = unescapeString(trimmedArgs[1 : end+1])
									}
								}
							}
						}

						comment, latentVars := matchPrecedingComments(comments, callLine)
						messages = append(messages, Message{
							ID:         msgID,
							Context:    msgContext,
							SourceFile: filename,
							Line:       callLine,
							Comment:    comment,
							LatentVars: latentVars,
						})
						continue
					}
				}
			}
			continue
		}

		i++
	}

	return messages, nil
}

func globToRegex(pattern string) (*regexp.Regexp, error) {
	pattern = filepath.ToSlash(pattern)
	var sb strings.Builder
	sb.WriteString("^")

	// If pattern does not contain slash before /**, allow matching in any subdir
	prefixPattern := strings.TrimSuffix(pattern, "/**")
	if !strings.Contains(prefixPattern, "/") && !strings.HasPrefix(pattern, "**/") {
		sb.WriteString("(?:.*/)?")
	}

	i := 0
	n := len(pattern)
	for i < n {
		if i+3 <= n && pattern[i:i+3] == "/**" {
			if i+3 == n {
				sb.WriteString("(?:/.*)?")
				i += 3
				continue
			} else if pattern[i+3] == '/' {
				sb.WriteString("(?:/.*/|/)")
				i += 4
				continue
			}
		}
		if i+3 <= n && pattern[i:i+3] == "**/" {
			sb.WriteString("(?:.*/)?")
			i += 3
			continue
		}
		if i+2 <= n && pattern[i:i+2] == "**" {
			sb.WriteString(".*")
			i += 2
			continue
		}
		if pattern[i] == '*' {
			sb.WriteString("[^/]*")
			i++
			continue
		}
		if pattern[i] == '?' {
			sb.WriteString("[^/]")
			i++
			continue
		}
		c := pattern[i]
		if strings.IndexByte(`.+()|[]{}^$\`, c) != -1 {
			sb.WriteByte('\\')
		}
		sb.WriteByte(c)
		i++
	}
	sb.WriteString("$")
	return regexp.Compile(sb.String())
}

// ExtractProject scans files in rootDir matching include/ignore config and extracts messages.
func (e *Engine) ExtractProject(rootDir string) ([]Message, error) {
	var allMessages []Message

	includeRegexes := make([]*regexp.Regexp, 0, len(e.cfg.Include))
	for _, pat := range e.cfg.Include {
		r, err := globToRegex(pat)
		if err == nil {
			includeRegexes = append(includeRegexes, r)
		}
	}

	ignoreRegexes := make([]*regexp.Regexp, 0, len(e.cfg.Ignore))
	for _, pat := range e.cfg.Ignore {
		r, err := globToRegex(pat)
		if err == nil {
			ignoreRegexes = append(ignoreRegexes, r)
		}
	}

	err := filepath.WalkDir(rootDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(rootDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		relSlash := filepath.ToSlash(rel)

		if d.IsDir() {
			for _, r := range ignoreRegexes {
				if r.MatchString(relSlash) || r.MatchString(relSlash+"/") {
					return filepath.SkipDir
				}
			}
			return nil
		}

		// Check ignore
		for _, r := range ignoreRegexes {
			if r.MatchString(relSlash) {
				return nil
			}
		}

		// Check include
		if len(includeRegexes) > 0 {
			matched := false
			for _, r := range includeRegexes {
				if r.MatchString(relSlash) {
					matched = true
					break
				}
			}
			if !matched {
				return nil
			}
		}

		src, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading file %s: %w", path, err)
		}

		msgs, err := e.ExtractSource(relSlash, src)
		if err != nil {
			return fmt.Errorf("extracting %s: %w", path, err)
		}

		allMessages = append(allMessages, msgs...)
		return nil
	})

	if err != nil {
		return nil, err
	}
	return allMessages, nil
}
