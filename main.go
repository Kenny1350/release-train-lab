package main

import "fmt"

// version is set at build time: -ldflags "-X main.version=v0.1.0"
var version = "dev"

func versionString() string {
	return "release-train-lab " + version
}

func main() {
	fmt.Println(versionString())
}
