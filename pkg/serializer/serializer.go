package serializer

import (
	"strings"
	"unicode"

	"github.com/dector/kdly/pkg/parser"
)

// ToKDL converts a parsed KDL Document back to its text representation
func ToKDL(doc *parser.Document) string {
	if doc == nil {
		return ""
	}

	if source, ok := doc.OriginalSource(); ok {
		return source
	}

	var sb strings.Builder
	writeBlock(&sb, doc.Nodes, doc.Comments, 0)
	return sb.String()
}

func writeBlock(sb *strings.Builder, nodes []parser.Node, comments []parser.BlockComment, indent int) {
	var bySlot [][]string
	if len(comments) > 0 {
		bySlot = make([][]string, len(nodes)+1)
		for _, c := range comments {
			slot := max(0, min(c.BeforeNode, len(nodes)))
			bySlot[slot] = append(bySlot[slot], c.Text)
		}
	}
	prefix := strings.Repeat("  ", indent)
	for i := 0; i <= len(nodes); i++ {
		if len(bySlot) > 0 {
			for j, text := range bySlot[i] {
				if j > 0 {
					sb.WriteByte('\n')
				}
				sb.WriteString(prefix)
				sb.WriteString(text)
			}
			if i < len(nodes) && len(bySlot[i]) > 0 {
				sb.WriteString("\n\n")
			}
		}
		if i == len(nodes) {
			break
		}
		writeNode(sb, nodes[i], indent)
		if i+1 < len(nodes) || (len(bySlot) > 0 && len(bySlot[i+1]) > 0) {
			sb.WriteByte('\n')
		}
	}
}

func writeNode(sb *strings.Builder, node parser.Node, indent int) {
	prefix := strings.Repeat("  ", indent)
	for _, c := range node.Comments {
		if c.Placement == parser.CommentLeading {
			sb.WriteString(prefix)
			sb.WriteString(c.Text)
			sb.WriteByte('\n')
		}
	}
	sb.WriteString(prefix)

	if node.TypeAnnotation != "" {
		sb.WriteByte('(')
		sb.WriteString(node.TypeAnnotation)
		sb.WriteByte(')')
	}
	sb.WriteString(formatIdentifier(node.Name))

	hasOpeningComment := false
	for _, c := range node.Comments {
		switch c.Placement {
		case parser.CommentOpening:
			hasOpeningComment = true
		case parser.CommentBody:
			if strings.HasPrefix(c.Text, "//") {
				sb.WriteString(" \\ ")
				sb.WriteString(c.Text)
				sb.WriteByte('\n')
				sb.WriteString(prefix)
			} else {
				sb.WriteByte(' ')
				sb.WriteString(c.Text)
			}
		}
	}

	for _, arg := range node.Arguments {
		sb.WriteByte(' ')
		sb.WriteString(serializeValue(arg))
	}
	for _, prop := range node.Properties {
		sb.WriteByte(' ')
		sb.WriteString(serializeProperty(prop))
	}

	if len(node.Children) > 0 || len(node.ChildComments) > 0 || hasOpeningComment {
		sb.WriteString(" {")
		writeInlineComments(sb, node.Comments, parser.CommentOpening, prefix+"  ")
		sb.WriteByte('\n')
		if len(node.Children) > 0 || len(node.ChildComments) > 0 {
			writeBlock(sb, node.Children, node.ChildComments, indent+1)
			sb.WriteByte('\n')
		}
		sb.WriteString(prefix)
		sb.WriteByte('}')
	}
	writeInlineComments(sb, node.Comments, parser.CommentTrailing, prefix)
}

func writeInlineComments(sb *strings.Builder, comments []parser.Comment, placement parser.CommentPlacement, prefix string) {
	afterLineComment := false
	for _, c := range comments {
		if c.Placement != placement {
			continue
		}
		if afterLineComment {
			sb.WriteByte('\n')
			sb.WriteString(prefix)
		} else {
			sb.WriteByte(' ')
		}
		sb.WriteString(c.Text)
		afterLineComment = strings.HasPrefix(c.Text, "//")
	}
}

// serializeValue converts a value to its KDL text representation
func serializeValue(val parser.Value) string {
	var sb strings.Builder

	// Add type annotation if present
	if val.TypeAnnotation != "" {
		sb.WriteString("(")
		sb.WriteString(val.TypeAnnotation)
		sb.WriteString(")")
	}

	// Format the value based on its type
	switch val.Type {
	case parser.ValueTypeString:
		sb.WriteString(formatIdentifier(val.Value))
	case parser.ValueTypeNumber:
		// Numbers are stored as-is (including hex, binary, octal, scientific notation)
		sb.WriteString(val.Value)
	case parser.ValueTypeBoolean:
		sb.WriteString("#")
		sb.WriteString(val.Value)
	case parser.ValueTypeNull:
		sb.WriteString("#null")
	default:
		// Fallback: treat as string
		sb.WriteString(formatString(val.Value))
	}

	return sb.String()
}

// serializeProperty converts a property to its KDL text representation (key=value)
func serializeProperty(prop parser.Property) string {
	var sb strings.Builder
	sb.WriteString(formatIdentifier(prop.Key))
	sb.WriteString("=")
	sb.WriteString(serializeValue(prop.Value))
	return sb.String()
}

// formatIdentifier formats a string as either a bare identifier or quoted string
func formatIdentifier(s string) string {
	if canBeBareIdentifier(s) {
		return s
	}
	return formatString(s)
}

// formatString formats a string value with appropriate quoting and escaping
func formatString(s string) string {
	// Check if we should use raw string (contains backslashes but no quotes or special chars)
	if shouldUseRawString(s) {
		return "#\"" + s + "\"#"
	}

	// Use quoted string with escaping
	return "\"" + escapeString(s) + "\""
}

// shouldUseRawString determines if a string should use raw string syntax (#"..."#)
func shouldUseRawString(s string) bool {
	// Use raw strings for paths with backslashes
	hasBackslash := strings.Contains(s, "\\")
	hasDoubleQuote := strings.Contains(s, "\"")

	// Only use raw string if it has backslashes but doesn't have double quotes
	// (since raw strings can't escape quotes)
	return hasBackslash && !hasDoubleQuote
}

// escapeString escapes special characters in a string for quoted string syntax
func escapeString(s string) string {
	var sb strings.Builder
	for _, r := range s {
		switch r {
		case '\n':
			sb.WriteString("\\n")
		case '\r':
			sb.WriteString("\\r")
		case '\t':
			sb.WriteString("\\t")
		case '\b':
			sb.WriteString("\\b")
		case '\f':
			sb.WriteString("\\f")
		case '\\':
			sb.WriteString("\\\\")
		case '"':
			sb.WriteString("\\\"")
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// canBeBareIdentifier determines if a string can be used as a bare identifier
// Based on KDL v2 spec and parser implementation
func canBeBareIdentifier(s string) bool {
	if s == "" {
		return false
	}

	// Get first rune properly
	firstRune := []rune(s)[0]

	// First character cannot be a digit
	if unicode.IsDigit(firstRune) {
		return false
	}

	// First character cannot be '.' (decimal point for numbers like .5)
	if firstRune == '.' {
		return false
	}

	// Check all characters for forbidden chars
	for _, r := range s {
		if isForbiddenInBareIdentifier(r) {
			return false
		}
	}

	return true
}

// isForbiddenInBareIdentifier checks if a rune is forbidden in bare identifiers
// Matches the parser's logic
func isForbiddenInBareIdentifier(r rune) bool {
	// Whitespace is forbidden
	if unicode.IsSpace(r) {
		return true
	}

	// Reserved syntax characters
	switch r {
	case '[', ']', '{', '}', '(', ')', '\\', '/', '#', '"', ';', '=':
		return true
	}

	return false
}
