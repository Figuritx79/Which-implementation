package main

import (
	"fmt"
	"os"

	// Work with the path ready path variables
	"path/filepath"
)

func main() {

	arguments := os.Args

	if len(arguments) == 1 {
		fmt.Println("Please provide an argument!")
		return
	}
	file := arguments[1]
	path := os.Getenv("PATH")

	// Do this is the same as SplitList, but with SplitList go know how to split the path, depending on the OS
	// pathSplit := strings.Split(path, ":")

	pathSplit := filepath.SplitList(path)
	for _, directory := range pathSplit {

		fullPath := filepath.Join(directory, file)

		// Does it exist?
		fileInfo, err := os.Stat(fullPath)

		if err != nil {
			continue
		}

		mode := fileInfo.Mode()

		// The regular file depends on the os and the permissions. To know if it is a regular file we check the permissions
		fmt.Println(mode)

		// Is it a regular file?
		if !mode.IsRegular() {
			continue
		}
		if mode&0111 != 0 {
			fmt.Println(fullPath)
			return
		}

	}
}
