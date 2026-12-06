package main

import (
	"archive/zip"
	"fmt"
	"io"
)

func main() {
	doc := &Document{
		FileName: "DocxExamples/hello_world.docx",
	}

	if err := doc.Unpack(); err != nil {
		panic(err)
	}

	tree, err := parseXML(doc.DocContent)
	if err != nil {
		panic(err)
	}

	tree.PrintTree(0)

	found := tree.FindChildNode("t")
	fmt.Printf("\nFound Text: %s", found.textContent)

	found.Modify(updateNode{textContent: "This is new!"})
	fmt.Printf("\nFound Text: %s\n", found.textContent)

	fmt.Printf("Original XML: %s\n", string(doc.DocContent))
	doc.updateXML([]*node{found})
	fmt.Println()
	fmt.Printf("Changed XML: %s\n", string(doc.DocContent))

}

//Goal: open a .docx file and then write it to a new .docx file

const SIZE_LIMIT = 64 << 20

type Document struct {
	FileName   string
	DocContent []byte
}

// unpacks the document into a document struct.
func (d *Document) Unpack() error {
	closer, err := zip.OpenReader(d.FileName)
	if err != nil {
		return err
	}
	defer closer.Close()

	for _, f := range closer.File {
		if f.Name != "word/document.xml" {
			continue
		}

		if f.CompressedSize64 > (10 << 20) {
			return fmt.Errorf("compressed document size is greater than 10mib")
		}
		if f.UncompressedSize64 > SIZE_LIMIT {
			return fmt.Errorf("uncompressed document size is greater than 64mib")
		}

		reader, err := f.Open()
		if err != nil {
			return err
		}

		content, err := io.ReadAll(reader)
		if err != nil {
			return err
		}
		d.DocContent = content

	}

	return nil
}

// Returns the main content in json format so that it can be edited later
func (d *Document) JsonContent() {

}
