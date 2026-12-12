package parser

import (
	"reflect"
	"slices"
)

// CommentPlacement describes where a node-owned comment appears.
type CommentPlacement int

const (
	CommentLeading CommentPlacement = iota
	CommentBody
	CommentOpening // On the same line as the opening brace of a child block.
	CommentTrailing
)

// Comment is a line (//) or block (/* */) comment, including its delimiters.
type Comment struct {
	Text      string
	Placement CommentPlacement
}

// BlockComment is an unattached comment before a node in a document or child block.
// BeforeNode is a zero-based index; the node count denotes the end of the block.
type BlockComment struct {
	Text       string
	BeforeNode int
}

type documentSource struct {
	text     string
	nodes    []Node
	comments []BlockComment
}

// OriginalSource returns the original input if the document has not changed.
func (d *Document) OriginalSource() (string, bool) {
	if d.source != nil && reflect.DeepEqual(d.Nodes, d.source.nodes) && reflect.DeepEqual(d.Comments, d.source.comments) {
		return d.source.text, true
	}
	return "", false
}

func cloneNodes(nodes []Node) []Node {
	cloned := slices.Clone(nodes)
	for i := range cloned {
		n := &cloned[i]
		n.Arguments = slices.Clone(n.Arguments)
		n.Properties = slices.Clone(n.Properties)
		n.Children = cloneNodes(n.Children)
		n.Comments = slices.Clone(n.Comments)
		n.ChildComments = slices.Clone(n.ChildComments)
	}
	return cloned
}

type scannedComment struct {
	start, end int
}

type nodeSpan struct {
	start, end, limit int // first token, after last token, before node terminator
	open, close       int // positions of the child block braces, when present
	children          []nodeSpan
}

func (p *Parser) recordComment(start, end int) {
	if !p.discardComments {
		p.comments = append(p.comments, scannedComment{start, end})
	}
}

// commentGap breaks a comment's association with a following node if there is
// a blank line or intervening syntax (such as a slashdashed node).
func commentGap(input []rune) bool {
	newlines := 0
	for i, r := range input {
		switch r {
		case '\r':
			newlines++
		case '\n':
			if i == 0 || input[i-1] != '\r' {
				newlines++
			}
		default:
			if !isNonNewlineWhitespace(r) {
				return true
			}
		}
		if newlines > 1 {
			return true
		}
	}
	return false
}

func (p *Parser) sameLine(from, to int) bool {
	for _, r := range p.input[from:to] {
		if r == '\r' || r == '\n' {
			return false
		}
	}
	return true
}

func (p *Parser) attachComment(node *Node, c scannedComment, placement CommentPlacement) {
	node.Comments = append(node.Comments, Comment{Text: string(p.input[c.start:c.end]), Placement: placement})
}

func commentsBefore(comments []scannedComment, pos int) (before, after []scannedComment) {
	i := 0
	for i < len(comments) && comments[i].start < pos {
		i++
	}
	return comments[:i], comments[i:]
}

func (p *Parser) attachBlockComments(nodes []Node, spans []nodeSpan, comments []scannedComment) []BlockComment {
	var unattached []BlockComment
	for i := 0; i <= len(nodes) && len(comments) > 0; i++ {
		gap := comments
		if i < len(nodes) {
			gap, comments = commentsBefore(comments, spans[i].start)
		}
		if i > 0 {
			end := spans[i-1].limit
			if end < len(p.input) && p.input[end] == ';' {
				end++
			}
			for len(gap) > 0 && p.sameLine(end, gap[0].start) && !commentGap(p.input[end:gap[0].start]) {
				p.attachComment(&nodes[i-1], gap[0], CommentTrailing)
				end = gap[0].end
				gap = gap[1:]
			}
		}
		leading := len(gap)
		if i < len(nodes) {
			next := spans[i].start
			for leading > 0 && !commentGap(p.input[gap[leading-1].end:next]) {
				leading--
				next = gap[leading].start
			}
		}
		for _, c := range gap[:leading] {
			unattached = append(unattached, BlockComment{Text: string(p.input[c.start:c.end]), BeforeNode: i})
		}
		if i < len(nodes) {
			for _, c := range gap[leading:] {
				p.attachComment(&nodes[i], c, CommentLeading)
			}
			var owned []scannedComment
			owned, comments = commentsBefore(comments, spans[i].limit)
			p.attachNodeComments(&nodes[i], spans[i], owned)
		}
	}
	return unattached
}

func (p *Parser) attachNodeComments(node *Node, span nodeSpan, comments []scannedComment) {
	if span.open != 0 {
		var body, inside []scannedComment
		body, comments = commentsBefore(comments, span.open)
		for _, c := range body {
			p.attachComment(node, c, CommentBody)
		}
		inside, comments = commentsBefore(comments, span.close)
		end := span.open + 1
		for len(inside) > 0 && p.sameLine(end, inside[0].start) && !commentGap(p.input[end:inside[0].start]) {
			p.attachComment(node, inside[0], CommentOpening)
			end = inside[0].end
			inside = inside[1:]
		}
		node.ChildComments = p.attachBlockComments(node.Children, span.children, inside)
	}
	end := span.end
	for _, c := range comments {
		placement := CommentBody
		if c.start >= end && p.sameLine(end, c.start) {
			placement = CommentTrailing
			end = c.end
		}
		p.attachComment(node, c, placement)
	}
}
