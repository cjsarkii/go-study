package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()

	wg.Add(1)
	go worker(ctx, &wg)

	wg.Wait()
	fmt.Println("프로그램 종료")
}

func worker(ctx context.Context, wg *sync.WaitGroup) {
	if wg == nil {
		return
	}

	defer wg.Done()

	if ctx == nil {
		return
	}

	cnt := 0
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("취소 신호 수신! 종료 사유: %v\n", ctx.Err())
			return
		default:
			cnt++
			fmt.Println(cnt)
			time.Sleep(150 * time.Millisecond)
		}
	}
}
