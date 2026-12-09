package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

func findDistanceOfFurthestNode(graph *helpers.GraphList, startNode string) int {
	nodes := []string{startNode}
	visited := make(map[string]bool)

	visited[startNode] = true
	dist := 0

	for len(nodes) > 0 {
		newNodes := []string{}
		for _, node := range nodes {
			for _, connectedNode := range graph.Nodes[node] {
				_, exists := visited[connectedNode]

				if !exists {
					newNodes = append(newNodes, connectedNode)
					visited[connectedNode] = true
				}
			}
		}

		if (len(newNodes)) > 0 {
			dist++
		}

		nodes = newNodes
	}
	return dist

}

func partOne(file helpers.InputFile) string {
	input := helpers.SplitInputOnNewline(file.Filename())

	// after creating graph, we can square root the node count to get the h/w

	graph := helpers.CreateGraphList()

	for _, line := range input {
		stringSlice := strings.Split(line, "-")

		from := stringSlice[0]

		for _, to := range strings.Split(stringSlice[1], ",") {
			graph.AddEdge(from, to, false)
		}
	}
	// graph.Print()

	nodeIds := helpers.GetKeysOfMap(graph.Nodes)

	targetFurthestDistance := int((math.Sqrt(float64(len(nodeIds)))) - 1)
	fmt.Println("targetFurthestDistance", targetFurthestDistance)

	for _, node := range nodeIds {
		fmt.Println("node:", node, "dist", findDistanceOfFurthestNode(graph, node))
		if findDistanceOfFurthestNode(graph, node) == targetFurthestDistance {
			return node
		}

	}
	panic("didn't find target node")
}

func partTwo(file helpers.InputFile) int {
	//	input := helpers.SplitInputByNewline(file.Filename())

	return 0
}

func main() {
	helpers.RunDay(
		"Day 06: obscured_airfield",
		partOne,
		partTwo,
		[]helpers.InputFile{helpers.Example, helpers.Input},
	)
}
