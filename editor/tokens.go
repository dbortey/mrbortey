package editor

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"app/content"
)

var (
	rootDeclPattern      = regexp.MustCompile(`^(\s*)(--[A-Za-z0-9-]+)\s*:\s*([^;]*);\s*$`)
	colorHexPattern      = regexp.MustCompile(`^#[0-9a-fA-F]{3,8}$`)
	colorFuncPattern     = regexp.MustCompile(`^(?:rgb|rgba|hsl|hsla)\(\s*[0-9.%,\s/]+\)$`)
	colorNamedPattern    = regexp.MustCompile(`^[a-zA-Z]+$`)
	dimensionPattern     = regexp.MustCompile(`^-?\d*\.?\d+(?:px|rem|em|vw|vh|%|ch|ex)$`)
	dimensionFuncPattern = regexp.MustCompile(`^(?:clamp|calc|min|max)\(.+\)$`)
)

func (w Workspace) tokenSchemas() []content.Token {
	var tokens []content.Token
	for _, group := range w.schema.Tokens.Groups {
		tokens = append(tokens, group.Tokens...)
	}
	return tokens
}

func (w Workspace) Tokens() (map[string]string, error) {
	src, err := os.ReadFile(w.TokensFile)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(src), "\n")
	start, end, err := rootBlock(lines)
	if err != nil {
		return nil, err
	}
	declared := map[string]string{}
	for _, line := range lines[start+1 : end] {
		if _, name, value, _, ok := parseRootLine(line); ok {
			declared[name] = value
		}
	}
	values := make(map[string]string, len(declared))
	for _, token := range w.tokenSchemas() {
		if value, ok := declared[token.Name]; ok {
			values[token.Name] = value
		}
	}
	return values, nil
}

func (w Workspace) SaveTokens(values map[string]string) error {
	if len(values) == 0 {
		return nil
	}
	editable := map[string]content.Token{}
	for _, token := range w.tokenSchemas() {
		editable[token.Name] = token
	}
	for name, value := range values {
		token, ok := editable[name]
		if !ok {
			return fmt.Errorf("editor: token %q is not editable", name)
		}
		if err := validateTokenValue(token, value); err != nil {
			return fmt.Errorf("editor: token %s: %w", name, err)
		}
	}

	src, err := os.ReadFile(w.TokensFile)
	if err != nil {
		return err
	}
	lines := strings.Split(string(src), "\n")
	start, end, err := rootBlock(lines)
	if err != nil {
		return err
	}

	seen := map[string]bool{}
	changed := false
	for i := start + 1; i < end; i++ {
		indent, name, current, suffix, ok := parseRootLine(lines[i])
		if !ok {
			continue
		}
		value, wanted := values[name]
		if !wanted {
			continue
		}
		seen[name] = true
		if current == value {
			continue
		}
		lines[i] = indent + name + ": " + value + ";" + suffix
		changed = true
	}
	for name := range values {
		if !seen[name] {
			return fmt.Errorf("editor: token %s is not declared in :root", name)
		}
	}
	if !changed {
		return nil
	}
	return w.Save("tokens", []byte(strings.Join(lines, "\n")))
}

func validateTokenValue(token content.Token, value string) error {
	if value == "" {
		return errors.New("value is empty")
	}
	if strings.ContainsAny(value, ";{}\r\n") {
		return errors.New("value contains forbidden characters")
	}
	switch token.Kind {
	case "color":
		if colorHexPattern.MatchString(value) || colorFuncPattern.MatchString(value) || colorNamedPattern.MatchString(value) {
			return nil
		}
		return fmt.Errorf("invalid color %q", value)
	case "dimension":
		if dimensionPattern.MatchString(value) || dimensionFuncPattern.MatchString(value) {
			return nil
		}
		return fmt.Errorf("invalid dimension %q", value)
	case "font-family":
		if len(token.Options) == 0 {
			return nil
		}
		for _, option := range token.Options {
			if value == option {
				return nil
			}
		}
		return fmt.Errorf("font %q is not one of the loaded fonts", value)
	case "gradient", "shadow":
		return nil
	default:
		return fmt.Errorf("unknown token kind %q", token.Kind)
	}
}

func rootBlock(lines []string) (int, int, error) {
	start := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, ":root") && strings.Contains(trimmed, "{") {
			start = i
			break
		}
	}
	if start == -1 {
		return 0, 0, errors.New("editor: no :root block found in tokens file")
	}
	for i := start; i < len(lines); i++ {
		if i > start && strings.HasPrefix(strings.TrimSpace(lines[i]), "}") {
			return start, i, nil
		}
	}
	return 0, 0, errors.New("editor: :root block is unterminated")
}

func parseRootLine(line string) (indent, name, value, suffix string, ok bool) {
	body := line
	if strings.HasSuffix(body, "\r") {
		suffix = "\r"
		body = strings.TrimSuffix(body, "\r")
	}
	match := rootDeclPattern.FindStringSubmatch(body)
	if match == nil {
		return "", "", "", "", false
	}
	return match[1], match[2], strings.TrimSpace(match[3]), suffix, true
}
