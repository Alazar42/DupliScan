package command

import "fmt"

const Version = "0.1.0"

func ShowVersion() {
	fmt.Printf("DupliScan %s\n", Version)
}
