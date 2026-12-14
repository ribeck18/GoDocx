package main

import (
	"fmt"
)

func main() {
	tree, err := setup()
	if err != nil {
		panic(err)
	}

	tree.Children[0].print()

	// checkRuns("DocxExamples/golang_paragraph.docx")
}

func checkRuns(path string) {
	doc := &Document{
		FileName: path,
	}
	fmt.Println("doc made")

	if err := doc.UnpackFromFile(); err != nil {
		panic(err)
	}
	fmt.Println("file unpacked")

	tree, err := parseXML(doc.DocContent)
	if err != nil {
		panic(err)
	}
	fmt.Println("xml parsed")

	runs := tree.Runs(doc.DocContent)
	fmt.Println("runs made")
	if len(runs) <= 0 {
		fmt.Printf("runs made is 0 or less")
	}

	for i, run := range runs {
		fmt.Printf("Run %v:\n", i)
		for _, prop := range run.Properties {
			fmt.Printf("  Property: %s\n", prop.TagName)
		}
		fmt.Printf("  Text: %s\n", run.Text)
	}
}

func setup() (*node, error) {
	myDoc := &Document{FileName: "DocxExamples/golang_paragraph.docx"}
	if err := myDoc.UnpackFromFile(); err != nil {
		return nil, err
	}

	tree, err := parseXML(myDoc.DocContent)
	if err != nil {
		return nil, err
	}

	return tree, nil
}
