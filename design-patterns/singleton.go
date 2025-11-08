package main

import (
	"fmt"
	"sync"
)

var mutex = &sync.Mutex{}

type config struct{}

var counter = 1

var configInstance *config

func getConfigInstance() *config {
	if configInstance == nil {
		mutex.Lock()
		defer mutex.Unlock()
		if configInstance == nil {
			fmt.Printf("Creating config instance %d\n", counter)
			configInstance = &config{}
			counter++
		} else {
			fmt.Printf("Config instance already created-1 %d\n", counter)
		}
	} else {
		fmt.Printf("Config instance already created-2 %d\n", counter)
	}
	return configInstance
}

func RunSingletonDemo() {
	for i := 0; i < 10; i++ {
		go getConfigInstance()
	}
	fmt.Scanln()
}
