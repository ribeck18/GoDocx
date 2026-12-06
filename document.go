package main

import (
	"archive/zip"
	"bytes"
	"cmp"
	"fmt"
	"io"
	"slices"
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

	//sort by start point
	slices.SortFunc(nodes, func(a, b *node) int {
		return cmp.Compare(a.start, b.start)
	})
	//amount to add based on the previous start
	byteIncrease := 0

	for _, n := range nodes {
		var out bytes.Buffer
		start := n.start + byteIncrease
		openEnd := n.openEnd + byteIncrease
		endStart := n.endStart + byteIncrease
		end := n.end + byteIncrease

		openTag := d.DocContent[start:openEnd]
		closeTag := d.DocContent[endStart:end]

		out.Write(d.DocContent[:start])
		out.Write(openTag)
		out.Write([]byte(n.textContent))
		out.Write(closeTag)
		out.Write(d.DocContent[end:])

		d.DocContent = out.Bytes()
		byteIncrease += len([]byte(n.textContent))
	}
}
