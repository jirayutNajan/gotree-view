package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

var all = false

func printTree(depth int, dirName string, currDepth int) {
	if(depth == 0) {
		return
	}

	// fmt.Println(dirName + " <<<<< Dirname")
	files, err := os.ReadDir(dirName)
	if(err != nil) {
		fmt.Println(dirName + "is not directory")
		return
	}

	for idx, file := range files {
		if(file.Name()[0] == '.' && !all) {
			continue
		}

		if(currDepth > 0) {
			front := strings.Repeat("  ", currDepth-1)
			runes := []rune(front)
			for i := currDepth - 1; i > 0; i-- {
				runes[(i-1) * 2] = '│'
			}
			front = string(runes)
			fmt.Print(front)

			if(idx == len(files) - 1) {
				fmt.Print("└─")
			} else {
				fmt.Print("├─")
			}
		}
		if(file.Type().IsDir()) {
			fmt.Print(file.Name() + "/\n")
			printTree(depth-1, dirName + "/" + file.Name(), currDepth+1)
		} else {
			fmt.Print(file.Name() + "\n")
		}
	}
}

// └─
// ├─
// │

func main() {
	var depth int

	flag.IntVar(&depth, "depth", 20, "Depth of the tree")
	flag.IntVar(&depth, "d", 20, "Depth of the tree")
	
	flag.BoolVar(&all, "a", false, "show hidden files")

	flag.Parse()

	var dir string = "."
	args := flag.Args()
	if(len(args) > 0) {
		dir = args[0]
		if(dir[0] != '/') {
			dir = "./" + dir
		}
	}

	printTree(depth, dir, 0)
}
