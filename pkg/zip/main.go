package zip

import (
	"archive/zip"
	"compress/flate"
	"github.com/timo-reymann/deterministic-zip/pkg/cli"
	"github.com/timo-reymann/deterministic-zip/pkg/features/conditions"
	"github.com/timo-reymann/deterministic-zip/pkg/output"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const extension = ".zip"

var extra = make([]byte, 0)

func createFileName(baseName string) string {
	// Check if the file already has an extension
	if filepath.Ext(baseName) != "" {
		return baseName
	}

	return baseName + extension
}

// Create new zip file with the given configuration and compression method
func Create(c *cli.Configuration, compression uint16) error {
	finalName := createFileName(c.ZipFile)

	newZipFile, err := os.OpenFile(finalName, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return err
	}
	c.ZipFile = finalName

	zipWriter := zip.NewWriter(newZipFile)
	registerCompressors(zipWriter, c.CompressionLevel)

	sort.Strings(c.SourceFiles)
	for _, srcFile := range c.SourceFiles {
		if err := appendFile(srcFile, zipWriter, compression, c.ModifiedDate(), conditions.OnFlag(c.Directories), c.JunkPaths); err != nil {
			return err
		}
	}

	return zipWriter.Close()
}

func registerCompressors(zipWriter *zip.Writer, level int) {
	zipWriter.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(w, level)
	})
}

func appendFile(srcFile string, zipWriter *zip.Writer, compression uint16, modifiedTimestamp time.Time, includeDirs bool, junkPaths bool) error {
	output.Infof("Adding %s", srcFile)

	f, err := os.Open(srcFile)

	// Ensure the open file is always closed, ignoring any errors during the close
	defer func(f *os.File) {
		if f != nil {
			_ = f.Close()
		}
	}(f)

	if err != nil {
		return err
	}

	stat, err := f.Stat()
	if err != nil {
		return err
	}

	if junkPaths && stat.IsDir() {
		return nil
	}

	if !includeDirs && stat.IsDir() {
		return nil
	}

	h, err := zip.FileInfoHeader(stat)
	if err != nil {
		return err
	}
	h.Modified = modifiedTimestamp
	h.Method = compression
	if junkPaths {
		h.Name = filepath.Base(srcFile)
	} else {
		h.Name = srcFile
	}
	h.Extra = extra

	// If dealing with a directory, we must ensure the h.Name field ends with a `/`
	if stat.IsDir() {
		if !strings.HasSuffix(h.Name, "/") {
			h.Name += "/"
		}
	}

	fw, err := zipWriter.CreateHeader(h)
	if err != nil {
		return err
	}

	if !stat.IsDir() {
		if _, err := io.Copy(fw, f); err != nil {
			return err
		}
	}
	// explicitly ignore any errors during the flush
	_ = zipWriter.Flush()

	return nil
}
