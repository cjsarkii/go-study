package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=============================== 익명함수 ===============================")
	runWorkers(5)
	time.Sleep(300 * time.Millisecond)
}

func runWorkers(workerCount int) {
	if workerCount <= 0 {
		return
	}

	// 익명함수 인자는 어떻게 전달하지?? ==> 이것저것 테스트 해보니까 익명함수 끝에 소괄호 안에 들어가는 인자가 id인가보네
	for idx := range workerCount {
		go func(id int) {
			fmt.Printf("워커 [%d] 시작\n", id)
			time.Sleep(50 * time.Millisecond)
			fmt.Printf("워커 [%d] 완료\n", id)
		}(idx + 1)
	}
}
