package services

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/c4milo/unpackit"
)

// ArchiveTarName is the name of tar that will be saved on the disk
// If user uploads xx.tar.gz, yy.tar.gz or any.tar.gz
// it will be saved as archive.tar.gz
const ArchiveTarName = "archive.tar.gz"

//ForwardSlashReplace is to replace / with : for branchname
// Note  : is an illegal characters for branch name
// so a branch name will never have a : in it
// replacing it allows to create a dir for branch
const ForwardSlashReplace = "_fs_"

// UploadService is the service for Uploading coverage assets from user
type UploadService struct {
}

// NewUploadService creates a new UploadService
func NewUploadService() *UploadService {
	return &UploadService{}
}

// safePathComponent allows only characters that cannot alter the path structure.
var safePathComponent = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// buildArchiveDir validates the user supplied components and returns the
// destination dir, guaranteed to be strictly inside assetsDir.
func buildArchiveDir(assetsDir, orgName, repoName, branchName string) (string, error) {
	if assetsDir == "" {
		return "", fmt.Errorf("assets dir is not configured")
	}
	// replace / with ForwardSlashReplace so that dirs are created correctly
	branchName = strings.Replace(branchName, "/", ForwardSlashReplace, -1)

	for _, c := range []string{orgName, repoName, branchName} {
		if c == "." || c == ".." || !safePathComponent.MatchString(c) {
			return "", fmt.Errorf("invalid path component: %q", c)
		}
	}

	dstDir := assetsDir + orgName + "/" + repoName + "/" + branchName

	// defense in depth: ensure the resolved path stays inside assetsDir
	absRoot, err := filepath.Abs(assetsDir)
	if err != nil {
		return "", err
	}
	absDst, err := filepath.Abs(dstDir)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absRoot, absDst)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes assets dir")
	}
	return dstDir, nil
}

// RemoveArchiveDirs
func (s *UploadService) RemoveArchiveDirs(assetsDir, orgName, repoName, branchName string) error {
	dstDir, err := buildArchiveDir(assetsDir, orgName, repoName, branchName)
	if err != nil {
		log.Print("Error: ", err)
		return err
	}

	// remove dir
	err = os.RemoveAll(dstDir)
	if err != nil {
		log.Print("Error: ", err)
		return err
	}
	return nil
}

// MakeArchiveDirs
func (s *UploadService) MakeArchiveDirs(assetsDir, orgName, repoName, branchName string) (string, error) {
	dstDir, err := buildArchiveDir(assetsDir, orgName, repoName, branchName)
	if err != nil {
		log.Print("Error: ", err)
		return "", err
	}

	log.Println("dstDir: ", dstDir)

	// remove dir
	err = os.RemoveAll(dstDir)
	if err != nil {
		log.Print("Error: ", err)
		return "", err
	}

	// make dir if not exists
	err = os.MkdirAll(dstDir, os.ModeDir|os.ModePerm)
	if err != nil {
		log.Print("Error: ", err)
		return "", err
	}
	return dstDir, nil
}

func (s *UploadService) SaveToAssets(tarFile *multipart.FileHeader, dstDir string) (string, error) {
	// Source
	src, err := tarFile.Open()
	if err != nil {
		log.Print("ERROR: ", err.Error())
		return "", err
	}
	defer src.Close()

	// make dir if not exists
	err = os.MkdirAll(dstDir, os.ModeDir|os.ModePerm)
	if err != nil {
		log.Print("Error: ", err)
		return "", err
	}
	dstPath := dstDir + "/" + ArchiveTarName

	//#nosec G304
	dst, err := os.Create(dstPath)
	if err != nil {
		log.Print("ERROR: ", err.Error())
		return "", err
	}
	wt := bufio.NewWriter(dst)

	// Copy tar to the destination
	// override if exists
	if _, err = io.Copy(dst, src); err != nil {
		log.Print("ERROR: ", err.Error())
		return "", err
	}
	err = wt.Flush()
	if err != nil {
		log.Print("ERROR: ", err.Error())
		return "", err
	}
	log.Print("INFO: File saved to: ", dstPath)
	return dstPath, nil
}

func (s *UploadService) ExtractTarGz(srcTar string) (string, error) {
	//#nosec G304
	file, err := os.Open(srcTar)
	if err != nil {
		log.Print("ERROR: ", err.Error())
		return "", err
	}
	log.Println("srcTar: ", srcTar)
	//replace ".tar.gz" with "" in a string
	// to get the name of the folder
	// where the tar.gz file will be extracted to
	// e.g. if srcTar is "a.tar.gz"
	// then extractToFolder will be "a"
	extractToFolder := strings.Replace(srcTar, ".tar.gz", "", -1)
	_, err = unpackit.Unpack(file, extractToFolder)
	if err != nil {
		log.Print("ERROR: ", err.Error())
		return "", err
	}

	return extractToFolder, nil
}
