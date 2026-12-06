package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

type node struct {
	tagName     string
	start       int
	openEnd     int
	endStart    int
	end         int
	textContent string
	children    []*node
}

type updateNode struct {
	tagName     string
	start       int
	openEnd     int
	endStart    int
	end         int
	textContent string
}

//Peek stack[len(stack)-1]
//Pop  stack = stack[:len(stack-1)]

func parseXML(xmlContent []byte) (*node, error) {
	decoder := xml.NewDecoder(bytes.NewReader(xmlContent))
	root := &node{tagName: "ROOT"}
	stack := []*node{root}

	for {
		startPos := int(decoder.InputOffset())

		tok, err := decoder.Token()
		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, err
		}

		switch value := tok.(type) {
		case xml.StartElement:
			currentNode := &node{
				tagName: value.Name.Local,
				start:   startPos,
				openEnd: int(decoder.InputOffset()),
			}

			parent := stack[len(stack)-1]
			parent.children = append(parent.children, currentNode)
			stack = append(stack, currentNode)

		case xml.CharData:
			stack[len(stack)-1].textContent = stack[len(stack)-1].textContent + string(value)

		case xml.EndElement:
			stack[len(stack)-1].end = int(decoder.InputOffset())
			stack[len(stack)-1].endStart = startPos
			stack = stack[:len(stack)-1]

		}

	}

	return root, nil
}

func (n *node) PrintTree(depth int) {
	indent := strings.Repeat("  ", depth)
	fmt.Printf("%sName: %s | Start: %v | Open End: %v | End: %v | Text: %s\n", indent, n.tagName, n.start, n.openEnd, n.end, n.textContent)

	for _, child := range n.children {
		child.PrintTree(depth + 1)
	}
}

// recursively searches for the node with nodeName, returns as nil if node is not found
func (n *node) FindChildNode(nodeName string) *node {
	if n.tagName == nodeName {
		return n
	}

	for _, child := range n.children {
		found := child.FindChildNode(nodeName)
		if found != nil {
			return found
		}
	}

	return nil
}

func (n *node) escapeXMLTextContent() {
	var escaped bytes.Buffer
	xml.Escape(&escaped, []byte(n.textContent))
	n.textContent = escaped.String()
}

func (n *node) Modify(newNodeContent updateNode) {
	if newNodeContent.tagName != "" {
		n.tagName = newNodeContent.tagName
	}
	if newNodeContent.start != 0 {
		n.start = newNodeContent.start
	}
	if newNodeContent.openEnd != 0 {
		n.openEnd = newNodeContent.openEnd
	}
	if newNodeContent.end != 0 {
		n.end = newNodeContent.end
	}
	if newNodeContent.textContent != "" {
		n.textContent = newNodeContent.textContent
		n.escapeXMLTextContent()
	}
}

func (d *Document) updateXML(nodes []*node) {

	//Potential issue to resolve, what if they are in an order where the length of bytes gets ruined!?
	for _, n := range nodes {
		var out bytes.Buffer
		openTag := d.DocContent[n.start:n.openEnd]
		closeTag := d.DocContent[n.endStart:n.end]

		out.Write(d.DocContent[:n.start])
		out.Write(openTag)
		out.Write([]byte(n.textContent))
		out.Write(closeTag)
		out.Write(d.DocContent[n.end:])

		d.DocContent = out.Bytes()
	}
}
