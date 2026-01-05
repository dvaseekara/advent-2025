package day7

import (
	"adventutils"
	"errors"
	"fmt"
)

func Solve(fileName string) (int, error) {
	fmt.Println("Solving Day 7 Problem")
	filePath := fmt.Sprintf("../day7/%s.txt", fileName)
	reads, err := adventutils.ReadFileLines(filePath)

	if err != nil {
		return -1, err
	}

	solution := algorithmLogic(reads)

	if solution == -1 {
		return -1, errors.New("no solution found")
	}

	return solution, nil
}

func algorithmLogic(reads []string) int {
	var root *treeNode
	for i, line := range reads {
		for i, val := range line {
			if val == 'S' {
				root = createNode(reads, 0, i)
			}
		}
		fmt.Println(i, line)
	}

	return evaluateTree(root)
}

func createNode(reads []string, row, col int) *treeNode {
	var node treeNode
	if row == len(reads)-1 {
		node.isLeaf = true
		return &node
	} else {
		node.isLeaf = false
	}

	if reads[row+1][col] == '^' {
		node.rightchild = createNode(reads, row+1, col+1)
		node.leftchild = createNode(reads, row+1, col-1)
	} else {
		node.child = createNode(reads, row+1, col)
	}

	return &node
}

type treeNode struct {
	index      int
	row        int
	leftchild  *treeNode
	rightchild *treeNode
	child      *treeNode
	isLeaf     bool
}

func evaluateTree(root *treeNode) int {
	val := 0
	if root.isLeaf {
		val = 0
	} else {
		if root.child != nil {
			val = evaluateTree(root.child)
		}

		if root.leftchild != nil && root.rightchild != nil {
			val = evaluateTree(root.leftchild) + evaluateTree(root.rightchild) + 1
		}
	}
	return val
}
