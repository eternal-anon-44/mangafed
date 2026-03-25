package ipfs

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	shell "github.com/ipfs/go-ipfs-api"
)

var Sh *shell.Shell

// InitIPFS connects to the local Kubo RPC API
func InitIPFS() {
	ipfsURL := os.Getenv("IPFS_URL")
	if ipfsURL == "" {
		ipfsURL = "localhost:5001"
	}
	
	Sh = shell.NewShell(ipfsURL)
	if !Sh.IsUp() {
		log.Fatal("CRITICAL: Local IPFS node is not running or unreachable at " + ipfsURL)
	}
	log.Println("Successfully connected to IPFS node.")
}

// UploadMangaChapter extracts a zip/cbz archive and uploads the resulting directory to IPFS.
// It returns the root CID (Hash) of the directory.
func UploadMangaChapter(archivePath string) (string, error) {
	// 1. Create a temporary directory on the server
	tempDir, err := os.MkdirTemp("", "manga_chapter_*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir) // Guarantee cleanup so we don't nuke our server's hard drive

	// 2. Open the uploaded zip/cbz
	archive, err := zip.OpenReader(archivePath)
	if err != nil {
		return "", fmt.Errorf("failed to open archive: %w", err)
	}
	defer archive.Close()

	// 3. Extract images securely
	for _, f := range archive.File {
		// Skip directories and prevent zip-slip vulnerabilities (e.g., ../../../etc/passwd)
		if f.FileInfo().IsDir() || strings.Contains(f.Name, "..") {
			continue
		}

		// Flatten the directory structure so all images sit at the root of the temp folder
		extractedFilePath := filepath.Join(tempDir, filepath.Base(f.Name))
		
		dstFile, err := os.OpenFile(extractedFilePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return "", fmt.Errorf("failed to open destination file: %w", err)
		}

		srcFile, err := f.Open()
		if err != nil {
			dstFile.Close()
			return "", fmt.Errorf("failed to read from archive: %w", err)
		}

		_, err = io.Copy(dstFile, srcFile)
		dstFile.Close()
		srcFile.Close()
		if err != nil {
			return "", fmt.Errorf("failed to extract file: %w", err)
		}
	}

	// 4. Upload the whole directory to IPFS
	// AddDir automatically pins the files to our local node so they stay seeded
	cid, err := Sh.AddDir(tempDir)
	if err != nil {
		return "", fmt.Errorf("failed to add directory to IPFS: %w", err)
	}

	return cid, nil
}