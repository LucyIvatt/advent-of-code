package helpers

import "fmt"

type GraphList struct {
	Nodes map[string][]string
}

func CreateGraphList() *GraphList {
	return &GraphList{
		Nodes: make(map[string][]string),
	}
}

func (g *GraphList) AddNode(node string) {
	if _, exists := g.Nodes[node]; !exists {
		g.Nodes[node] = []string{}
	}
}

func (g *GraphList) AddEdge(from string, to string, directional bool) {
	g.AddNode(from)
	g.AddNode(to)

	g.Nodes[from] = append(g.Nodes[from], to)

	if !directional {
		g.Nodes[to] = append(g.Nodes[to], from)
	}
}

func (g *GraphList) Print() {
	fmt.Println("Adjacency List:")

	for node, neighbours := range g.Nodes {
		fmt.Printf("%s -> ", node)

		for i, neighbour := range neighbours {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Print(neighbour)
		}

		fmt.Println()
	}
}
