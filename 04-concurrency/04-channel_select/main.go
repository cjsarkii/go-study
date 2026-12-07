package main

import (
	"errors"
	"fmt"
	"time"
)

func main() {
	// 이렇게 개설하는건 양방향으로 개설한것과 같은 의미??
	// [정리] 맞음! 생성은 양방향으로 하고, 함수 매개변수 타입으로 권한(송신/수신 전용)을 제한함
	ch := make(chan int)

	fmt.Println("=============================== 단방향 채널 실습 ===============================")
	go writer(ch, 10)
	if result, err := reader(ch); err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("채널에 들어온 수의 총합:", result)
	}

	val, ok := <-ch
	fmt.Printf("[닫힌 채널 확인] val: %d, ok: %v\n", val, ok)
	fmt.Println()

	fmt.Println("=============================== select 여러 채널 실습 ===============================")
	// 서로 다른 2개의 채널 개설
	chA := make(chan string)
	chB := make(chan string)

	// 어떻게 작업시간을 따로 떨어뜨려주지..?? 이런식으로 하면 되나?
	// [수정] time.Duration은 호출부에서 단위를 함께 넘기는 것이 정석 (예: 150 * time.Millisecond)
	go sendMsg(chA, "Hello Go lang", 150*time.Millisecond)
	go sendMsg(chB, "different channel msg", 50*time.Millisecond)

	// [수정] breakCnt 대신 for range 2로 간결하게 2회 수신
	for range 2 {
		select {
		case msgA := <-chA:
			fmt.Println("A수신:", msgA)
		case msgB := <-chB:
			fmt.Println("B수신:", msgB)
		}
	}

	fmt.Println("=============================== time.After(데드락 방지) 실습 ===============================")
	printTimeoutTest("성공 케이스", 100*time.Millisecond, 300*time.Millisecond)
	printTimeoutTest("실패 케이스", 500*time.Millisecond, 200*time.Millisecond)
}

// out자체가 채널은 채널인데 송신만 가능한 채널인거로 이해하면 되는건가??
// [정리] 맞음! 이 함수 안에서는 송신(out <-)과 close(out)만 컴파일러가 허용함
func writer(out chan<- int, number int) {
	if out == nil {
		return
	}

	defer close(out)

	if number <= 0 {
		return
	}

	// 여기까지 함수가 진행됐다면 인자값에서 조기리턴되는 상황은 없는 경우
	for idx := range number {
		// 채널로 값 전송(1부터 number까지)
		out <- idx + 1
	}

	fmt.Printf("1 ~ %d까지 채널로 전송 완료\n", number)
}

func reader(in <-chan int) (int, error) {
	if in == nil {
		// [수정] nil 채널은 '닫힌 채널'이 아니라 '초기화되지 않은 채널'이므로 메시지 교정
		return 0, errors.New("유효하지 않은(nil) 채널입니다")
	}

	var result int
	for val := range in {
		result += val
	}

	return result, nil
}

// 송신 측
func sendMsg(targetCh chan<- string, msg string, workTime time.Duration) {
	if targetCh == nil {
		return
	}

	// defer close(targetCh)

	if msg == "" {
		return
	}

	// [수정] workTime이 이미 단위를 포함한 time.Duration이므로 그대로 전달
	time.Sleep(workTime)
	// 오잉?? 문자열은 값전송을 어떻게 해줘야 하지?? 그냥 이렇게 하면 되나??
	// [정리] 맞음! string의 16B 헤더(ptr+len)가 값 복사되어 전달되며, 불변 타입이라 고루틴 간 공유가 안전함
	targetCh <- msg
	fmt.Println("문자열 전송 완료", msg)
}

func printTimeoutTest(label string, workTime, timeout time.Duration) {
	result, err := runWithTimeout(workTime, timeout)
	if err != nil {
		fmt.Printf("[%s] 실패: %v\n", label, err)
		return
	}
	fmt.Printf("[%s] 성공: %s\n", label, result)
}

func runWithTimeout(workTime, timeout time.Duration) (string, error) {
	if workTime <= 0 || timeout <= 0 {
		return "", errors.New("시간변수는 0보다 커야합니다")
	}

	ch := make(chan string, 1)
	go doWork(ch, workTime)

	// 근데 좀 이해가 안되는부분이 time.After ==> 수신전용 채널을 돌려준다고 하지 않았나??
	// (msg := <-ch) ==> 이거는 runWithTimeout에서 개설한 채널로부터 저장된 값을 받아오는거 아니야??
	// 그런데 (<-time.After(timeout)) 이거는 무슨 의미인거지?? 채널에다가 채널을 집어넣는 행위인건가?? 근데 자료형이 string인데??
	// 맨처음 내 방식이 잘못된건 main에서 채널을 열어서 문자열을 집어넣어놓고 정작 값을꺼내오는 행위가 없어서 데드락 걸린거 OK
	// 너가 생각한 정답코드를 내가 한번 작성해봤는데 우선 채널을 이 함수에서 만들긴 했단말이지?? 1칸 짜리, 문자열전용으로
	// 그래서 go doWork함수를 실행하게 되고 아래에서 select문으로 먼저도착하는 결과를 받으면 종료하는 식으로 함수를 짰단말이야??
	// 그런데 이때 2가지 이해가 잘 안되는부분이 있어. time.After가 먼저 오게되면 열려있는 채널은 닫지도않고 그냥 나가는 상황인데
	// 그러면 누수인거 아닌가?? 이거를 나중에 GC가 돌면서 정리해주는건가?? 라는 부분하고 select문이 정확히 case로 받을수 있는게
	// 뭐가있는거지?? 지금 msg같은경우는 구체적인 '값'을 받은거고 time.After같은 경우는 '수신전용 채널'을 받은거 아닌가??
	// select라는 키워드는 채널과 관련된 비교에서만 사용할수있는거야?? 그래서 채널과 관계된 값이라던가 채널 자체라던가를 case로
	// 비교가 가능하게끔 설계가 되어있는거야??
	select {
	case msg := <-ch:
		return msg, nil
	case <-time.After(timeout):
		return "", errors.New("작업 제한 시간 초과")
	}
}

func doWork(out chan<- string, workTime time.Duration) {
	if out == nil {
		return
	}

	time.Sleep(workTime)
	out <- fmt.Sprintf("작업 완료 (%v 소요)", workTime)
}
