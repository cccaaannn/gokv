package main

import (
	"fmt"
	"gokv"
	"time"
)

func main() {
	kv := gokv.CrateKV()
	defer kv.Destroy()

	kv.Set("fruit", "banana")
	banana, _ := kv.Get("fruit")
	fmt.Println(banana)

	car, found := kv.Get("car")
	fmt.Printf("Value:%s Found:%t\n", car, found)

	kv.Setter("number", func() (string, uint) {
		return "42", 5
	})
	number, found := kv.Get("number")
	fmt.Printf("Value:%s Found:%t\n", number, found)

	for i := 0; i < 10; i++ {
		time.Sleep(time.Second)
		number, found := kv.Get("number")
		fmt.Printf("Value:%s Found:%t\n", number, found)
	}
}
