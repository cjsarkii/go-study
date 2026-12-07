package main

import (
	"fmt"
	"sync"
)

type SafeCounter struct {
	mu    sync.Mutex
	count int
}

func main() {
	const (
		routineCount = 100
		repeatCount  = 1000
	)
	count := 0
	var wg sync.WaitGroup

	fmt.Println("===================================== Mutex 없는 경우 =====================================")
	for range routineCount {
		wg.Add(1)
		go addUnsafe(&count, repeatCount, &wg)
	}

	wg.Wait()
	fmt.Printf("[잠금 없는 경우] 기댓값: %d, 실제 결과: %d\n", routineCount*repeatCount, count)

	fmt.Println()
	fmt.Println("===================================== Mutex 있는 경우 =====================================")
	count = 0
	var mu sync.Mutex

	for range routineCount {
		wg.Add(1)
		go addSafe(&count, repeatCount, &wg, &mu)
	}

	wg.Wait()
	fmt.Printf("[잠금 있는 경우] 기댓값: %d, 실제 결과: %d\n", routineCount*repeatCount, count)

	fmt.Println()
	fmt.Println("===================================== 구조체에 담아서 활용하는 경우 =====================================")
	// 선언하는 순간 모두 사용할 수 있는 상태로 세팅?? - C와 다른점(C는 쓰레기값 들어가있음)
	var sc SafeCounter

	for range routineCount {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sc.Add(repeatCount)
		}()
	}

	wg.Wait()
	fmt.Println("결과:", sc.Value())
}

func addUnsafe(count *int, times int, w *sync.WaitGroup) {
	if w == nil {
		return
	}
	defer w.Done()

	if count == nil || times <= 0 {
		return
	}

	for range times {
		*count++
	}
}

func addSafe(count *int, times int, w *sync.WaitGroup, mu *sync.Mutex) {
	// [수정] w가 정상이고 mu만 nil일 때 w.Done() 없이 return하면 데드락이므로 w == nil만 먼저 차단
	if w == nil {
		return
	}
	defer w.Done()

	// [수정] defer w.Done() 등록 이후에 mu == nil까지 함께 검사
	if mu == nil || count == nil || times <= 0 {
		return
	}

	// 내가 C에서 pthread파트 공부하면서 경쟁상태에 대해 이해하는거 설명해볼게
	// main에서 선언한 go루틴의 개수만큼 대기중 ==> 먼저 온 순서대로 실행 ==> mutex기능이 없을때는 go루틴의 개수만큼 count에 접근
	// ==> 서로 +1씩 연산을 실행하지만 완료된 시점에서 하는게 아니기때문에 +2가 되어야 하더라도 연산되기 이전 값을 가져다가 +1을 하게되어
	// 결과적으로 중복된 결과가 덮어씌워지는 상황 발생 가능 ==> count == 1일때 2개의 go루틴이 접근하면 1을가져가서 2로 만들고 덮어씌우는데
	// (아주 미세한 차이로 서로가 count == 1일때 들고가면 연산이 끝난상태의 count를 들고간게 아니기때문에 이런 현상 발생)
	// 하지만 이때 mutex를 걸어주면 먼저 온 go루틴이 자물쇠를 잠그고 자신의 할일을 먼저 다함 ==> count가 정해진 횟수만큼 반복된 결과가 덮어씌워짐
	// 다음 대기중인 go루틴이 해당행위 반복 ==> 결과적으로 겹치는 일 없이 진행 완료됨.
	// 반복문 안쪽에 mutex를 걸면 반복문이 실행될때마다 자물쇠를 잠그고 푸는 행위를 계속 진행 ==> CPU부담 ==> 최초 반복문 진입 전에 잠금
	// ==> 모든 연산이 끝나고 풀고 나감
	// [정리] 원리와 락 범위 판단 모두 정확! 함수 끝까지 락을 쥐는 경우 중간 return/패닉에 대비해 defer mu.Unlock()이 Go 관용구 (LIFO로 Unlock -> Done 순 실행)
	mu.Lock()
	defer mu.Unlock()

	for range times {
		*count++
	}
}

// 결국 이 함수에서도 구조체 안에서 값을 꺼낸다음 방어적인 코드를 작성해줘야하나??
// 왜냐하면 main에서 선언하고 누군가 의도적으로 멤버변수를 수정한뒤 함수를 호출할수도 있잖아
func (sc *SafeCounter) Add(n int) {
	if sc == nil {
		return
	}

	if n <= 0 {
		return
	}

	// sc구조체 내부에 Mutex도 조건 검사를 해줘야 하나??..
	sc.mu.Lock()
	defer sc.mu.Unlock()

	// 이미 main에서 선언된 구조체의 주소를 물고있으니까 그 구조체가 가지고있는 멤버변수를 연산하는 행위겠지?
	sc.count += n
}

func (sc *SafeCounter) Value() int {
	if sc == nil {
		return 0
	}

	sc.mu.Lock()
	// 이렇게 예약을 해줘도 return하고나면 자물쇠를 풀겠지?? 만약 작업량이 많다면 필요한 구간에 딱 해도 된다는 취지로 아까 설명한건가??
	defer sc.mu.Unlock()

	// 만약 딱 필요한 구간에만 자물쇠를 잠구고 푸는 행위를 한다면 코드가 아래처럼 바뀌는건가??
	// sc.mu.Lock()
	// val := sc.count
	// sc.mu.Unlock()
	// return val

	// val := sc.count
	// return val

	// return 표현식(sc.count 읽기)이 락 안에서 먼저 평가된 뒤 defer Unlock()이 실행됨
	return sc.count
}
