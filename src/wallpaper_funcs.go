package main

import (
	"fmt"

	"github.com/rawnly/go-wallpaper"
)

func file_wallpaper(file_path string) {
	err := wallpaper.SetFromFile(file_path)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("DONE!")
}

func url_wallpaper(url string) {
	err := wallpaper.SetFromURL(url)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("DONE!")
}
