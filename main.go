package main

import (
	"bufio"
	"crypto/md5"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Print("Directory is not specified\n")
		return
	}
	root := os.Args[1]

	fmt.Print("Enter file format:\n")
	reader := bufio.NewReader(os.Stdin)
	formatInput, _ := reader.ReadString('\n')
	formatInput = strings.TrimSpace(formatInput)
	formatInput = strings.ToLower(formatInput)

	var sortOption string
	for {
		fmt.Print("Size sorting options:\n")
		fmt.Print("1. Descending\n")
		fmt.Print("2. Ascending\n\n")
		fmt.Print("Enter a sorting option:\n")

		line, _ := reader.ReadString('\n')
		sortOption = strings.TrimSpace(line)
		if sortOption == "1" || sortOption == "2" {
			break
		}
		fmt.Print("\nWrong option\n\n")
	}

	fileGroups := make(map[int64][]string)

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			// Skip unreadable entries but continue traversal
			return nil
		}
		if info.IsDir() {
			return nil
		}

		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(info.Name()), "."))
		if formatInput == "" || ext == formatInput {
			fileGroups[info.Size()] = append(fileGroups[info.Size()], path)
		}
		return nil
	})
	if err != nil {
		fmt.Println("Error walking the path:", err)
		return
	}

	var sizes []int64
	for size, paths := range fileGroups {
		if len(paths) > 1 {
			sizes = append(sizes, size)
		}
	}

	if len(sizes) == 0 {
		return
	}

	if sortOption == "1" {
		sort.Slice(sizes, func(i, j int) bool { return sizes[i] > sizes[j] })
	} else {
		sort.Slice(sizes, func(i, j int) bool { return sizes[i] < sizes[j] })
	}

	for _, size := range sizes {
		paths := fileGroups[size]
		sort.Strings(paths)

		fmt.Printf("\n%d bytes\n", size)
		for _, p := range paths {
			fmt.Println(p)
		}
	}

	var dupAnswer string
	for {
		fmt.Print("\nCheck for duplicates?\n")
		line, _ := reader.ReadString('\n')
		dupAnswer = strings.TrimSpace(strings.ToLower(line))
		if dupAnswer == "yes" || dupAnswer == "no" {
			break
		}
		fmt.Print("Wrong option\n")
	}

	if dupAnswer == "no" {
		return
	}

	// Duplicates stage: same size ordering as above; do not sort hash subgroups.
	counter := 1
	for _, size := range sizes {
		paths := fileGroups[size]
		if len(paths) < 2 {
			continue
		}

		// hash -> []fullpaths (within this size only)
		hashGroups := make(map[string][]string)
		for _, p := range paths {
			h, err := fileHashMD5(p)
			if err != nil {
				// Skip unreadable files
				continue
			}
			hashGroups[h] = append(hashGroups[h], p)
		}

		// Check if this size has any duplicate hashes
		hasDup := false
		for _, list := range hashGroups {
			if len(list) > 1 {
				hasDup = true
				break
			}
		}
		if !hasDup {
			continue
		}

		fmt.Printf("\n%d bytes\n", size)
		// You don't have to sort hash subgroups; iterate as-is.
		for h, list := range hashGroups {
			if len(list) < 2 {
				continue
			}
			fmt.Printf("Hash: %s\n", h)
			for _, p := range list {
				fmt.Printf("%d. %s\n", counter, p)
				counter++
			}
		}
	}
}

func fileHashMD5(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
