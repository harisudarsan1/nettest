package main

import (
	"context"
	"fmt"

	// "github.com/docker/docker/api/types"
	"strconv"

	"github.com/docker/docker/api/types/network"
	dockerClient "github.com/docker/docker/client"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
)

const MTU = 1500

type NetworkClient struct {
	dockclient *dockerClient.Client
}

func NewNetworkClient() (NetworkClient, error) {

	cli, err := dockerClient.NewClientWithOpts(dockerClient.FromEnv, dockerClient.WithAPIVersionNegotiation())
	if err != nil {
		return NetworkClient{}, err
	}
	nc := NetworkClient{}
	nc.dockclient = cli
	return nc, nil
}

// CreateDockerBridgeNetwork creates a bridge network
func (nc *NetworkClient) CreateExternalNetwork(name string) (string, error) {

	options := network.CreateOptions{
		Driver:     "bridge",
		Attachable: true,
		IPAM: &network.IPAM{
			Driver: "default",
		},

		Options: map[string]string{
			"com.docker.network.bridge.enable_ip_masquerade": "true",
			"com.docker.network.driver.mtu":                  strconv.Itoa(MTU),
		},
	}
	cr, err := nc.dockclient.NetworkCreate(context.Background(), name, options)
	if err != nil {
		return "", err
	}
	return cr.ID, nil

}

// Get Network returns a network of type docker.Inspect
func (nc *NetworkClient) GetNetwork(ctx context.Context, netID string) (network.Inspect, error) {

	ins, err := nc.dockclient.NetworkInspect(ctx, netID, network.InspectOptions{})
	if err != nil {
		return network.Inspect{}, err
	}
	return ins, nil
}

// Remove Network returns a network of type docker.Inspect
func (nc *NetworkClient) RemoveNetwork(ctx context.Context, netID string) error {
	err := nc.dockclient.NetworkRemove(ctx, netID)
	if err != nil {
		return err
	}
	return nil
}

func (nc *NetworkClient) ConnectNetwork(networkID, containerID string) error {

	return nc.dockclient.NetworkConnect(context.Background(), networkID, containerID, nil)
}

func (nc *NetworkClient) DisConnectNetwork(networkID, containerID string) error {

	return nc.dockclient.NetworkDisconnect(context.Background(), networkID, containerID, false)
}

func (nc *NetworkClient) GetKindContainers(clustername string) ([]container.Summary, error) {

	var labelCluster = "io.x-k8s.kind.cluster"

	// labels := []string{labelCluster + "=" + clustername}
	// kindfilters := map[string][]string{"label": labels}
	args := filters.NewArgs()
	args.Add("label", fmt.Sprintf("%s=%s", labelCluster, clustername))
	return nc.dockclient.ContainerList(context.Background(), container.ListOptions{
		All:     true,
		Filters: args,
	})

}
