package main

import (
	"bufio"
	"crypto/md5"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type fileInfo struct {
	path string
	size int64
}

func main() {
	if len(os.Args) < 2 {
		fmt.Print("Directory is not specified\n")
		return
	}
	root := os.Args[1]

	fmt.Print("Enter file format:\n")
	reader := bufio.NewReader(os.Stdin)
	formatInput, ok := readLine(reader)
	if !ok {
		return
	}
	formatInput = strings.ToLower(formatInput)

	var sortOption string
	for {
		fmt.Print("Size sorting options:\n")
		fmt.Print("1. Descending\n")
		fmt.Print("2. Ascending\n\n")
		fmt.Print("Enter a sorting option:\n")

		line, ok := readLine(reader)
		if !ok {
			return
		}
		sortOption = line
		if sortOption == "1" || sortOption == "2" {
			break
		}
		fmt.Print("\nWrong option\n\n")
	}

	fileGroups := make(map[int64][]string)

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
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
		line, ok := readLine(reader)
		if !ok {
			return
		}
		dupAnswer = strings.ToLower(line)
		if dupAnswer == "yes" || dupAnswer == "no" {
			break
		}
		fmt.Print("Wrong option\n")
	}

	if dupAnswer == "no" {
		return
	}

	// Duplicates stage
	fileIndex := make(map[int]fileInfo)
	counter := 1
	for _, size := range sizes {
		paths := fileGroups[size]
		if len(paths) < 2 {
			continue
		}

		hashGroups := make(map[string][]string)
		for _, p := range paths {
			h, err := fileHashMD5(p)
			if err != nil {
				continue
			}
			hashGroups[h] = append(hashGroups[h], p)
		}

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
		for h, list := range hashGroups {
			if len(list) < 2 {
				continue
			}
			fmt.Printf("Hash: %s\n", h)
			for _, p := range list {
				fmt.Printf("%d. %s\n", counter, p)
				fileIndex[counter] = fileInfo{path: p, size: size}
				counter++
			}
		}
	}

	// Files of equal size can still differ in content, so the index may be
	// empty here. Asking which numbers to delete would then have no valid
	// answer at all.
	if len(fileIndex) == 0 {
		return
	}

	// Deletion stage
	var delAnswer string
	for {
		fmt.Print("\nDelete files?\n")
		line, ok := readLine(reader)
		if !ok {
			return
		}
		delAnswer = strings.ToLower(line)
		if delAnswer == "yes" || delAnswer == "no" {
			break
		}
		fmt.Print("Wrong option\n")
	}
	if delAnswer == "no" {
		return
	}

	var totalFreed int64
	for {
		fmt.Print("\nEnter file numbers to delete:\n")
		line, ok := readLine(reader)
		if !ok {
			return
		}
		if line == "" {
			fmt.Print("Wrong format\n")
			continue
		}
		parts := strings.Fields(line)
		valid := true
		var nums []int
		for _, p := range parts {
			n, err := strconv.Atoi(p)
			if err != nil {
				valid = false
				break
			}
			if _, ok := fileIndex[n]; !ok {
				valid = false
				break
			}
			nums = append(nums, n)
		}
		if !valid {
			fmt.Print("Wrong format\n")
			continue
		}
		for _, n := range nums {
			info := fileIndex[n]
			err := os.Remove(info.path)
			if err == nil {
				totalFreed += info.size
			}
		}
		break
	}

	fmt.Printf("Total freed up space: %d bytes\n", totalFreed)
}

// readLine reads one line from the reader and trims it. It reports false once
// the input is exhausted, so a prompt loop stops instead of spinning on an
// endless run of empty strings.
func readLine(reader *bufio.Reader) (string, bool) {
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		return "", false
	}
	return strings.TrimSpace(line), true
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
