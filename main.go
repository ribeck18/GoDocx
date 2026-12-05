package godocx

import (
	"archive/zip"
	"fmt"
	"io"
)

func main() {

}

//Goal: open a .docx file and then write it to a new .docx file

const SIZE_LIMIT = 64 << 20

type Document struct {
	FileName   string
	DocContent []byte
}

// unpacks the document into a document struct.
func (d *Document) Unpack(filePath string) error {
	closer, err := zip.OpenReader(filePath)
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
