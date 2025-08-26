package main

import "fmt"

// dockernetwork "github.com/docker/docker/api/types/network"

func main() {
	client, err := NewNetworkClient()
	if err != nil {
		panic(err)
	}
	list, err := client.GetKindContainers("kube-ovn")
	if err != nil {
		panic(err)
	}
	for _, l := range list {
		fmt.Println(l.ID)
	}
}
