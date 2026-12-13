package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSpec_AllEscapes(t *testing.T) {
	input := `node "\"\\\b\f\n\r\t\s"
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "\"\\\b\f\n\r\t "},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_AllNodeFields(t *testing.T) {
	input := `node arg prop=val {
    inner_node
}
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{
					{Key: "prop", Value: Value{Type: ValueTypeString, Value: "val"}},
				},
				Children: []Node{
					{
						Name:       "inner_node",
						Arguments:  []Value{},
						Properties: []Property{},
						Children:   []Node{},
					},
				},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_ArgAndPropSameName(t *testing.T) {
	input := `node arg arg=val
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{
					{Key: "arg", Value: Value{Type: ValueTypeString, Value: "val"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_ArgBare(t *testing.T) {
	input := `node a
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "a"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_ArgFalseType(t *testing.T) {
	input := `node (type)#false
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeBoolean, Value: "false", TypeAnnotation: "type"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_ArgFloatType(t *testing.T) {
	input := `node (type)2.5`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "2.5", TypeAnnotation: "type"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_ArgHexType(t *testing.T) {
	input := `node (type)0x10
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "16", TypeAnnotation: "type", OriginalBase: NumberBaseHexadecimal},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_ArgNullType(t *testing.T) {
	input := `node (type)#null
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNull, Value: "null", TypeAnnotation: "type"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_ArgRawStringType(t *testing.T) {
	input := `node (type)#"str"#
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "str", TypeAnnotation: "type"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_ArgStringType(t *testing.T) {
	input := `node (type)"str"
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "str", TypeAnnotation: "type"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_ArgTrueType(t *testing.T) {
	input := `node (type)#true
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeBoolean, Value: "true", TypeAnnotation: "type"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_ArgType(t *testing.T) {
	input := `node (type)arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg", TypeAnnotation: "type"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_ArgZeroType(t *testing.T) {
	input := `node (type)0
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "0", TypeAnnotation: "type"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_AsteriskInBlockComment(t *testing.T) {
	input := `node /* * */`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BareEmoji(t *testing.T) {
	input := `😁 happy!
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "😁",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "happy!"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BareIdentDot(t *testing.T) {
	input := `node .`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "."},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BareIdentNumericDotFail(t *testing.T) {
	input := `node .0n`

	doc, err := New().Parse(input)

	_ = doc
	assert.Error(t, err)
}

func Test_BareIdentNumericFail(t *testing.T) {
	input := `node 0n`

	doc, err := New().Parse(input)

	_ = doc
	assert.Error(t, err)
}

func Test_BareIdentNumericSignFail(t *testing.T) {
	input := `node +0n`

	doc, err := New().Parse(input)

	_ = doc
	assert.Error(t, err)
}

func Test_BareIdentSign(t *testing.T) {
	input := `node +`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "+"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BareIdentSignDot(t *testing.T) {
	input := `node +.`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "+."},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_Binary(t *testing.T) {
	input := `node 0b10`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "2", OriginalBase: NumberBaseBinary},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BinaryTrailingUnderscore(t *testing.T) {
	input := `node 0b10_`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "2", OriginalBase: NumberBaseBinary},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BinaryUnderscore(t *testing.T) {
	input := `node 0b1_0
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "2", OriginalBase: NumberBaseBinary},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BlankArgType(t *testing.T) {
	input := `node ("")10`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "10", TypeAnnotation: ""},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BlankNodeType(t *testing.T) {
	input := `("")node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:           "node",
				TypeAnnotation: "",
				Arguments:      []Value{},
				Properties:     []Property{},
				Children:       []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BlankPropType(t *testing.T) {
	input := `node key=("")#true
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "key", Value: Value{Type: ValueTypeBoolean, Value: "true", TypeAnnotation: ""}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BlockComment(t *testing.T) {
	input := `node /* comment */ arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BlockCommentAfterNode(t *testing.T) {
	input := `node /* hey */ arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BlockCommentBeforeNode(t *testing.T) {
	input := `/* hey */ node`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BlockCommentBeforeNodeNoSpace(t *testing.T) {
	input := `/* hey*/node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BlockCommentNewline(t *testing.T) {
	input := `/* hey */
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_BomInitial(t *testing.T) {
	input := string([]byte{0xef, 0xbb, 0xbf, 0x6e, 0x6f, 0x64, 0x65, 0x20, 0x61, 0x72, 0x67, 0x0a})

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node",
		Arguments:  []Value{{Type: ValueTypeString, Value: "arg"}},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_BomLaterFail(t *testing.T) {
	input := string([]byte{0x6e, 0x6f, 0x64, 0x65, 0x20, 0xef, 0xbb, 0xbf, 0x61, 0x72, 0x67, 0x0a})

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func Test_BooleanArg(t *testing.T) {
	input := `node #false #true
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeBoolean, Value: "false"},
					{Type: ValueTypeBoolean, Value: "true"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BooleanProp(t *testing.T) {
	input := `node prop1=#true prop2=#false
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "prop1", Value: Value{Type: ValueTypeBoolean, Value: "true"}},
					{Key: "prop2", Value: Value{Type: ValueTypeBoolean, Value: "false"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_BracesInBareId(t *testing.T) {
	input := `foo123{bar}
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "foo123",
				Arguments:  []Value{},
				Properties: []Property{},
				Children: []Node{
					{
						Name:       "bar",
						Arguments:  []Value{},
						Properties: []Property{},
						Children:   []Node{},
					},
				},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_ChevronsInBareId(t *testing.T) {
	input := `foo123<bar>foo weeee
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "foo123<bar>foo",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "weeee"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CommaInBareId(t *testing.T) {
	input := `foo123,bar weeee
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "foo123,bar",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "weeee"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CommentAfterArgType(t *testing.T) {
	input := `node (type)/*hey*/10
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "10", TypeAnnotation: "type"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CommentAfterNodeType(t *testing.T) {
	input := `(type)/*hey*/node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:           "node",
				TypeAnnotation: "type",
				Arguments:      []Value{},
				Properties:     []Property{},
				Children:       []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CommentAfterPropType(t *testing.T) {
	input := `node key=(type)/*hey*/10
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "key", Value: Value{Type: ValueTypeNumber, Value: "10", TypeAnnotation: "type"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CommentAndNewline(t *testing.T) {
	input := `node1 //
node2
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node1",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
			{
				Name:       "node2",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CommentInArgType(t *testing.T) {
	input := `node (type/*hey*/)10
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "10", TypeAnnotation: "type"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CommentInNodeType(t *testing.T) {
	input := `(type/*hey*/)node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:           "node",
				TypeAnnotation: "type",
				Arguments:      []Value{},
				Properties:     []Property{},
				Children:       []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CommentInPropType(t *testing.T) {
	input := `node key=(type/*hey*/)10
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "key", Value: Value{Type: ValueTypeNumber, Value: "10", TypeAnnotation: "type"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CommentedArg(t *testing.T) {
	input := `node /- arg1 arg2
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg2"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CommentedChild(t *testing.T) {
	input := `node arg /- {
     inner_node
}
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CommentedLine(t *testing.T) {
	input := `// node_1
node_2`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node_2",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CommentedNode(t *testing.T) {
	input := `/- node_1
node_2
/- node_3
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node_2",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CommentedProp(t *testing.T) {
	input := `node /- prop=val arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_CrlfBetweenNodes(t *testing.T) {
	input := "node1\r\nnode2\r\n"

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node1",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
			{
				Name:       "node2",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_DashDash(t *testing.T) {
	input := `node --
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "--"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_DotButNoFractionBeforeExponentFail(t *testing.T) {
	input := `node 1.e7`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_DotButNoFractionFail(t *testing.T) {
	input := `node 1.`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_DotInExponentFail(t *testing.T) {
	input := `node 1.0.0`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_DotZeroFail(t *testing.T) {
	input := `node .0`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func Test_Emoji(t *testing.T) {
	input := `node 😀
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "😀"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_Empty(t *testing.T) {
	input := ``

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EmptyArgTypeFail(t *testing.T) {
	input := `node ()10
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func Test_EmptyChild(t *testing.T) {
	input := `node {
}`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_EmptyChildDifferentLines(t *testing.T) {
	input := `node {
}`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_EmptyChildSameLine(t *testing.T) {
	input := `node {}`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_EmptyChildWhitespace(t *testing.T) {
	input := `node {

     }`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_EmptyLineComment(t *testing.T) {
	input := `//
node`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EmptyNodeTypeFail(t *testing.T) {
	input := `()node
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_EmptyPropTypeFail(t *testing.T) {
	input := `node key=()#false
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_EmptyQuotedNodeId(t *testing.T) {
	input := `"" arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EmptyQuotedPropKey(t *testing.T) {
	input := `node ""=empty
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "", Value: Value{Type: ValueTypeString, Value: "empty"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EmptyStringArg(t *testing.T) {
	input := `node ""
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: ""},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EofAfterEscape(t *testing.T) {
	input := `node \`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}}}}
	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_ErrBackslashInBareIdFail(t *testing.T) {
	input := `foo123\bar weeee
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_EscMultipleNewlines(t *testing.T) {
	input := `node "1\


2"
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "12"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EscNewlineInString(t *testing.T) {
	input := `node "hello\nworld"`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "hello\nworld"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EscUnicodeInString(t *testing.T) {
	input := `node "hello\u{0a}world"
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "hello\nworld"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EscapedWhitespace(t *testing.T) {
	input := `// All of these strings are the same
node \
	"Hello\n\tWorld" \
	"""
	Hello
		World
	""" \
	"Hello\n\      \tWorld" \
	"Hello\n\
    \tWorld" \
	"Hello\n\t\
        World"

// Note that this file deliberately mixes space and newline indentation for
// test purposes
`

	doc, err := New().Parse(input)
	assert.NoError(t, err)
	assert.Len(t, doc.Nodes, 1)
	assert.Len(t, doc.Nodes[0].Arguments, 5)
	want := []string{
		"Hello\n\tWorld",
		"Hello\n\tWorld",
		"Hello\n\tWorld",
		"Hello\n\tWorld",
		"Hello\n\tWorld",
	}
	for i, arg := range doc.Nodes[0].Arguments {
		assert.Equal(t, ValueTypeString, arg.Type)
		assert.Equal(t, want[i], arg.Value)
	}
}

func TestSpec_Escline(t *testing.T) {
	input := `node \
    arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node",
		Arguments:  []Value{{Type: ValueTypeString, Value: "arg"}},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EsclineAfterSemicolon(t *testing.T) {
	input := `node; \
node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
		{Name: "node", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
	}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EsclineAlone(t *testing.T) {
	input := `\
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EsclineEmptyLine(t *testing.T) {
	input := `\

node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node",
		Arguments:  []Value{},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EsclineEndOfNode(t *testing.T) {
	input := `a \

b
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "a", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
		{Name: "b", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
	}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EsclineInChildBlock(t *testing.T) {
	input := `parent {
    child
    \ // comment
    child
}
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "parent",
		Arguments:  []Value{},
		Properties: []Property{},
		Children: []Node{
			{Name: "child", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
			{Name: "child", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
		},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EsclineLineComment(t *testing.T) {
	input := `node \   // comment
    arg \// comment
    arg2
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeString, Value: "arg"},
			{Type: ValueTypeString, Value: "arg2"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EsclineNode(t *testing.T) {
	input := `node1
\
node2
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node1", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
		{Name: "node2", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
	}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EsclineNodeType(t *testing.T) {
	input := `\
(type)node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:           "node",
		TypeAnnotation: "type",
		Arguments:      []Value{},
		Properties:     []Property{},
		Children:       []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_EsclineSlashdash(t *testing.T) {
	input := `node
\
/-
node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_FalsePrefixInBareId(t *testing.T) {
	input := `false_id
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "false_id",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_FalsePrefixInPropKey(t *testing.T) {
	input := `node false_id=1
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "false_id", Value: Value{Type: ValueTypeNumber, Value: "1"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_FalsePropKeyFail(t *testing.T) {
	input := `node false=1
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_FloatingPointKeywordIdentifierStringsFail(t *testing.T) {
	input := `floats inf -inf nan
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_FloatingPointKeywords(t *testing.T) {
	input := `floats #inf #-inf #nan
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "floats",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "inf"},
					{Type: ValueTypeNumber, Value: "-inf"},
					{Type: ValueTypeNumber, Value: "nan"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_HashInIdFail(t *testing.T) {
	input := `foo#bar weee
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func Test_Hex(t *testing.T) {
	input := `node 0xabcdef1234567890`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "12379813812177893520", OriginalBase: NumberBaseHexadecimal},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_HexInt(t *testing.T) {
	input := `node 0xABCDEF0123456789abcdef
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "207698809136909011942886895", OriginalBase: NumberBaseHexadecimal},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_HexIntUnderscores(t *testing.T) {
	input := `node 0xABC_def_0123`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "737894400291", OriginalBase: NumberBaseHexadecimal},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_HexLeadingZero(t *testing.T) {
	input := `node 0x01`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "1", OriginalBase: NumberBaseHexadecimal},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_IllegalCharInBinaryFail(t *testing.T) {
	input := `node 0bx01
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_IllegalCharInHexFail(t *testing.T) {
	input := `node 0x10g10`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_IllegalCharInOctalFail(t *testing.T) {
	input := `node 0o45678`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func Test_InitialSlashdash(t *testing.T) {
	input := `/-node here
another-node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "another-node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_IntMultipleUnderscore(t *testing.T) {
	input := `node 1_2_3_4`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "1_2_3_4"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_JustBlockComment(t *testing.T) {
	input := `/* hey */`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_JustChild(t *testing.T) {
	input := `node {
    inner_node
}`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children: []Node{
					{
						Name:       "inner_node",
						Arguments:  []Value{},
						Properties: []Property{},
						Children:   []Node{},
					},
				},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_JustNewline(t *testing.T) {
	input := `
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_JustNodeId(t *testing.T) {
	input := `node`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_JustSpace(t *testing.T) {
	input := ` `

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_JustSpaceInArgTypeFail(t *testing.T) {
	input := `node ( )false
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_JustSpaceInNodeTypeFail(t *testing.T) {
	input := `( )node
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_JustSpaceInPropTypeFail(t *testing.T) {
	input := `node key=( )0x10
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_JustTypeNoArgFail(t *testing.T) {
	input := `node (type)
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_JustTypeNoNodeIdFail(t *testing.T) {
	input := `(type)
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_JustTypeNoPropFail(t *testing.T) {
	input := `node key=(type)
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func Test_LeadingNewline(t *testing.T) {
	input := `
node`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_LeadingZeroBinary(t *testing.T) {
	input := `node 0b01
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "1", OriginalBase: NumberBaseBinary}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_LeadingZeroInt(t *testing.T) {
	input := `node 011
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "011"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_LeadingZeroOct(t *testing.T) {
	input := `node 0o01
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "1", OriginalBase: NumberBaseOctal}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_LegacyRawStringFail(t *testing.T) {
	input := `node r"foo"
`

	doc, err := New().Parse(input)
	_ = doc
	assert.Error(t, err)
}

func TestSpec_LegacyRawStringHashFail(t *testing.T) {
	input := `node r#"foo"#
`

	doc, err := New().Parse(input)
	_ = doc
	assert.Error(t, err)
}

func Test_MultilineComment(t *testing.T) {
	input := `node /*
some
comments
*/ arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineNodes(t *testing.T) {
	input := `node \
    arg1 \// comment
    arg2
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeString, Value: "arg1"},
			{Type: ValueTypeString, Value: "arg2"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineRawString(t *testing.T) {
	input := `node #"""
hey
everyone
how goes?
"""#
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "hey\neveryone\nhow goes?"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineRawStringContainingQuotes(t *testing.T) {
	input := `node ##"""
"""triple-quote"""
##"too few quotes"##
#"""too few #"""#
"""##
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "\"\"\"triple-quote\"\"\"\n##\"too few quotes\"##\n#\"\"\"too few #\"\"\"#"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineRawStringEmpty(t *testing.T) {
	input := `node #"""
"""#`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: ""},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineRawStringEmptyIndented(t *testing.T) {
	input := `node #"""
	"""#`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: ""},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineRawStringIndented(t *testing.T) {
	input := `node #"""
    hey
   everyone
     how goes?
  """#
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "  hey\n everyone\n   how goes?"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineRawStringNonMatchingPrefixCharacterErrorFail(t *testing.T) {
	input := `node #"""
    hey
   everyone
	   how goes?
  """#
`

	doc, err := New().Parse(input)

	_ = doc
	assert.Error(t, err)
}

func TestSpec_MultilineRawStringNonMatchingPrefixCountErrorFail(t *testing.T) {
	input := `node #"""
    hey
 everyone
     how goes?
  """#
`

	doc, err := New().Parse(input)

	_ = doc
	assert.Error(t, err)
}

func TestSpec_MultilineRawStringSingleLineErrFail(t *testing.T) {
	input := `node #"""one line"""#`

	doc, err := New().Parse(input)

	_ = doc
	assert.Error(t, err)
}

func TestSpec_MultilineRawStringSingleQuoteErrFail(t *testing.T) {
	input := `node #"
hey
everyone
how goes?
"#
`

	doc, err := New().Parse(input)

	_ = doc
	assert.Error(t, err)
}

func TestSpec_MultilineString(t *testing.T) {
	input := `node """
hey
everyone
how goes?
"""
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "hey\neveryone\nhow goes?"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineStringContainingQuotes(t *testing.T) {
	input := `node """
this string contains "quotes", twice""
"""
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "this string contains \"quotes\", twice\"\""},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineStringDoubleBackslash(t *testing.T) {
	input := `node """
a\\ b
a\\\ b
"""
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "a\\ b\na\\b"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineStringEmpty(t *testing.T) {
	input := `node """
"""`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: ""},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineStringEmptyIndented(t *testing.T) {
	input := `node """
	"""`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: ""},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineStringEscapeDelimiter(t *testing.T) {
	input := `node """
\"""
"""
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "\"\"\""}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineStringEscapeInClosingLine(t *testing.T) {
	input := `node """
  foo \
bar
  baz
  \   """
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeString, Value: "foo bar\nbaz"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineStringEscapeInClosingLineShallow(t *testing.T) {
	input := `node """
  foo \
bar
  baz
\   """
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeString, Value: "  foo bar\n  baz"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineStringEscapeNewlineAtEnd(t *testing.T) {
	input := `node """
    a
   \
"""
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeString, Value: " a"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineStringEscapeNewlineAtEndFail(t *testing.T) {
	input := `node """
a
   \
"""
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_MultilineStringFinalWhitespaceEscapeFail(t *testing.T) {
	input := `node """
  foo
  bar\
  """`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_MultilineStringIndented(t *testing.T) {
	input := `node """
    hey
   everyone
     how goes?
  """
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "  hey\n everyone\n   how goes?"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineStringNonLiteralPrefixFail(t *testing.T) {
	input := `node """
\s escaped prefix
  literal prefix
  """
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_MultilineStringNonMatchingPrefixCharacterErrorFail(t *testing.T) {
	input := `node """
    hey
   everyone
	   how goes?
  """
`

	doc, err := New().Parse(input)
	_ = doc
	assert.Error(t, err)
}

func TestSpec_MultilineStringNonMatchingPrefixCountErrorFail(t *testing.T) {
	input := `node """
    hey
 everyone
     how goes?
  """
`

	doc, err := New().Parse(input)
	_ = doc
	assert.Error(t, err)
}

func TestSpec_MultilineStringOnly1Quote(t *testing.T) {
	input := "node \"\"\"\n\"\n\"\"\"\n"

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "\""}}, Properties: []Property{}, Children: []Node{}},
	}}
	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineStringOnly2Quotes(t *testing.T) {
	input := "node \"\"\"\n\"\"\n\"\"\"\n"

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "\"\""}}, Properties: []Property{}, Children: []Node{}},
	}}
	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineStringSingleLineErrFail(t *testing.T) {
	input := `node """one line"""`

	doc, err := New().Parse(input)
	_ = doc
	assert.Error(t, err)
}

func TestSpec_MultilineStringSingleQuoteErrFail(t *testing.T) {
	input := `node "
hey
everyone
how goes?
"
`

	doc, err := New().Parse(input)
	_ = doc
	assert.Error(t, err)
}

func TestSpec_MultilineStringWhitespaceOnly(t *testing.T) {
	input := "// This file deliberately contains unusual whitespace\n" +
		"// The first two strings are empty\n" +
		"node \"\"\"\n" +
		"\u2001 \t\"\"\" \"\"\"\n" +
		"\u2007\t\u00a0\\\n" +
		"   \u2009\u2000        \n" +
		"\u2007\t\u00a0\"\"\" \"\"\"\n" +
		"     \u2009\u2000                     \n" +
		"\u2007\"\"\"\\\n" +
		"    \\ // The next two strings contains only whitespace\n" +
		"    \"\"\"\n" +
		" \u00a0\u205f    \n" +
		"       \n" +
		" \u00a0\u205f   \\s \n" +
		" \u00a0\u205f \"\"\" #\"\"\"\n" +
		"\u00a0\u205f\u2009\u2000\n" +
		"\n" +
		"  \"\"\"#\n"

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeString, Value: ""},
			{Type: ValueTypeString, Value: ""},
			{Type: ValueTypeString, Value: ""},
			{Type: ValueTypeString, Value: "\n\n    "},
			{Type: ValueTypeString, Value: "\n"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultilineStringWrappedBinary(t *testing.T) {
	input := `node """
    dead\
    beef
    """
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeString, Value: "deadbeef"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_MultipleDotsInFloatBeforeExponentFail(t *testing.T) {
	input := `node 1.0.0e7`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_MultipleDotsInFloatFail(t *testing.T) {
	input := `node 1.0.0`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_MultipleEsInFloatFail(t *testing.T) {
	input := `node 1.0E10e10
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_MultipleXInHexFail(t *testing.T) {
	input := `node 0xx10`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func Test_NegativeExponent(t *testing.T) {
	input := `node 1.0e-10`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "1.0e-10"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_NegativeFloat(t *testing.T) {
	input := `node -1.0 key=-10.0`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "-1.0"},
				},
				Properties: []Property{
					{Key: "key", Value: Value{Type: ValueTypeNumber, Value: "-10.0"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_NegativeInt(t *testing.T) {
	input := `node -10 prop=-15`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "-10"},
				},
				Properties: []Property{
					{Key: "prop", Value: Value{Type: ValueTypeNumber, Value: "-15"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_NestedBlockComment(t *testing.T) {
	input := `node /* hi /* there */ everyone */ arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_NestedChildren(t *testing.T) {
	input := `node1 {
    node2 {
        node
    }
}`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node1",
				Arguments:  []Value{},
				Properties: []Property{},
				Children: []Node{
					{
						Name:       "node2",
						Arguments:  []Value{},
						Properties: []Property{},
						Children: []Node{
							{
								Name:       "node",
								Arguments:  []Value{},
								Properties: []Property{},
								Children:   []Node{},
							},
						},
					},
				},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_NestedComments(t *testing.T) {
	input := `node /*/* nested */*/ arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_NestedMultilineBlockComment(t *testing.T) {
	input := `node /*
hey /*
how's
*/
    it going
    */ arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_NewlineBetweenNodes(t *testing.T) {
	input := `node1
node2
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node1",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
			{
				Name:       "node2",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_NewlinesInBlockComment(t *testing.T) {
	input := `node /* hey so
I was thinking
about newts */ arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_NoDecimalExponent(t *testing.T) {
	input := `node 1e10`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "1e10"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_NoDigitsInHexFail(t *testing.T) {
	input := `node 0x`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_NoIntegerDigitFail(t *testing.T) {
	input := `node .1`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_NoSolidusEscapeFail(t *testing.T) {
	input := `node "\/"
`

	doc, err := New().Parse(input)
	_ = doc
	assert.Error(t, err)
}

func Test_NodeFalse(t *testing.T) {
	input := `node #false
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeBoolean, Value: "false"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_NodeTrue(t *testing.T) {
	input := `node #true
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeBoolean, Value: "true"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_NodeType(t *testing.T) {
	input := `(type)node`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:           "node",
				TypeAnnotation: "type",
				Arguments:      []Value{},
				Properties:     []Property{},
				Children:       []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_NullArg(t *testing.T) {
	input := `node #null
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNull, Value: "null"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_NullPrefixInBareId(t *testing.T) {
	input := `null_id
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "null_id",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_NullPrefixInPropKey(t *testing.T) {
	input := `node null_id=1
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "null_id", Value: Value{Type: ValueTypeNumber, Value: "1"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_NullProp(t *testing.T) {
	input := `node prop=#null
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "prop", Value: Value{Type: ValueTypeNull, Value: "null"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_NullPropKeyFail(t *testing.T) {
	input := `node null=1
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func Test_NumericArg(t *testing.T) {
	input := `node 15.7`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "15.7"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_NumericProp(t *testing.T) {
	input := `node prop=10.0`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "prop", Value: Value{Type: ValueTypeNumber, Value: "10.0"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_Octal(t *testing.T) {
	input := `node 0o76543210`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "16434824", OriginalBase: NumberBaseOctal},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_OnlyCr(t *testing.T) {
	input := "\r"

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_OnlyLineComment(t *testing.T) {
	input := `// hi`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_OnlyLineCommentCrlf(t *testing.T) {
	input := "// comment\r\n"

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_OnlyLineCommentNewline(t *testing.T) {
	input := `// hiiii
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_OptionalChildSemicolon(t *testing.T) {
	input := `node {foo;bar;baz}
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node",
		Arguments:  []Value{},
		Properties: []Property{},
		Children: []Node{
			{Name: "foo", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
			{Name: "bar", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
			{Name: "baz", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
		},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_ParensInBareIdFail(t *testing.T) {
	input := `foo123(bar)foo weeee
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_ParseAllArgTypes(t *testing.T) {
	input := `node 1 1.0 1.0e10 1.0e-10 0x01 0o07 0b10 arg "arg" #"arg\"# #true #false #null
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeNumber, Value: "1"},
			{Type: ValueTypeNumber, Value: "1.0"},
			{Type: ValueTypeNumber, Value: "1.0e10"},
			{Type: ValueTypeNumber, Value: "1.0e-10"},
			{Type: ValueTypeNumber, Value: "1", OriginalBase: NumberBaseHexadecimal},
			{Type: ValueTypeNumber, Value: "7", OriginalBase: NumberBaseOctal},
			{Type: ValueTypeNumber, Value: "2", OriginalBase: NumberBaseBinary},
			{Type: ValueTypeString, Value: "arg"},
			{Type: ValueTypeString, Value: "arg"},
			{Type: ValueTypeString, Value: "arg\\"},
			{Type: ValueTypeBoolean, Value: "true"},
			{Type: ValueTypeBoolean, Value: "false"},
			{Type: ValueTypeNull, Value: "null"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_PositiveExponent(t *testing.T) {
	input := `node 1.0e+10`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "1.0e+10"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_PositiveInt(t *testing.T) {
	input := `node +10`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "+10"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_PreserveDuplicateNodes(t *testing.T) {
	input := `node
node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_PreserveNodeOrder(t *testing.T) {
	input := `node2
node5
node1`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node2",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
			{
				Name:       "node5",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
			{
				Name:       "node1",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_PropFalseType(t *testing.T) {
	input := `node key=(type)#false
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "key", Value: Value{Type: ValueTypeBoolean, Value: "false", TypeAnnotation: "type"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_PropFloatType(t *testing.T) {
	input := `node key=(type)2.5E10
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "key", Value: Value{Type: ValueTypeNumber, Value: "2.5E10", TypeAnnotation: "type"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_PropHexType(t *testing.T) {
	input := `node key=(type)0x10
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "key", Value: Value{Type: ValueTypeNumber, Value: "16", TypeAnnotation: "type", OriginalBase: NumberBaseHexadecimal}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_PropIdentifierType(t *testing.T) {
	input := `node key=(type)str
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "key", Value: Value{Type: ValueTypeString, Value: "str", TypeAnnotation: "type"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_PropNullType(t *testing.T) {
	input := `node key=(type)#null
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "key", Value: Value{Type: ValueTypeNull, Value: "null", TypeAnnotation: "type"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_PropRawStringType(t *testing.T) {
	input := `node key=(type)#"str"#
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "key", Value: Value{Type: ValueTypeString, Value: "str", TypeAnnotation: "type"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_PropStringType(t *testing.T) {
	input := `node key=(type)"str"
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "key", Value: Value{Type: ValueTypeString, Value: "str", TypeAnnotation: "type"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_PropTrueType(t *testing.T) {
	input := `node key=(type)#true
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "key", Value: Value{Type: ValueTypeBoolean, Value: "true", TypeAnnotation: "type"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_PropType(t *testing.T) {
	input := `node key=(type)#true
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:      "node",
		Arguments: []Value{},
		Properties: []Property{
			{Key: "key", Value: Value{Type: ValueTypeBoolean, Value: "true", TypeAnnotation: "type"}},
		},
		Children: []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_PropZeroType(t *testing.T) {
	input := `node key=(type)0
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "key", Value: Value{Type: ValueTypeNumber, Value: "0", TypeAnnotation: "type"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_QuestionMarkBeforeNumber(t *testing.T) {
	input := `node ?15
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "?15"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_QuoteInBareIdFail(t *testing.T) {
	input := `foo123"bar weeee
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_QuotedArgType(t *testing.T) {
	input := `node ("type/")10`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeNumber, Value: "10", TypeAnnotation: "type/"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_QuotedNodeName(t *testing.T) {
	input := `"0node"`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "0node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_QuotedNodeType(t *testing.T) {
	input := `("type/")node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:           "node",
		TypeAnnotation: "type/",
		Arguments:      []Value{},
		Properties:     []Property{},
		Children:       []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_QuotedNumeric(t *testing.T) {
	input := `node prop="10.0"`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "prop", Value: Value{Type: ValueTypeString, Value: "10.0"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_QuotedPropName(t *testing.T) {
	input := `node "0prop"=val
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "0prop", Value: Value{Type: ValueTypeString, Value: "val"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_QuotedPropType(t *testing.T) {
	input := `node key=("type/")#true
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:      "node",
		Arguments: []Value{},
		Properties: []Property{
			{Key: "key", Value: Value{Type: ValueTypeBoolean, Value: "true", TypeAnnotation: "type/"}},
		},
		Children: []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_RNode(t *testing.T) {
	input := `r "arg"
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "r",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_RawArgType(t *testing.T) {
	input := `node (type)#true
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeBoolean, Value: "true", TypeAnnotation: "type"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_RawNodeName(t *testing.T) {
	input := `#"\node"#
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       `\node`,
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_RawNodeType(t *testing.T) {
	input := `(type)node`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:           "node",
		TypeAnnotation: "type",
		Arguments:      []Value{},
		Properties:     []Property{},
		Children:       []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_RawPropType(t *testing.T) {
	input := `node key=(type)#true
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:      "node",
		Arguments: []Value{},
		Properties: []Property{
			{Key: "key", Value: Value{Type: ValueTypeBoolean, Value: "true", TypeAnnotation: "type"}},
		},
		Children: []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_RawStringArg(t *testing.T) {
	input := `node_1 #""arg\n"and #stuff"#
node_2 ##"#"arg\n"#and #stuff"##
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node_1",
				Arguments: []Value{
					{Type: ValueTypeString, Value: `"arg\n"and #stuff`},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
			{
				Name: "node_2",
				Arguments: []Value{
					{Type: ValueTypeString, Value: `#"arg\n"#and #stuff`},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_RawStringBackslash(t *testing.T) {
	input := `node #"\n"#
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: `\n`}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_RawStringHashNoEsc(t *testing.T) {
	input := `node #"#"#
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "#"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_RawStringJustBackslash(t *testing.T) {
	input := `node #"\"#
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: `\`}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_RawStringJustQuoteFail(t *testing.T) {
	input := `// This fails because ` + "`" + `"""` + "`" + ` MUST be followed by a newline.
node #"""#
`

	doc, err := New().Parse(input)
	_ = doc
	assert.Error(t, err)
}

func TestSpec_RawStringMultipleHash(t *testing.T) {
	input := `node ###""#"##"###
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: `"#"##`}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_RawStringNewline(t *testing.T) {
	input := `node #"""
hello
world
"""#
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "hello\nworld"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_RawStringProp(t *testing.T) {
	input := `node_1 prop=#""arg#"\n"#
node_2 prop=##"#"arg#"#\n"##
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node_1",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "prop", Value: Value{Type: ValueTypeString, Value: `"arg#"\n`}},
				},
				Children: []Node{},
			},
			{
				Name:      "node_2",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "prop", Value: Value{Type: ValueTypeString, Value: `#"arg#"#\n`}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_RawStringQuote(t *testing.T) {
	input := `node #"a"b"#
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: `a"b`}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_RepeatedArg(t *testing.T) {
	input := `node arg arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_RepeatedProp(t *testing.T) {
	input := `node prop=10 prop=11`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "prop", Value: Value{Type: ValueTypeNumber, Value: "11"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_SameNameNodes(t *testing.T) {
	input := `node
node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
			{
				Name:       "node",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_SciNotationLarge(t *testing.T) {
	input := `node prop=1.23E+1000`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "prop", Value: Value{Type: ValueTypeNumber, Value: "1.23E+1000"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_SciNotationSmall(t *testing.T) {
	input := `node prop=1.23E-1000`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "prop", Value: Value{Type: ValueTypeNumber, Value: "1.23E-1000"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SemicolonAfterChild(t *testing.T) {
	input := `node {
     childnode
};
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node",
		Arguments:  []Value{},
		Properties: []Property{},
		Children: []Node{
			{Name: "childnode", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
		},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SemicolonInChild(t *testing.T) {
	input := `node1 {
      node2;
}`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node1",
		Arguments:  []Value{},
		Properties: []Property{},
		Children: []Node{
			{Name: "node2", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
		},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SemicolonMissingAfterChildrenFail(t *testing.T) {
	input := `foo123{bar}foo weeee
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func Test_SemicolonSeparated(t *testing.T) {
	input := `node1;node2`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node1",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
			{
				Name:       "node2",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_SemicolonSeparatedNodes(t *testing.T) {
	input := `node1; node2; `

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node1",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
			{
				Name:       "node2",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_SemicolonTerminated(t *testing.T) {
	input := `node1;`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node1",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_SingleArg(t *testing.T) {
	input := `node arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_SingleProp(t *testing.T) {
	input := `node prop=val
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "prop", Value: Value{Type: ValueTypeString, Value: "val"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashInBareIdFail(t *testing.T) {
	input := `foo123/bar weeee
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_SlashdashAfterArgTypeFail(t *testing.T) {
	input := `node (ty)/-arg1 arg2
`

	_, err := New().Parse(input)

	assert.Error(t, err)
}

func TestSpec_SlashdashAfterNodeTypeFail(t *testing.T) {
	input := `(ty)/-node
other-node
`

	_, err := New().Parse(input)

	assert.Error(t, err)
}

func TestSpec_SlashdashAfterPropKeyFail(t *testing.T) {
	input := `node key /- = value
`

	_, err := New().Parse(input)

	assert.Error(t, err)
}

func TestSpec_SlashdashAfterPropValTypeFail(t *testing.T) {
	input := `node key=(ty)/-val other-arg
`

	_, err := New().Parse(input)

	assert.Error(t, err)
}

func TestSpec_SlashdashAfterTypeFail(t *testing.T) {
	input := `node (type) /- arg1 arg2
`

	_, err := New().Parse(input)

	assert.Error(t, err)
}

func TestSpec_SlashdashArgAfterNewlineEsc(t *testing.T) {
	input := `node \
    /- arg arg2
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeString, Value: "arg2"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashArgBeforeNewlineEsc(t *testing.T) {
	input := `node /-    \
    arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node",
		Arguments:  []Value{},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashBeforeChildrenEndFail(t *testing.T) {
	input := `node {
    child1
    /-
}
`

	_, err := New().Parse(input)

	assert.Error(t, err)
}

func TestSpec_SlashdashBeforeEofFail(t *testing.T) {
	input := `node foo /-
`

	_, err := New().Parse(input)

	assert.Error(t, err)
}

func TestSpec_SlashdashBeforePropValueFail(t *testing.T) {
	input := `node key = /-val etc
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_SlashdashBeforeSemicolonFail(t *testing.T) {
	input := `node foo /-;
`

	_, err := New().Parse(input)

	assert.Error(t, err)
}

func TestSpec_SlashdashBetweenChildBlocksFail(t *testing.T) {
	input := `node { one } /- { two } { three }
`

	_, err := New().Parse(input)

	assert.Error(t, err)
}

func TestSpec_SlashdashChild(t *testing.T) {
	input := `node /- {
    node2
}
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node",
		Arguments:  []Value{},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashChildBlockBeforeEntryErrFail(t *testing.T) {
	input := `node /-{
    child
} foo {
    bar
}
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_SlashdashEmptyChild(t *testing.T) {
	input := `node /- {
}
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node",
		Arguments:  []Value{},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashEsclineBeforeArgType(t *testing.T) {
	input := `node /-\
(ty)arg1 arg2
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeString, Value: "arg2"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashEsclineBeforeChildren(t *testing.T) {
	input := `node arg1 /-\
{
}
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeString, Value: "arg1"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashEsclineBeforeNode(t *testing.T) {
	input := `/-\
node1
node2
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node2",
		Arguments:  []Value{},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashFalseNode(t *testing.T) {
	input := `node foo /-
not-a-node bar
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeString, Value: "foo"},
			{Type: ValueTypeString, Value: "bar"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashFullNode(t *testing.T) {
	input := `/- node 1.0 "a" b="""
b
"""
`

	doc, err := New().Parse(input)

	assert.NoError(t, err)
	assert.Empty(t, doc.Nodes)
}

func TestSpec_SlashdashInSlashdash(t *testing.T) {
	input := `/- node1 /- 1.0
node2`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node2",
		Arguments:  []Value{},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashInsideArgTypeFail(t *testing.T) {
	input := `node (/-bad)nope
`

	_, err := New().Parse(input)

	assert.Error(t, err)
}

func TestSpec_SlashdashInsideNodeTypeFail(t *testing.T) {
	input := `(/-ty)node
`

	_, err := New().Parse(input)

	assert.Error(t, err)
}

func TestSpec_SlashdashMultiLineCommentEntry(t *testing.T) {
	input := `node 1 /- /*
multi
line
comment
here
*/ 2 3
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeNumber, Value: "1"},
			{Type: ValueTypeNumber, Value: "3"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashMultiLineCommentInline(t *testing.T) {
	input := `node 1 /-/*two*/2 3
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeNumber, Value: "1"},
			{Type: ValueTypeNumber, Value: "3"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashMultipleChildBlocks(t *testing.T) {
	input := `node foo /-{
    one
} \
/-{
    two
} {
    three
} /-{
    four
}
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeString, Value: "foo"},
		},
		Properties: []Property{},
		Children: []Node{
			{Name: "three", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
		},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashNegativeNumber(t *testing.T) {
	input := `node /--1.0 2.0`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeNumber, Value: "2.0"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashNewlineBeforeChildren(t *testing.T) {
	input := `node 1 2 /-
{
    child
}
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeNumber, Value: "1"},
			{Type: ValueTypeNumber, Value: "2"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashNewlineBeforeEntry(t *testing.T) {
	input := `node 1 /-
2 3
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeNumber, Value: "1"},
			{Type: ValueTypeNumber, Value: "3"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashNewlineBeforeNode(t *testing.T) {
	input := `/-
node 1 2 3
`

	doc, err := New().Parse(input)

	assert.NoError(t, err)
	assert.Empty(t, doc.Nodes)
}

func TestSpec_SlashdashNodeInChild(t *testing.T) {
	input := `node1 {
    /- node2
}`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node1",
		Arguments:  []Value{},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashNodeWithChild(t *testing.T) {
	input := `/- node {
   node2
}`

	doc, err := New().Parse(input)

	assert.NoError(t, err)
	assert.Empty(t, doc.Nodes)
}

func TestSpec_SlashdashOnlyNode(t *testing.T) {
	input := `/-node
`

	doc, err := New().Parse(input)

	assert.NoError(t, err)
	assert.Empty(t, doc.Nodes)
}

func TestSpec_SlashdashOnlyNodeWithSpace(t *testing.T) {
	input := `/- node`

	doc, err := New().Parse(input)

	assert.NoError(t, err)
	assert.Empty(t, doc.Nodes)
}

func TestSpec_SlashdashProp(t *testing.T) {
	input := `node /- key=value arg
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeString, Value: "arg"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashRawPropKey(t *testing.T) {
	input := `node /- key=value
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node",
		Arguments:  []Value{},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashRepeatedProp(t *testing.T) {
	input := `node arg=correct /- arg=wrong
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:      "node",
		Arguments: []Value{},
		Properties: []Property{
			{Key: "arg", Value: Value{Type: ValueTypeString, Value: "correct"}},
		},
		Children: []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashSingleLineCommentEntry(t *testing.T) {
	input := `node 1 /- // stuff
2 3
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name: "node",
		Arguments: []Value{
			{Type: ValueTypeNumber, Value: "1"},
			{Type: ValueTypeNumber, Value: "3"},
		},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SlashdashSingleLineCommentNode(t *testing.T) {
	input := `/- // this is a comment
node1
node2
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node2",
		Arguments:  []Value{},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SpaceAfterArgType(t *testing.T) {
	input := `node (type) 10
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "10", TypeAnnotation: "type"}}, Properties: []Property{}, Children: []Node{}},
	}}
	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SpaceAfterNodeType(t *testing.T) {
	input := `(type) node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node", TypeAnnotation: "type", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
	}}
	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SpaceAfterPropType(t *testing.T) {
	input := `node key=(type) #false
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node", Arguments: []Value{}, Properties: []Property{{Key: "key", Value: Value{Type: ValueTypeBoolean, Value: "false", TypeAnnotation: "type"}}}, Children: []Node{}},
	}}
	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SpaceAroundPropMarker(t *testing.T) {
	input := `node foo = bar
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:      "node",
		Arguments: []Value{},
		Properties: []Property{
			{Key: "foo", Value: Value{Type: ValueTypeString, Value: "bar"}},
		},
		Children: []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SpaceInArgType(t *testing.T) {
	input := `node (type )#false
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node", Arguments: []Value{{Type: ValueTypeBoolean, Value: "false", TypeAnnotation: "type"}}, Properties: []Property{}, Children: []Node{}},
	}}
	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SpaceInNodeType(t *testing.T) {
	input := `( type)node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node", TypeAnnotation: "type", Arguments: []Value{}, Properties: []Property{}, Children: []Node{}},
	}}
	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SpaceInPropType(t *testing.T) {
	input := `node key=(type )#false
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node", Arguments: []Value{}, Properties: []Property{{Key: "key", Value: Value{Type: ValueTypeBoolean, Value: "false", TypeAnnotation: "type"}}}, Children: []Node{}},
	}}
	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_SquareBracketInBareIdFail(t *testing.T) {
	input := `foo123[bar]foo weeee
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func Test_StringArg(t *testing.T) {
	input := `node "arg"`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "arg"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_StringEscapedLiteralWhitespace(t *testing.T) {
	input := `node "Hello \
World \          Stuff"
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "Hello World Stuff"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_StringProp(t *testing.T) {
	input := `node prop="val"`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "prop", Value: Value{Type: ValueTypeString, Value: "val"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_TabSpace(t *testing.T) {
	input := `node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node",
		Arguments:  []Value{},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_TrailingCrlf(t *testing.T) {
	input := `node
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:       "node",
		Arguments:  []Value{},
		Properties: []Property{},
		Children:   []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_TrailingUnderscoreHex(t *testing.T) {
	input := `node 0x123abc_`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "1194684", OriginalBase: NumberBaseHexadecimal}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_TrailingUnderscoreOctal(t *testing.T) {
	input := `node 0o123_
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "83", OriginalBase: NumberBaseOctal}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_TruePrefixInBareId(t *testing.T) {
	input := `true_id
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "true_id",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_TruePrefixInPropKey(t *testing.T) {
	input := `node true_id=1
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:      "node",
				Arguments: []Value{},
				Properties: []Property{
					{Key: "true_id", Value: Value{Type: ValueTypeNumber, Value: "1"}},
				},
				Children: []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_TruePropKeyFail(t *testing.T) {
	input := `node true=1
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func Test_TwoNodes(t *testing.T) {
	input := `node1
node2
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name:       "node1",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
			{
				Name:       "node2",
				Arguments:  []Value{},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_TypeBeforePropKeyFail(t *testing.T) {
	input := `node (type)key=10
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnbalancedRawHashesFail(t *testing.T) {
	input := `node ##"foo"#
`

	doc, err := New().Parse(input)
	_ = doc
	assert.Error(t, err)
}

func TestSpec_UnderscoreAtStartOfFractionFail(t *testing.T) {
	input := `node 1._7`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnderscoreAtStartOfHexFail(t *testing.T) {
	input := `node 0x_10`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnderscoreBeforeNumber(t *testing.T) {
	input := `node _15
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "_15"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_UnderscoreInExponent(t *testing.T) {
	input := `node 1.0e-10_0
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "1.0e-10_0"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_UnderscoreInFloat(t *testing.T) {
	input := `node 1_1.0
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "1_1.0"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_UnderscoreInFraction(t *testing.T) {
	input := `node 1.0_2`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "1.0_2"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_UnderscoreInInt(t *testing.T) {
	input := `node 1_0
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "1_0"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_UnderscoreInOctal(t *testing.T) {
	input := `node 0o012_3456_7`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "342391", OriginalBase: NumberBaseOctal}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_UnicodeDeleteFail(t *testing.T) {
	input := `// 0x007F (Delete)
node1 arg
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeEscapedAboveMaxFail(t *testing.T) {
	input := `no "Higher than max Unicode Scalar Value \u{10FFFF} \u{11FFFF}"
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeEscapedH1Fail(t *testing.T) {
	input := `no "Surrogates high\u{D800}"
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeEscapedH2Fail(t *testing.T) {
	input := `no "Surrogates high\u{D911}"
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeEscapedH3Fail(t *testing.T) {
	input := `no "Surrogates high\u{DABB}"
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeEscapedH4Fail(t *testing.T) {
	input := `no "Surrogates high\u{DBFF}"
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeEscapedL1Fail(t *testing.T) {
	input := `no "Surrogates low\u{DC00}"
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeEscapedL2Fail(t *testing.T) {
	input := `no "Surrogates low\u{DEAD}"
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeEscapedL3Fail(t *testing.T) {
	input := `eno "Surrogates low\u{DFFF}"
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeEscapedTooLongLead0Fail(t *testing.T) {
	input := `no "Even with leading 0s Unicode Scalar Value escapes must ≤6: \u{0012345}"
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeFsiFail(t *testing.T) {
	input := `// 0x2068
node1 ⁨arg
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeLreFail(t *testing.T) {
	input := `// 0x202A
node1 ‪arg
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeLriFail(t *testing.T) {
	input := `// 0x2066
node1⁦arg
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeLrmFail(t *testing.T) {
	input := `// 0x200E
node ‎arg
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeLroFail(t *testing.T) {
	input := `// 0x202D
node ‭arg
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodePdfFail(t *testing.T) {
	input := `// 0x202C
node ‬arg
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodePdiFail(t *testing.T) {
	input := `// 0x2069
node ⁩arg
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeRleFail(t *testing.T) {
	input := `// 0x202B
node1 ‫arg
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeRliFail(t *testing.T) {
	input := `// 0x2067
node1 ⁧arg
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeRlmFail(t *testing.T) {
	input := `// 0x200F
node ‏arg
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeRloFail(t *testing.T) {
	input := `// 0x202E
node ‮arg
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnicodeSilly(t *testing.T) {
	input := `ノード　お名前=ฅ^•ﻌ•^ฅ
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{
		Name:      "ノード",
		Arguments: []Value{},
		Properties: []Property{
			{Key: "お名前", Value: Value{Type: ValueTypeString, Value: "ฅ^•ﻌ•^ฅ"}},
		},
		Children: []Node{},
	}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_UnicodeUnder0x20Fail(t *testing.T) {
	input := `// 0x0019
node1 arg
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnterminatedEmptyNodeFail(t *testing.T) {
	input := `node {
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_UnusualBareIdCharsInQuotedId(t *testing.T) {
	input := `"foo123~!@$%^&*.:'|?+<>,` + "`" + `-_" weeee
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "foo123~!@$%^&*.:'|?+<>,`-_",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "weeee"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_UnusualCharsInBareId(t *testing.T) {
	input := `foo123~!@$%^&*.:'|?+<>,` + "`" + `-_ weeee
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "foo123~!@$%^&*.:'|?+<>,`-_",
				Arguments: []Value{
					{Type: ValueTypeString, Value: "weeee"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_VerticalTabWhitespace(t *testing.T) {
	input := "node arg\vnode2 arg2\n"

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "arg"}}, Properties: []Property{}, Children: []Node{}},
		{Name: "node2", Arguments: []Value{{Type: ValueTypeString, Value: "arg2"}}, Properties: []Property{}, Children: []Node{}},
	}}
	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_ZeroFloat(t *testing.T) {
	input := `node 0.0
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{{Name: "node", Arguments: []Value{{Type: ValueTypeNumber, Value: "0.0"}}, Properties: []Property{}, Children: []Node{}}}}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func Test_ZeroInt(t *testing.T) {
	input := `node 0
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{
		Nodes: []Node{
			{
				Name: "node",
				Arguments: []Value{
					{Type: ValueTypeNumber, Value: "0"},
				},
				Properties: []Property{},
				Children:   []Node{},
			},
		},
	}

	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_ZeroSpaceBeforeFirstArgFail(t *testing.T) {
	input := `node"string"
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_ZeroSpaceBeforePropFail(t *testing.T) {
	input := `node foo="value"bar=5
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_ZeroSpaceBeforeSecondArgFail(t *testing.T) {
	input := `node "string"1
`

	_, err := New().Parse(input)
	assert.Error(t, err)
}

func TestSpec_ZeroSpaceBeforeSlashdashArg(t *testing.T) {
	input := `node "string"/-1
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "string"}}, Properties: []Property{}, Children: []Node{}},
	}}
	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_ZeroSpaceBeforeSlashdashChildren(t *testing.T) {
	input := `node "string"/-{}
node "string" {}/-{}
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "string"}}, Properties: []Property{}, Children: []Node{}},
		{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "string"}}, Properties: []Property{}, Children: []Node{}},
	}}
	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}

func TestSpec_ZeroSpaceBeforeSlashdashProp(t *testing.T) {
	input := `node "string"/-foo=1
`

	doc, err := New().WithPreserveComments(false).Parse(input)
	want := &Document{Nodes: []Node{
		{Name: "node", Arguments: []Value{{Type: ValueTypeString, Value: "string"}}, Properties: []Property{}, Children: []Node{}},
	}}
	assert.NoError(t, err)
	assert.Equal(t, want, doc)
}
