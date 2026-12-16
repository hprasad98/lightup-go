package main

import (
	"fmt"
	"log"
)

func main() {
	fmt.Println("Delete Datasource Utilities")
	fmt.Println("============================")
	fmt.Println()
	fmt.Println("This folder contains multiple standalone utilities.")
	fmt.Println("Run them individually with:")
	fmt.Println()
	fmt.Println("  go run list_sources.go.txt          - List all datasources")
	fmt.Println("  go run check_dependencies.go.txt    - Check dependencies")
	fmt.Println("  go run detailed_check.go.txt        - View tables/schemas")
	fmt.Println("  go run delete_by_id.go.txt          - Delete by ID")
	fmt.Println("  go run delete_with_instructions.go.txt - Delete with help")
	fmt.Println()
	log.Fatal("Please run the specific utility you need")
}
