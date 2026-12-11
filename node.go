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
}

type updateNode struct {
	TagName     string `json:"tag_name"`
	Start       int    `json:"start"`
	OpenEnd     int    `json:"open_end"`
	EndStart    int    `json:"end_start"`
	End         int    `json:"end"`
	TextContent string `json:"text_content"`
}

//Peek stack[len(stack)-1]
//Pop  stack = stack[:len(stack-1)]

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

			stack = stack[:len(stack)-1]
		}

	}

	return root, nil
}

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

func (n *node) escapeXMLTextContent() {
	var escaped bytes.Buffer
	xml.Escape(&escaped, []byte(n.TextContent))
	n.TextContent = escaped.String()
}

func (n *node) modify(newText string, newProp string) {
	//this needs to modify actual bytes
	if newText != "" {
	}
}

func (n *node) print() {
	fmt.Println(string(n.NodeBytes))
}

// need a func that finds specific runs so that I can see their exact format in the run.
type Run struct {
	Properties []*Property
	Text       string
	RunStart   int
	RunEnd     int
	TextStart  int
	TextEnd    int
	NodesMap   map[string]*node
	IsDirty    bool
	RunBytes   []byte
}

func NewRun() *Run {
	return &Run{IsDirty: false}
}

type Property struct {
	Type  string
	Value string
	Start int
	End   int
}

func (p *Property) FindValue() {
	//This needs to check if the property carries a value and if it does it needs to set p.Value
	//This will be common on strike throughs and font sizes and colors etc.
	//Remember to add this to n.Runs() so that it auto determines the prop value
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
		run := NewRun()
		run.RunStart = rNode.Start
		run.RunEnd = rNode.End

		nodeMap := map[string]*node{"runHead": rNode}
		for _, child := range rNode.Children {
			if child.TagName == "rPr" {
				for i, propNode := range child.Children {
					prop := &Property{
						Type:  propNode.TagName,
						Start: propNode.Start,
						End:   propNode.End,
					}
					run.Properties = append(run.Properties, prop)

					propNum := fmt.Sprintf("Prop%v", i)
					nodeMap[propNum] = child
				}
			}

			if child.TagName == "t" {
				run.Text = child.TextContent
				run.TextStart = child.Start
				run.TextEnd = child.End

				nodeMap["text"] = child
			}
			run.RunBytes = append(run.RunBytes, child.NodeBytes...)
		}
		run.RunBytes = bytes.Clone(sourceXML[rNode.Start:rNode.End])

		runs = append(runs, run)
	}

	return runs
}

func (r *Run) editText(newText string) error {
	txtNode := r.NodesMap["text"]
	if txtNode == nil {
		return fmt.Errorf("no text node found in run")
	}

	r.Text = newText

	return nil
}

// func (r *Run) AddProp(p *Property) {
//
// }

// func (r *Run) RemoveProp(p *Property) {
// 	for i, prop := range r.Properties {
// 		if prop.Type == p.Type {
// 			r.Properties = slices.Delete(r.Properties, i, i+1)
// 		}
// 	}
// }
