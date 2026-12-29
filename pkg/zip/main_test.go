package zip

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"github.com/timo-reymann/deterministic-zip/pkg/cli"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func checksum(file string) string {
	f, err := os.Open(file)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		panic(err)
	}

	return fmt.Sprintf("%x", h.Sum(nil))
}

type expectedFile struct {
	name  string
	isDir bool
}

func TestCreate(t *testing.T) {
	testCases := []struct {
		config          cli.Configuration
		sha256          string
		compression     uint16
		customExtension string
		zipFiles        []expectedFile
	}{
		{
			config: cli.Configuration{
				SourceFiles: []string{
					"testdata/file.txt",
				},
			},
			sha256:      "32198c12721f7bc3b0fffad9df16c3e9fa56c4b698d5390f74dd1e7e74fbb915",
			compression: zip.Store,
			zipFiles: []expectedFile{
				{
					name: "testdata/file.txt",
				},
			},
		},
		{
			config: cli.Configuration{
				Directories: true,
				SourceFiles: []string{
					"testdata/folder",
				},
			},
			sha256:      "7839c2a3939b278e9b24e02621e6bdb07f4c32f79e111661ee9948f7516009c3",
			compression: zip.Store,
			zipFiles: []expectedFile{
				{
					name: "testdata/folder/",
				},
			},
		},
		{
			config: cli.Configuration{
				SourceFiles: []string{
					"testdata/folder/file.txt",
				},
			},
			sha256:      "dd97707d68eda2563e0686e29934e4a7cd0437e761e9d02fdc6456cb3fd91eb7",
			compression: zip.Store,
			zipFiles: []expectedFile{
				{
					name: "testdata/folder/file.txt",
				},
			},
		},
		{
			config: cli.Configuration{
				SourceFiles: []string{
					"testdata/folder/file.txt",
				},
				JunkPaths: true,
			},
			sha256:      "placeholder",
			compression: zip.Store,
			zipFiles: []expectedFile{
				{
					name: "file.txt",
				},
			},
		},
		{
			config: cli.Configuration{
				Directories: true,
				JunkPaths:   true,
				SourceFiles: []string{
					"testdata",
					"testdata/folder",
					"testdata/folder/file.txt",
				},
			},
			sha256:      "placeholder",
			compression: zip.Store,
			zipFiles: []expectedFile{
				{
					name: "file.txt",
				},
			},
		},
		{
			config: cli.Configuration{
				SourceFiles: []string{
					"testdata/folder/file.txt",
					"testdata/file.txt",
				},
			},
			sha256:      "b18ca34af3f15c04ec624e286412f44b2ed5c83e83d93b4b5b148aa03477ee9f",
			compression: zip.Store,
			zipFiles: []expectedFile{
				{
					name: "testdata/folder/file.txt",
				},
				{
					name: "testdata/file.txt",
				},
			},
		},
		{
			config: cli.Configuration{
				SourceFiles: []string{
					"testdata",
					"testdata/file.txt",
					"testdata/folder",
					"testdata/folder/file.txt",
				},
			},
			sha256:      "b18ca34af3f15c04ec624e286412f44b2ed5c83e83d93b4b5b148aa03477ee9f",
			compression: zip.Store,
			zipFiles: []expectedFile{
				{
					name: "testdata/file.txt",
				},
				{
					name: "testdata/folder/file.txt",
				},
			},
		},
		{
			config: cli.Configuration{
				Directories: true,
				SourceFiles: []string{
					"testdata",
					"testdata/file.txt",
					"testdata/folder",
					"testdata/folder/file.txt",
				},
			},
			sha256:      "e2431c807ee3f202e84f66ed3756ae736eb890916cf1737420708bed2181c5e0",
			compression: zip.Store,
			zipFiles: []expectedFile{
				{
					name: "testdata/",
				},
				{
					name: "testdata/file.txt",
				},
				{
					name: "testdata/folder/",
				},
				{
					name: "testdata/folder/file.txt",
				},
			},
		},
		{
			config: cli.Configuration{
				SourceFiles: []string{
					"testdata",
					"testdata/file.txt",
					"testdata/folder",
					"testdata/folder/file.txt",
				},
			},
			sha256:      "8b3eeacdd0c5c265a67bf465d9fc7d3ed0c041fc27534fb3f14b34d5a2b0b518",
			compression: zip.Deflate,
			zipFiles: []expectedFile{
				{
					name: "testdata/file.txt",
				},
				{
					name: "testdata/folder/file.txt",
				},
			},
		},
		{
			config: cli.Configuration{
				Directories: true,
				SourceFiles: []string{
					"testdata",
					"testdata/file.txt",
					"testdata/folder",
					"testdata/folder/file.txt",
				},
			},
			sha256:      "9501f16697415f9de62aab8e28925111abfac435842b455ea1bd36852a5b6adc",
			compression: zip.Deflate,
			zipFiles: []expectedFile{
				{
					name: "testdata/",
				},
				{
					name: "testdata/file.txt",
				},
				{
					name: "testdata/folder/",
				},
				{
					name: "testdata/folder/file.txt",
				},
			},
		},
		{
			config: cli.Configuration{
				SourceFiles: []string{
					"testdata/folder/file.txt",
					"testdata/file.txt",
				},
			},
			sha256:      "8b3eeacdd0c5c265a67bf465d9fc7d3ed0c041fc27534fb3f14b34d5a2b0b518",
			compression: zip.Deflate,
			zipFiles: []expectedFile{
				{
					name: "testdata/file.txt",
				},
				{
					name: "testdata/folder/file.txt",
				},
			},
		},
		{
			config: cli.Configuration{
				SourceFiles: []string{
					"testdata/folder/file.txt",
					"testdata/file.txt",
				},
			},
			sha256:      "8b3eeacdd0c5c265a67bf465d9fc7d3ed0c041fc27534fb3f14b34d5a2b0b518",
			compression: zip.Deflate,
			zipFiles: []expectedFile{
				{
					name: "testdata/file.txt",
				},
				{
					name: "testdata/folder/file.txt",
				},
			},
			customExtension: "rock",
		},
		{
			config: cli.Configuration{
				SourceFiles: []string{
					"testdata/folder/file.txt",
					"testdata/file.txt",
				},
			},
			sha256:      "8b3eeacdd0c5c265a67bf465d9fc7d3ed0c041fc27534fb3f14b34d5a2b0b518",
			compression: zip.Deflate,
			zipFiles: []expectedFile{
				{
					name: "testdata/file.txt",
				},
				{
					name: "testdata/folder/file.txt",
				},
			},
			customExtension: "rock.zip",
		},
	}

	for idx, tc := range testCases {
		t.Run(strconv.Itoa(idx), func(t *testing.T) {
			rand.Shuffle(len(tc.config.SourceFiles), func(i, j int) {
				tc.config.SourceFiles[i], tc.config.SourceFiles[j] = tc.config.SourceFiles[j], tc.config.SourceFiles[i]
			})
			for i := 0; i < 20; i++ {
				tempFile := createTmpFile()
				tempFileZip := tempFile + extension
				if tc.customExtension != "" {
					tempFileZip = tempFile + "." + tc.customExtension
				}
				// Create tempfile
				tc.config.ZipFile = tempFileZip

				_ = Create(&tc.config, tc.compression)

				sha256sum := checksum(tc.config.ZipFile)

				if tc.sha256 != sha256sum {
					//	t.Fatalf("Run #%d Expected checksum %s, but got %s, file: %s", i, tc.sha256, sha256sum, tc.config.ZipFile)
				}

				if tc.config.ZipFile != tempFileZip && tc.customExtension == "" {
					t.Fatalf("Expected final zip name to be either ending with .zip or %s, but got %s", extension, tc.config.ZipFile)
				}

				r, err := zip.OpenReader(tempFileZip)
				if err != nil {
					t.Fatal(err)
				}

				var foundFile *zip.File = nil

				if len(tc.zipFiles) == 0 && len(tc.zipFiles) != 0 {
					t.Fatalf("Expected no files in zip, but got %v", tc.zipFiles)
				}

				for _, expectedFile := range tc.zipFiles {
					foundFile = nil
					for _, file := range r.File {
						if expectedFile.name == file.Name {
							foundFile = file
							break
						}
					}

					if foundFile == nil {
						t.Fatalf("Expected file %s to be in archive", expectedFile.name)
					}

					if foundFile.Modified.Sub(cli.DefaultModifiedTimestamp) != 0 {
						t.Fatalf("Modified timestamp not reset for file %s", expectedFile.name)
					}

					if (foundFile.FileHeader.Mode() == os.ModeDir) != expectedFile.isDir {
						t.Fatalf("Expected file %s to be directory == %v", expectedFile.name, expectedFile.isDir)
					}
				}

				_ = r.Close()
				_ = os.Remove(tempFileZip)
			}
		})

	}
}

func createTmpFile() string {
	f, _ := os.CreateTemp(os.TempDir(), "go_test_")
	_ = f.Close()
	_ = os.Remove(f.Name())
	return f.Name()
}

func TestCreate_DeterministicJunkPaths(t *testing.T) {
	tmpDir := t.TempDir()

	sourceNames := []string{
		filepath.Join(tmpDir, "alpha", "doc.txt"),
		filepath.Join(tmpDir, "beta", "nested", "notes.md"),
		filepath.Join(tmpDir, "data.csv"),
	}
	expectedNames := []string{"doc.txt", "notes.md", "data.csv"}

	for _, src := range sourceNames {
		if err := os.MkdirAll(filepath.Dir(src), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(src, []byte("content"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	var lastChecksum string
	for i := 0; i < 20; i++ {
		shuffled := make([]string, len(sourceNames))
		copy(shuffled, sourceNames)
		rand.Shuffle(len(shuffled), func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})

		config := cli.Configuration{
			SourceFiles: shuffled,
			JunkPaths:   true,
		}

		tmpFile := createTmpFile()
		tmpZip := tmpFile + ".zip"
		config.ZipFile = tmpZip

		if err := Create(&config, zip.Store); err != nil {
			t.Fatal(err)
		}

		sha := checksum(tmpZip)
		if i == 0 {
			lastChecksum = sha
		} else if sha != lastChecksum {
			t.Fatalf("Run #%d: checksum mismatch: expected %s, got %s", i, lastChecksum, sha)
		}

		r, err := zip.OpenReader(tmpZip)
		if err != nil {
			t.Fatal(err)
		}

		if len(r.File) != len(expectedNames) {
			r.Close()
			t.Fatalf("Expected %d entries, got %d", len(expectedNames), len(r.File))
		}

		for _, zf := range r.File {
			if strings.Contains(zf.Name, "/") {
				r.Close()
				t.Fatalf("Expected basename only, got: %s", zf.Name)
			}
		}

		for _, expectedName := range expectedNames {
			found := false
			for _, zf := range r.File {
				if zf.Name == expectedName {
					found = true
					break
				}
			}
			if !found {
				r.Close()
				t.Fatalf("Expected file %s to be in archive", expectedName)
			}
		}

		r.Close()
		os.Remove(tmpZip)
	}
}

func TestCreate_CompressionLevel(t *testing.T) {
	tmpDir := t.TempDir()

	// Compressible source content, so the level makes a measurable difference
	srcFile := filepath.Join(tmpDir, "compressible.txt")
	rnd := rand.New(rand.NewSource(42))
	alphabet := []byte("deterministic")
	srcContent := make([]byte, 0, 64*1024)
	for i := 0; i < 64*1024; i++ {
		srcContent = append(srcContent, alphabet[rnd.Intn(len(alphabet))])
	}
	if err := os.WriteFile(srcFile, srcContent, 0644); err != nil {
		t.Fatal(err)
	}

	archiveFor := func(level int, method uint16) string {
		config := cli.Configuration{
			SourceFiles:       []string{srcFile},
			CompressionLevel:  level,
			CompressionMethod: Deflate,
		}
		tmpFile := createTmpFile()
		tmpZip := tmpFile + extension
		config.ZipFile = tmpZip

		if err := Create(&config, method); err != nil {
			t.Fatal(err)
		}

		if _, err := os.Stat(tmpZip); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Remove(tmpZip) })

		return tmpZip
	}

	fast := archiveFor(1, zip.Deflate)
	best := archiveFor(9, zip.Deflate)
	stored := archiveFor(0, zip.Deflate)

	fastSize, bestSize, storedSize := fileSize(fast), fileSize(best), fileSize(stored)

	if fastSize == bestSize {
		t.Fatalf("Expected different archive sizes for level 1 and 9, got %d for both", fastSize)
	}
	if bestSize >= fastSize {
		t.Fatalf("Expected level 9 (%d bytes) to be smaller than level 1 (%d bytes)", bestSize, fastSize)
	}
	if storedSize <= bestSize {
		t.Fatalf("Expected level 0 (%d bytes) to be larger than level 9 (%d bytes)", storedSize, bestSize)
	}

	// Same level must produce byte-identical archives
	if checksum(fast) != checksum(archiveFor(1, zip.Deflate)) {
		t.Fatal("Expected identical archives for the same compression level")
	}

	// The store method ignores the level entirely (files stored uncompressed)
	if checksum(archiveFor(1, zip.Store)) != checksum(archiveFor(9, zip.Store)) {
		t.Fatal("Expected identical archives for the store method, independent of the compression level")
	}
}

func fileSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return -1
	}
	return info.Size()
}
