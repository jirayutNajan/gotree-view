package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/pflag"
	"github.com/jirayutNajan/gotree-view/color"
)

var all = false
var ignores = make(map[string]bool)

func printTree(depth int, dirName string, currDepth int, alone []bool) {
	if(depth == 0) {
		return
	}

	// fmt.Println(dirName + " <<<<< Dirname")
	entries, err := os.ReadDir(dirName)
	if(err != nil) {
		fmt.Println(dirName + "is not directory")
		return
	}

	// sorting entries; directory first
	sort.Slice(entries, func(i, j int) bool {
		if(entries[i].IsDir() && !entries[j].IsDir()) {
			return entries[i].IsDir()
		}

		return entries[i].Name() < entries[j].Name()
	})

	for idx, entry := range entries {
		if((entry.Name()[0] == '.' && !all) || ignores[entry.Name()]) {
			continue
		}

		if(currDepth > 0) {
			front := strings.Repeat("  ", currDepth-1)
			runes := []rune(front)
			for i := currDepth - 1; i > 0; i-- {
				if(!alone[i]) {
					runes[(i-1) * 2] = '│'
				}
			}

			front = string(runes)
			fmt.Print(front)

			if(idx == len(entries) - 1) {
				fmt.Print("└─")
				alone[currDepth] = true
			} else {
				fmt.Print("├─")
			}
		}
		if(entry.Type().IsDir()) {
			fmt.Print(color.Color["dir"] + entry.Name() + "/" + color.Color["reset"] + "\n")
			printTree(depth-1, dirName + "/" + entry.Name(), currDepth+1, alone)
		} else {
			fileName := entry.Name()
			splits := strings.Split(fileName, ".")
			extension := splits[len(splits) - 1]

			fmt.Print(color.Color[strings.ToLower(extension)] + fileName + color.Color["reset"] + "\n")
		}
		alone[currDepth] = false
	}
}


func main() {
	var depth int
	var ignore string

	pflag.IntVar(&depth, "depth", 10, "Depth of the tree")
	pflag.IntVar(&depth, "d", 10, "Depth of the tree")
	pflag.BoolVar(&all, "a", false, "show hidden files")
	pflag.StringVar(&ignore, "ignore", "", "ignore file or directory file1,dir2,...")

	pflag.Parse()

	if(ignore != "") {
		for entry := range strings.SplitSeq(ignore, ",") {
			ignores[entry] = true
		}
	}

	dir := "."
	args := pflag.Args()
	if(len(args) > 0) {
		dir = args[0]
		if(dir[0] != '/') {
			dir = "./" + dir
		}
	}


	printTree(depth, dir, 0, make([]bool, depth))
}
