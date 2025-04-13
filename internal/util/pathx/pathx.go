package pathx

import (
	"errors"
	"io"
	"os"
)

func Exists(filename string) (os.FileInfo, bool) {
	fi, err := os.Stat(filename)
	if errors.Is(err, os.ErrNotExist) {
		return fi, false
	}
	return fi, true
}

func IsDirEmpty(name string) (bool, error) {
	f, err := os.Open(name)
	if err != nil {
		return false, err
	}
	defer f.Close()

	_, err = f.Readdirnames(1) // Or f.Readdir(1)
	if err == io.EOF {
		return true, nil
	}
	return false, err // Either not empty or error, suits both cases
}
