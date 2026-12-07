package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("================== 시작 ==================")
	go printCount("고루틴A", 5)

	fmt.Println()
	printCount("메인", 3)
	fmt.Println("================== 메인종료 ==================")
}

func printCount(name string, count int) {
	if count <= 0 {
		return
	}

	for idx := range count {
		fmt.Printf("이름: [%s], %d\n", name, idx+1)
		time.Sleep(100 * time.Millisecond)
	}
}
