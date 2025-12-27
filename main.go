package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// ListDir lists all files (not directories) in the given directory.
func ListDir(dir string) ([]string, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var fileNames []string
	for _, file := range files {
		if !file.IsDir() {
			fileNames = append(fileNames, file.Name())
		}
	}
	return fileNames, nil
}

func MoveFile(srcPath string, dstPath string) error {
	inputFile, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("Couldn't open source file: %v", err)
	}
	defer inputFile.Close()

	outputFile, err := os.Create(dstPath)
	if err != nil {
		return fmt.Errorf("Couldn't open dest file: %v", err)
	}
	defer outputFile.Close()

	_, err = io.Copy(outputFile, inputFile)
	if err != nil {
		return fmt.Errorf("Couldn't copy to dest from source: %v", err)
	}

	inputFile.Close() // for Windows, close before trying to remove: https://stackoverflow.com/a/64943554/246801

	err = os.Remove(srcPath)
	if err != nil {
		return fmt.Errorf("Couldn't remove source file: %v", err)
	}
	return nil
}

func main() {
	args := os.Args[1:]

	argsLen := len(args)
	if argsLen == 0 {
		fmt.Println("You must specify full directory to get sorted")
		os.Exit(1)
	} else if argsLen > 1 {
		fmt.Println("Too many arguments")
		os.Exit(1)
	}

	fmt.Printf("Processing %s...\n", args[0])
	dir := args[0]
	fileNames, err := ListDir(dir)
	if err != nil {
		fmt.Printf("Error listing directory %s: %v\n", dir, err)
		os.Exit(1)
	}

	for _, name := range fileNames {
		fmt.Println(name)
		extInx := strings.LastIndex(name, ".")
		if extInx != -1 {
			ext := strings.ToLower(name[extInx+1:])
			fmt.Println(ext)

			newDir := fmt.Sprintf("%s/%s", dir, ext)
			fmt.Printf("Creating %s\n", newDir)
			err = os.MkdirAll(newDir, os.ModeDir|0755)
			if err != nil {
				fmt.Printf("Can't create directory %s: %v\n", newDir, err)
				os.Exit(1)
			}

			dstFile := fmt.Sprintf("%s/%s", newDir, name)
			srcFile := fmt.Sprintf("%s/%s", dir, name)
			fmt.Printf("Moving file %s to %s\n", srcFile, dstFile)
			err := MoveFile(srcFile, dstFile)
			if err != nil {
				fmt.Printf("Can't move file %s: %v\n", srcFile, err)
				os.Exit(1)
			}
		}
	}

}
