package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const SIZE_LIMIT = 64 << 20

type Document struct {
	FileName   string
	DocContent []byte
	NodeTree   *node
	Runs       []*Run
}

// unpacks the document into a document struct.
func (d *Document) UnpackFromFile() error {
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

func (d *Document) UpdateXML() error {
	var out bytes.Buffer
	cursor := 0

	for _, run := range d.Runs {
		if run.IsDirty {
			_, err := out.Write(d.DocContent[cursor:run.RunStart])
			if err != nil {
				return err
			}

			if err := run.RootNode.WriteBytes(&out); err != nil {
				return err
			}

			cursor = run.RunEnd
		}
	}

	_, err := out.Write(d.DocContent[cursor:])
	if err != nil {
		return err
	}

	d.DocContent = out.Bytes()

	return nil
}

func (d *Document) ReplaceOriginalFile() (*os.File, error) {
	reader, err := zip.OpenReader(d.FileName)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	tmpFile, err := os.CreateTemp(filepath.Dir(d.FileName), "docx-*.tmp")
	if err != nil {
		return nil, err
	}

	defer os.Remove(tmpFile.Name())

	tmpWriter := zip.NewWriter(tmpFile)

	for _, f := range reader.File {
		if f.Name != "word/document.xml" {
			if err := tmpWriter.Copy(f); err != nil {
				return nil, err
			}
			continue
		}

		w, err := tmpWriter.Create(f.Name)
		if err != nil {
			return nil, err
		}

		_, err = w.Write(d.DocContent)
		if err != nil {
			return nil, err
		}
	}

	if err := reader.Close(); err != nil {
		return nil, err
	}
	if err := tmpWriter.Close(); err != nil {
		return nil, err
	}
	if err := tmpFile.Close(); err != nil {
		return nil, err
	}

	os.Rename(tmpFile.Name(), d.FileName)

	return tmpFile, nil
}

// Parse the document into nodes and runs
func (d *Document) ParseDocument() error {
	root, err := parseXML(d.DocContent)
	if err != nil {
		return err
	}

	d.NodeTree = root
	d.Runs = root.Runs(d.DocContent)

	return nil
}

// Document modifcation:
// break it into nodes, and make runs. Then the modification of runs modifes nodes which are used to modify the actual document.
func (d *Document) Modify(runIndex int, newRun *Run) error {
	return nil
}
