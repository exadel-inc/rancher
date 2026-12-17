// Command kdmimages prints the images of the k3s and RKE2 releases that a KDM data.json offers to a Rancher version.
package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"

	img "github.com/rancher/rancher/pkg/image"
	ext "github.com/rancher/rancher/pkg/image/external"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("Usage: go run ./pkg/image/kdmimages DATA_JSON RANCHER_VERSION")
	}
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatalf("could not read %s: %v", os.Args[1], err)
	}
	data, err := img.KDMFromData(b)
	if err != nil {
		log.Fatalf("could not load KDM data: %v", err)
	}
	rancherVersion := strings.TrimPrefix(os.Args[2], "v")

	var images []string
	for _, src := range []struct {
		data   map[string]interface{}
		source ext.Source
		osType img.OSType
	}{
		{data.K3S, ext.K3S, img.Linux},
		{data.RKE2, ext.RKE2, img.Linux},
		{data.RKE2, ext.RKE2, img.Windows},
	} {
		found, err := ext.GetExternalImages(rancherVersion, src.data, src.source, nil, src.osType)
		if err != nil {
			log.Fatal(err)
		}
		images = append(images, found...)
	}
	slices.Sort(images)
	for _, image := range slices.Compact(images) {
		fmt.Println(image)
	}
}
