package intermediate

import (
	"fmt"
	"io"
	"log"
	"os"
)

func OpenRead(file string) {
	defer func() {
		r := recover()
		if r != nil {
			fmt.Println("panic recover")
			log.Printf("panic: %v", r)
		}
	}()

	//open file
	fileOpen, err := os.Open(file)
	if err != nil {
		fmt.Println("Error open file:", err)
		return
	}

	//close file
	defer func() {
		if c := fileOpen.Close(); c != nil {
			log.Printf("close: %v", c)
		} else {
			fmt.Println("file closed")
		}
	}()

	fmt.Println(fileOpen.Name())

	// read file
	fileRead, err := io.ReadAll(fileOpen)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(fileRead))
}
