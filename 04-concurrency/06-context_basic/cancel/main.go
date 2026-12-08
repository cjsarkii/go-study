package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// go루틴 실행 직전엔 반드시!! wg.Add(1) 대기 등록할 것!!
	wg.Add(1)
	go worker(ctx, &wg)

	time.Sleep(1000 * time.Millisecond)
	cancel()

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
			fmt.Println("취소 신호 수신! 종료합니다")
			return
		default:
			cnt++
			fmt.Println(cnt)
			time.Sleep(100 * time.Millisecond)
		}
	}
}
