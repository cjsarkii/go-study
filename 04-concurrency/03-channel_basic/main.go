package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("================================ 언버퍼 채널 ================================")
	// 채널 생성?? 어떤 느낌으로 받아들이면 될까?? map을 만든것과 같은 이치?? ==> 뭔가 머릿속에 그림이 안그려짐
	ch := make(chan int) // chan이라는 키워드 뒤에 붙는 자료형이 주고받을 수 있는 데이터의 성격을 결정하나??

	// go 키워드 붙여서 함수 실행 ==> main도 go루틴의 일부 ==> 즉, main과 독립적인 스레드가 실행된다고 생각
	go calculateDouble(21, ch)

	fmt.Println("[메인] 결과 대기 중...")

	// 서로 다른 스코프에서 동일한 곳으로 데이터를 주고 받는 느낌인가?? IPC랑 비슷한 느낌??
	// calculateDouble함수에는 반환값이 없지만 main고루틴과 calculateDouble고루틴이(서로 다른 스레드라고 생각중)
	// 동시에 도달할 수 있는 어떤 공간을 통해 데이터를 주고받는 느낌인가??
	ans := <-ch
	fmt.Printf("[메인] 수신 완료: [%d]\n", ans)
	fmt.Println()

	fmt.Println("================================ 버퍼 채널 ================================")
	runBuffered(3)

	fmt.Println()
	fmt.Println("================================ close(ch) 실습 ================================")
	numCh := make(chan int)
	go sendNumber(5, numCh)

	// 이 반복문에서 num이 받는건 뭐지?? 채널 큐에 쌓여있는 값들인가??
	for num := range numCh {
		fmt.Println("[수신]:", num)
		fmt.Println()
	}

	// if 초기화 문으로는 안되려나?? 그냥 안쓰는게 맞는거 같기도 하고??
	val, ok := <-numCh
	fmt.Printf("[닫힌 채널 확인] val: %d, ok: %v\n", val, ok)

	// defer의 역할이 정확히 뭐였지?? 그냥 이 키워드가 가지는 의미는 함수가 끝나고 return하기전에 나 먼저 실행해!! 이뜻인가??
	// 앞에서 배웠던 waitgroup의 경우 go루틴으로 작업중인 worker들을 기다려야해서(main이 죽으면 다 죽어버리니까) 마지막에 Wait이 있었던건가??
}
func calculateDouble(n int, ch chan int) {
	if ch == nil {
		return
	}

	fmt.Printf("[Go루틴] 계산 시작: [%d]\n", n)

	time.Sleep(1000 * time.Millisecond)
	result := n * 2

	fmt.Printf("[Go루틴] 계산 완료, 채널로 전송: [%d]\n", result)
	ch <- result // 화살표 기호를 바로 띄울수있는 방법은 없나??
}

func runBuffered(size int) {
	if size <= 0 {
		return
	}

	// [수정] 버퍼 크기를 3으로 하드코딩하면 size > 3일 때 데드락이 발생하므로 매개변수 size 사용
	ch := make(chan int, size)
	for idx := range size {
		ch <- 10 * (idx + 1)
		fmt.Printf("[송신] %d (len: %d, cap: %d)\n", 10*(idx+1), len(ch), cap(ch))
	}

	time.Sleep(1000 * time.Millisecond)
	for range size {
		val := <-ch
		fmt.Printf("[수신] %d (len: %d, cap: %d)\n", val, len(ch), cap(ch))
		// 터미널 로그 결과보면 수신 쪽에서 len값이 2부터 시작하네?? fmt.Printf 하기전에 값을 val에다가 꺼내서 그런가??
		// [정리] 맞음! val := <-ch로 버퍼에서 값을 먼저 꺼낸 뒤(len 3->2) fmt.Printf가 실행되기 때문
	}
}

func sendNumber(count int, ch chan int) {
	// 함수 자체가 실행되면 안될 조건이니까 맨처음에 걸러야 하지 않을까??
	// defer가 실행된다는건 함수가 실행됐다는 뜻이니까 가장 먼저 걸러야 할 조건은
	// 함수의 실행여부와 관련된 조건들일듯
	// [수정] nil 채널에 close()를 부르면 패닉이므로 ch == nil만 가장 먼저 차단
	if ch == nil {
		return
	}
	// [수정] 유효한 채널이라면 count <= 0으로 조기 return하더라도 반드시 닫아 줘야 main의 for range 데드락 방지
	defer close(ch)

	if count <= 0 {
		return
	}

	for idx := range count {
		fmt.Printf("[%d번 송신] %d\n", idx+1, 10*(idx+1))
		ch <- 10 * (idx + 1)
		time.Sleep(1000 * time.Millisecond)
	}

	// sendNumber함수 내부에서 go루틴을 쓰지않으니까 반복문 안쪽에 안둬도 되겠지??
	// 그냥 함수가 자기 할일을 다 마치고 defer로 채널 닫아주면 되는거 아닌가??
	// [정리] 반복문 안에 두지 않는 건 맞지만, defer를 함수 맨 아래에 두면 위쪽 return 경로를 보호하지 못하므로 ch != nil 확인 직후에 배치
}
