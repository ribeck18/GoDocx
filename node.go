package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

type node struct {
	TagName     string  `json:"tag_name"`
	Start       int     `json:"start"`
	OpenEnd     int     `json:"open_end"`
	EndStart    int     `json:"end_start"`
	End         int     `json:"end"`
	TextContent string  `json:"text_content"`
	Children    []*node `json:"child_nodes"`
	NodeBytes   []byte  `json:"node_bytes"`
	OpenTag     []byte
	CloseTag    []byte
	IsDirty     bool
}

type updateNode struct {
	TagName     string `json:"tag_name"`
	Start       int    `json:"start"`
	OpenEnd     int    `json:"open_end"`
	EndStart    int    `json:"end_start"`
	End         int    `json:"end"`
	TextContent string `json:"text_content"`
}

// Parse xml content into a node tree
func parseXML(xmlContent []byte) (*node, error) {
	decoder := xml.NewDecoder(bytes.NewReader(xmlContent))
	root := &node{TagName: "ROOT"}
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
				TagName: value.Name.Local,
				Start:   startPos,
				OpenEnd: int(decoder.InputOffset()),
				OpenTag: xmlContent[startPos:int(decoder.InputOffset())],
			}

			parent := stack[len(stack)-1]
			parent.Children = append(parent.Children, currentNode)
			stack = append(stack, currentNode)

		case xml.CharData:
			stack[len(stack)-1].TextContent = stack[len(stack)-1].TextContent + string(value)

		case xml.EndElement:
			end := int(decoder.InputOffset())
			start := stack[len(stack)-1].Start

			stack[len(stack)-1].End = end
			stack[len(stack)-1].EndStart = startPos
			stack[len(stack)-1].NodeBytes = xmlContent[start:end]
			stack[len(stack)-1].CloseTag = xmlContent[startPos:end]

			stack = stack[:len(stack)-1]
		}

	}

	return root, nil
}

// Print the entire node tree to the terminal
func (n *node) PrintTree(depth int) {
	indent := strings.Repeat("  ", depth)
	fmt.Printf("%sName: %s | Start: %v | Open End: %v | End: %v | Text: %s\n", indent, n.TagName, n.Start, n.OpenEnd, n.End, n.TextContent)

	for _, child := range n.Children {
		child.PrintTree(depth + 1)
	}
}

// recursively searches for the node with nodeName, returns as nil if node is not found
func (n *node) FindChildNode(nodeName string) *node {
	if n.TagName == nodeName {
		return n
	}

	for _, child := range n.Children {
		found := child.FindChildNode(nodeName)
		if found != nil {
			return found
		}
	}

	return nil
}

// performs an xml.Escape on text content of a node
func (n *node) escapeXMLTextContent() {
	var escaped bytes.Buffer
	xml.Escape(&escaped, []byte(n.TextContent))
	n.TextContent = escaped.String()
}

// Dirties a node and sets it's new text content
func (n *node) modifyText(newText string) {
	n.TextContent = newText
	n.IsDirty = true
}

// Writes the entire tree to bytes. Accounts for dirty nodes, and writes them with the new content. On an untouched tree it writes verbatim to the original. It includes unknown nodes as well.
func (n *node) WriteBytes(w *bytes.Buffer) error {
	if !n.IsDirty {
		w.Write(n.NodeBytes)
		return nil
	}

	w.Write(n.OpenTag)
	if len(n.Children) > 0 {
		for _, child := range n.Children {
			if err := child.WriteBytes(w); err != nil {
				return err
			}
		}
	} else if n.TextContent != "" {
		if err := xml.EscapeText(w, []byte(n.TextContent)); err != nil {
			return err
		}
	}

	w.Write(n.CloseTag)
	return nil
}

// Print the node bytes to the terminal
func (n *node) print() {
	fmt.Println(string(n.NodeBytes))
}

type Run struct {
	Properties []*node
	Text       *node
	RunStart   int
	RunEnd     int
	IsDirty    bool
	RunBytes   []byte
	RootNode   *node
}

// Creates a new run with IsDirty set to false
func NewRun(root *node) *Run {
	return &Run{IsDirty: false, RootNode: root}
}

// Finds all of the runs in a given node tree
func (n *node) Runs(sourceXML []byte) []*Run {
	var rNodes []*node

	var runNodes func(*node)
	runNodes = func(root *node) {
		if root.TagName == "r" {
			rNodes = append(rNodes, root)
		}

		for _, child := range root.Children {
			runNodes(child)
		}
	}
	runNodes(n)

	var runs []*Run
	for _, rNode := range rNodes {
		run := NewRun(rNode)
		run.RunStart = rNode.Start
		run.RunEnd = rNode.End

		for _, child := range rNode.Children {
			if child.TagName == "rPr" {
				for _, propNode := range child.Children {
					run.Properties = append(run.Properties, propNode)
				}
			}

			if child.TagName == "t" {
				run.Text = child
			}
			run.RunBytes = append(run.RunBytes, child.NodeBytes...)
		}
		run.RunBytes = bytes.Clone(sourceXML[rNode.Start:rNode.End])

		runs = append(runs, run)
	}

	return runs
}

//add func here to modify a run. This will use the node modify. The purpose of this will pretty much just be to set the run to dirty.
