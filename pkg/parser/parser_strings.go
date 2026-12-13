package parser

import (
	"fmt"
	"slices"
)

func (p *Parser) parseStringEscape() rune {
	if p.isEOF() {
		p.panicAt("unterminated string: EOF after backslash")
	}
	ch := p.peek()
	p.advance()
	switch ch {
	case '"', '\\':
		return ch
	case 'n':
		return '\n'
	case 'r':
		return '\r'
	case 't':
		return '\t'
	case 'b':
		return '\b'
	case 'f':
		return '\f'
	case 's':
		return ' '
	case 'u':
		return p.parseUnicodeEscape()
	default:
		p.panicAt(fmt.Sprintf("invalid escape sequence: \\%c", ch))
		return 0 // unreachable
	}
}

func (p *Parser) parseUnicodeEscape() rune {
	if p.peek() != '{' {
		p.panicAt("invalid unicode escape: expected '{'")
	}
	p.advance() // Skip '{'

	hexDigits := make([]rune, 0, 6)
	for !p.isEOF() && p.peek() != '}' {
		if len(hexDigits) >= 6 {
			p.panicAt("invalid unicode escape: codepoint must be 1-6 hex digits")
		}
		hexDigits = append(hexDigits, p.peek())
		p.advance()
	}

	if p.isEOF() {
		p.panicAt("unterminated unicode escape")
	}

	p.advance() // Skip '}'

	if len(hexDigits) == 0 {
		p.panicAt("invalid unicode escape: empty codepoint")
	}

	var codepoint int
	for _, digit := range hexDigits {
		codepoint *= 16
		if digit >= '0' && digit <= '9' {
			codepoint += int(digit - '0')
		} else if digit >= 'a' && digit <= 'f' {
			codepoint += int(digit-'a') + 10
		} else if digit >= 'A' && digit <= 'F' {
			codepoint += int(digit-'A') + 10
		} else {
			p.panicAt(fmt.Sprintf("invalid hex digit in unicode escape: %c", digit))
		}
	}

	if codepoint > 0x10ffff {
		p.panicAt("invalid unicode escape: codepoint out of range")
	}

	if codepoint >= 0xd800 && codepoint <= 0xdfff {
		p.panicAt("invalid unicode escape: surrogate codepoint")
	}

	return rune(codepoint)
}

// parseKeyword parses a hash-prefixed keyword (#true, #false, #null, #inf, #-inf, #nan)
// Returns the keyword without the # prefix and the value type
func (p *Parser) parseKeyword() (string, ValueType) {
	if p.peek() != '#' {
		p.panicAt("expected # for keyword")
	}
	p.advance() // Skip #

	// Check for negative sign (for #-inf)
	var keyword string
	if p.peek() == '-' {
		p.advance() // Skip -
		ident := p.parseIdentifier()
		keyword = "-" + ident
	} else {
		// Parse the keyword identifier
		keyword = p.parseIdentifier()
	}

	// Determine the type based on the keyword
	switch keyword {
	case "true", "false":
		return keyword, ValueTypeBoolean
	case "null":
		return keyword, ValueTypeNull
	case "inf", "-inf", "nan":
		return keyword, ValueTypeNumber
	default:
		p.panicAt(fmt.Sprintf("unknown keyword: #%s", keyword))
		return "", ValueTypeString // unreachable
	}
}

// parseIdentifier parses an identifier from the current position
func (p *Parser) parseIdentifier() string {
	start := p.pos

	if p.isEOF() || !isIdentifierStart(p.peek()) {
		p.panicAt("expected identifier")
	}

	p.advance()

	for !p.isEOF() && isIdentifierContinue(p.peek()) {
		p.advance()
	}

	return string(p.input[start:p.pos])
}

// parseTypeAnnotation consumes the annotation and any following node space.
func (p *Parser) parseTypeAnnotation() string {
	p.advance() // skip '('
	p.skipInlineWhitespaceAndComments()

	var name string
	switch {
	case p.peek() == '"':
		name = p.parseQuotedString()
	case p.isRawString():
		name = p.parseRawString()
	default:
		name = p.parseIdentifier()
	}

	p.skipInlineWhitespaceAndComments()
	if p.peek() != ')' {
		p.panicAt("unterminated type annotation: expected ')'")
	}
	p.advance()
	p.skipInlineWhitespaceAndComments()
	return name
}

// parseQuotedString parses a quoted string from the current position
// Expects the current position to be at the opening quote (")
// Returns the unescaped string content (without quotes)
// Handles both single-line strings ("...") and multiline strings ("""...""")
func (p *Parser) parseQuotedString() string {
	if p.peek() != '"' {
		p.panicAt("expected opening quote")
	}
	p.advance() // Skip first quote

	if p.peek() == '"' {
		p.advance() // Skip second quote
		if p.peek() != '"' {
			return ""
		}
		p.advance() // Skip third quote
		if !p.consumeNewline() {
			p.panicAt("multiline string must be followed by newline")
		}
		return p.parseMultilineString(0)
	}

	var result []rune
	for !p.isEOF() {
		ch := p.peek()
		if isNewline(ch) {
			p.panicAt("single-line string cannot contain newline")
		}
		p.advance()
		switch ch {
		case '"':
			return string(result)
		case '\\':
			if isWhitespace(p.peek()) {
				p.skipWhitespace()
			} else {
				result = append(result, p.parseStringEscape())
			}
		default:
			result = append(result, ch)
		}
	}

	p.panicAt("unterminated string: unexpected EOF")
	return "" // unreachable
}

// parseMultilineString starts after the opening newline. A nonzero hash count
// marks a raw string, where backslashes are literal.
func (p *Parser) parseMultilineString(hashCount int) string {
	type multilineLine struct {
		text          []rune
		literalPrefix int
	}
	var lines []multilineLine
	var line multilineLine

	for !p.isEOF() {
		ch := p.peek()
		switch {
		case ch == '"' && p.isMultilineClose(hashCount):
			if line.literalPrefix != len(line.text) {
				p.panicAt("multiline string closing delimiter must follow only whitespace")
			}
			indent := line.text
			for range 3 + hashCount {
				p.advance()
			}

			var result []rune
			for i, bodyLine := range lines {
				if i > 0 {
					result = append(result, '\n')
				}
				// Blank lines do not need to match the closing indentation.
				if bodyLine.literalPrefix == len(bodyLine.text) {
					continue
				}
				if bodyLine.literalPrefix < len(indent) || !slices.Equal(bodyLine.text[:len(indent)], indent) {
					p.panicAt("multiline string line does not match closing indentation")
				}
				result = append(result, bodyLine.text[len(indent):]...)
			}
			return string(result)
		case p.consumeNewline():
			lines = append(lines, line)
			line = multilineLine{}
		case ch == '\\' && hashCount == 0:
			p.advance()
			if isWhitespace(p.peek()) {
				p.skipWhitespace()
			} else {
				line.text = append(line.text, p.parseStringEscape())
			}
		default:
			if line.literalPrefix == len(line.text) && isNonNewlineWhitespace(ch) {
				line.literalPrefix++
			}
			line.text = append(line.text, ch)
			p.advance()
		}
	}

	p.panicAt("unterminated multiline string: unexpected EOF")
	return "" // unreachable
}

func (p *Parser) isMultilineClose(hashCount int) bool {
	end := p.pos + 3 + hashCount
	if end > len(p.input) || p.input[p.pos+1] != '"' || p.input[p.pos+2] != '"' {
		return false
	}
	for _, r := range p.input[p.pos+3 : end] {
		if r != '#' {
			return false
		}
	}
	return hashCount == 0 || end == len(p.input) || p.input[end] != '#'
}

// isRawString checks if the current position is at the start of a raw string
// Raw strings start with one or more # followed by a quote: #", ##", ###", etc.
func (p *Parser) isRawString() bool {
	if p.peek() != '#' {
		return false
	}

	// Look ahead to find a quote after one or more #
	pos := p.pos
	for pos < len(p.input) && p.input[pos] == '#' {
		pos++
	}

	// Check if we found a quote after the # symbols
	return pos < len(p.input) && p.input[pos] == '"'
}

// parseRawString parses a raw string from the current position
// Expects the current position to be at the first # before the opening quote
// Raw strings are in the form #"..."#, ##"..."##, ###"..."###, etc.
// Multiline raw strings are in the form #"""..."""#, ##"""..."""##, etc.
// The number of # symbols before and after must match
// Returns the literal string content (without delimiters)
func (p *Parser) parseRawString() string {
	if p.peek() != '#' {
		p.panicAt("expected # for raw string")
	}

	// Count the number of # symbols at the start
	hashCount := 0
	for !p.isEOF() && p.peek() == '#' {
		hashCount++
		p.advance()
	}

	if p.peek() != '"' {
		p.panicAt("expected \" after # for raw string")
	}
	p.advance() // Skip first quote

	if p.pos+1 < len(p.input) && p.peek() == '"' && p.input[p.pos+1] == '"' {
		p.advance() // Skip second quote
		p.advance() // Skip third quote
		if !p.consumeNewline() {
			p.panicAt("multiline raw string must be followed by newline")
		}
		return p.parseMultilineString(hashCount)
	}

	// Single-line raw string parsing
	var result []rune

	for !p.isEOF() {
		ch := p.peek()

		// Single-line raw strings cannot contain newlines
		if isNewline(ch) {
			p.panicAt("single-line raw string cannot contain newline")
		}

		// Look for closing quote followed by matching # count
		if ch == '"' {
			p.advance() // Skip the quote

			// Count # symbols after the quote
			closingHashCount := 0
			for !p.isEOF() && p.peek() == '#' {
				closingHashCount++
				p.advance()
			}

			// Check if we found the matching closing delimiter
			if closingHashCount == hashCount {
				return string(result)
			}

			// Not the closing delimiter, restore position and add to result
			// Add the quote and all the # symbols we consumed
			result = append(result, '"')
			for i := 0; i < closingHashCount; i++ {
				result = append(result, '#')
			}
			// Don't restore position - we've already advanced past the # symbols
		} else {
			result = append(result, ch)
			p.advance()
		}
	}

	p.panicAt("unterminated raw string: unexpected EOF")
	return "" // unreachable
}
