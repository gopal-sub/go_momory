package main

import (
	"fmt"
	"os"
	// "os/exec"
	"time"
)

func main() {
	pid := os.Getpid()
	fmt.Println(pid)

	// cmd := exec.Command("./cmp/buildV1")
	// cmd.Stdout = os.Stdout
	// cmd.Stderr = os.Stderr
	// cmd.Env = []string{
	// }
	// err := cmd.Start()
	// if err != nil {
	// 	fmt.Println(err)
	// }


	// fmt.Println("hi there")
	// CreatePipe()
	

	time.Sleep(10*time.Minute)

}

func CreatePipe(){
	
	r, w, err := os.Pipe()
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(r)
	fmt.Println(w)
}