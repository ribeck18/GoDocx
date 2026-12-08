package main

import (
	"fmt"
)

func main() {
	// doc := &Document{
	// 	FileName: "DocxExamples/hello_world.docx",
	// }
	//
	// if err := doc.UnpackFromFile(); err != nil {
	// 	panic(err)
	// }
	//
	// tree, err := ParseXML(doc.DocContent)
	// if err != nil {
	// 	panic(err)
	// }
	//
	// tree.PrintTree(0)
	//
	// found := tree.FindChildNode("t")
	// fmt.Printf("\nFound Text: %s", found.TextContent)
	//
	// found.Modify(updateNode{TextContent: "This is new!"})
	// fmt.Printf("\nFound Text: %s\n", found.TextContent)
	//
	// fmt.Printf("Original XML: %s\n", string(doc.DocContent))
	// doc.UpdateXML([]*node{found})
	// fmt.Println()
	// fmt.Printf("Changed XML: %s\n", string(doc.DocContent))
	//
	// //gohper document
	// fmt.Printf("Tests on gopher document")
	//
	// doc2 := &Document{
	// 	FileName: "DocxExamples/golang_paragraph.docx",
	// }
	//
	// if err := doc2.UnpackFromFile(); err != nil {
	// 	panic(err)
	// }
	//
	// tree2, err := ParseXML(doc2.DocContent)
	// if err != nil {
	// 	panic(err)
	// }
	//
	// tree2.PrintTree(0)
	//
	// //Replace hello world file
	// _, err = doc.ReplaceOriginalFile()
	// if err != nil {
	// 	panic(err)
	// }
	//
	// fmt.Println()
	// fmt.Println()
	// fmt.Println()

	checkRuns("DocxExamples/golang_paragraph.docx")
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

	tree, err := ParseXML(doc.DocContent)
	if err != nil {
		panic(err)
	}
	fmt.Println("xml parsed")

	runs := tree.Runs()
	fmt.Println("runs made")
	if len(runs) <= 0 {
		fmt.Printf("runs made is 0 or less")
	}

	for i, run := range runs {
		fmt.Printf("Run %v:\n", i)
		for _, prop := range run.Properties {
			fmt.Printf("  Property: %s\n", prop.Type)
		}
		fmt.Printf("  Text: %s\n", run.Text)
	}
}
