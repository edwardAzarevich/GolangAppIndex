package main

import (
	"demo/bin/bins"
	"fmt"
	"time"
)

func main() {
	newBins, _ := bins.NewBin("1", false, time.Now(), "name1")
	fmt.Println(newBins)
}
