package main

import (
	"fmt"
	"test/utils"
)

func main_image() {
	root := "html/images"

	fmt.Println("Starting maximum compression to WebP...")
	err := utils.ProcessDirectoryMaxCompression(root)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Println("Batch optimization to WebP complete.")
	}
}
