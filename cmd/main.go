package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"
)

func main() {
	IsChild := os.Getenv("IsChild")
	if IsChild == "true"{
		fmt.Println("hi there I am the child")
		pid := os.Getpid()
		fmt.Println(pid)
	}else {
		pid := os.Getpid()
		fmt.Println(pid)
		CreateChild()
	}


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

func CreateChild() {
	cmd := exec.Command("./cmp/buildV1")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = []string{
		"IsChild=true",
	}
	err := cmd.Start()
	if err != nil {
		fmt.Println(err)
	}
}