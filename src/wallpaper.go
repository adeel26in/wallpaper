package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Do wallpaper help")
		return
	}

	the_first_arg := os.Args[1]
	the_second_arg := os.Args[2]

	if os.Args[1] == "--help" || os.Args[1] == "help" || os.Args[1] == "-h" {
		fmt.Println("wallpaper is a cross-platform tool to set your wallpaper")
		fmt.Println("Usage: wallpaper --file <file path> or wallpaper --url <url>")
		return
	}

	switch the_first_arg {
	case "--file":
		file_wallpaper(the_second_arg)
	case "--url":
		url_wallpaper(the_second_arg)

	default:
		fmt.Println("Unknown:", os.Args[1])
	}
}
