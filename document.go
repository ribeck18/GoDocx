package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
)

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
