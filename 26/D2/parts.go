package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

var distMap = map[string]int{
	"ro": 1, "ry": 2, "rg": 3, "rb": 4, "rv": 5, "rr": 6,
	"oy": 1, "og": 2, "ob": 3, "ov": 4, "or": 5, "oo": 6,
	"yg": 1, "yb": 2, "yv": 3, "yr": 4, "yo": 5, "yy": 6,
	"gb": 1, "gv": 2, "gr": 3, "go": 4, "gy": 5, "gg": 6,
	"bv": 1, "br": 2, "bo": 3, "by": 4, "bg": 5, "bb": 6,
	"vr": 1, "vo": 2, "vy": 3, "vg": 4, "vb": 5, "vv": 6,
}

// INFO: roygbv
// This is the sequence of colors which wraps around

func Part1(filename string) {
	content, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal("Could not read file: ", err)
	}
	fmt.Print(string(content))
	lastChar := "r"
	distance := 0

	for _, r := range "vrvbvg" {
		combi := lastChar + string(r)

		distance += distMap[combi]
		lastChar = string(r)
	}

	fmt.Println(distance)
}

func Part2(filename string) {
	content, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal("Could not read file: ", err)
	}
	fmt.Print(string(content))

	colors := map[string]int{}

	for _, r := range strings.TrimSpace(string(content)) {
		colors[string(r)]++
	}

	lastChar := "r"
	distance := 0

	for len(colors) != 0 {
		var char string
		longestDist := -1
		for k := range colors {
			distKey := lastChar + k
			longestDist = max(longestDist, distMap[distKey])
			if longestDist == distMap[distKey] {
				char = k
			}
		}
		fmt.Println(char, longestDist)

		lastChar = char
		distance += longestDist

		colors[char]--
		if colors[char] == 0 {
			delete(colors, char)
		}
	}

	fmt.Println(distance)
}
