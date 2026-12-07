package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("=============================== WaitGroup ===============================")
	var wg sync.WaitGroup

	workerCount := 5
	for idx := range workerCount {
		// 메서드를 정의해주지 않아도 기본적으로 wg.Add()가 있구나??
		// [정리] sync.WaitGroup은 표준 라이브러리 구조체이며 Add/Done/Wait 메서드가 미리 구현되어 있음
		wg.Add(1)
		go func(id int) {
			// defer의 역할도 제대로 좀 알아야 할 거 같아. 키워드라고 불러야하나??
			defer wg.Done()
			fmt.Printf("워커 [%d] 시작\n", id)
			// time.Sleep을 쓰지 않고 대기걸기 ==> 어떻게 하는지 모르겠음.. time.Wait은 메서드 정의를 해줘야 하나??
			// [수정] 워커 내부의 작업 시간 시뮬레이션은 time.Sleep(t)를 그대로 사용 (time.Wait는 없음)

			t := time.Duration(id*50) * time.Millisecond
			time.Sleep(t)
			// 이 의미가 자신이 부여받은 id*50만큼 자고 일어나란 뜻인데 그러면 각 워커들은 순차적으로 종료되는 흐름인가??
			// 시작은 무작위로 하더라도 거의 동시에 시작한다고 하면 종료 시간은 순차적으로 들어오게 하는 행위??

			fmt.Printf("워커 [%d] 종료\n", id)
		}(idx + 1)
	}

	// [수정] main()에서 time.Sleep 대신 wg.Wait()로 모든 워커 종료를 정확히 대기
	wg.Wait()
	fmt.Println("=== 모든 워커 완료 ===")

	// 전체적인 흐름이 반복문 들어와서 워커를 하나씩 추가 ==> 이게 wg.Add(1)역할인거 같고 ==> 그러면 OS가 전체 스레드 수를 기억하는느낌??
	// 익명함수로 들어와서 최초에 만나는 wg.Done()은 아무런 행위도 안하지 않을까?? 아직 익명함수가 실행된적이 없는 상태잖아.
	// 기본적으로 비동기작업 느낌인거 같은데(각 스레드가 독립적으로 자기 할일을 하는 모습인거잖아) 언제 들어올지 모르니까 wg.Done()이 기다리는 느낌??
	// 그래서 반복문이 종료되고 ==> 즉 익명함수가 자신의 루틴을 다 실행하고 나서 wg.Done()이 현재 작업중인 스레드들이 다 돌아오면 그때 wg.Wait()한테
	// 알려주는 느낌인가??
	fmt.Println()
	fmt.Println("================================== runWorker ==================================")
	for idx := range workerCount {
		wg.Add(1)
		go runWorker(idx+1, &wg)
		// [수정] main()에 defer wg.Done()을 두면 wg.Wait()에서 막혀 실행될 수 없으므로 제거
	}

	wg.Wait()
	fmt.Println("=== runWorker 종료 ===")
}

// [수정] 원본 카운터를 공유하기 위해 반드시 포인터(*sync.WaitGroup)로 전달
func runWorker(id int, wg *sync.WaitGroup) {
	if wg == nil {
		return
	}

	// 여기서 wg.Done()을 하면 안되는건가??
	// [정리] 맞음! 작업을 마치고 return하는 runWorker 안에서 defer wg.Done()을 호출해야 함 (nil 검사 뒤에 배치)
	defer wg.Done()
	fmt.Printf("워커 [%d] 시작\n", id)
	t := time.Duration(id*50) * time.Millisecond
	time.Sleep(t)
	fmt.Printf("워커 [%d] 종료\n", id)
}
