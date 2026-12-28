package service

import (
	"os"
)

type FileEntry struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type FileSystemService struct {
}

func NewFileSystemService() *FileSystemService {
	return &FileSystemService{}
}

func (f *FileSystemService) ListFiles(path string) ([]FileEntry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	files := make([]FileEntry, 0, len(entries))
	for _, v := range entries {
		filetype := "file"
		if v.IsDir() {
			filetype = "directory"
		}
		files = append(files, FileEntry{Name: v.Name(), Type: filetype})
	}
	return files, nil
}

func (f *FileSystemService) ReadFile(path string) (string, error) {
	content, err := os.ReadFile(path)
	return string(content), err
}
