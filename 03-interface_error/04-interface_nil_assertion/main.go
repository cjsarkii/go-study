package main

import (
	"errors"
	"fmt"
	"math"
)

type Point struct {
	X, Y int
}

type PointError struct {
	Reason string
}

func main() {
	fmt.Println("========================================= Step 1 =========================================")
	items := []any{42, "hello", "", Point{X: 3, Y: 7}, &Point{X: 1, Y: 2}, nil}

	for i, item := range items {
		fmt.Printf("index[%d] ==> ", i)
		if r, err := FormatValue(item); err != nil {
			fmt.Println("실패:", err)
		} else {
			fmt.Println(r)
		}
	}

	fmt.Println("========================================= Step 2 =========================================")
	var nilPtr *Point
	items = append(items, math.Pi, true, nilPtr)
	for i, item := range items {
		fmt.Printf("index[%d] ==> ", i)
		if r, err := FormatValue2(item); err != nil {
			fmt.Println("실패:", err)
		} else {
			fmt.Println(r)
		}
	}

	fmt.Println()

	// 결국 Step 3에서 확인하고자 하는건 any형으로 돌려주는(?) 방식에서 -any형으로 돌려준다는 표현이 맞는지 모르겠어-
	// type과 data가 어떤 상태인지에 따라 서로 다른 결과가 나올 수 있다는걸 확인하기 위함인가?? 둘다 nil을 반환하지만
	// 포인터 형식으로 선언하고 돌려주게 되면 any형으로 돌려줄때(?) nil검사에서 안 걸러지는 상황 때문??
	// [정리] 정확함! 여기서는 any가 아니라 error 인터페이스로 반환하는 것이고, any·error를 포함한 모든 16B 인터페이스가
	//        동일하게 {앞 8B(타입/tab), 뒤 8B(data)} 둘 다 0x0일 때만 == nil이 true가 됨.
	fmt.Println("========================================= Step 3 =========================================")
	pa := Point{X: 1, Y: 2}   // [수정] 함수 내부 지역 변수는 소문자 카멜 케이스(camelCase) 사용
	pb := Point{X: -1, Y: 5}  // [수정]
	points := []Point{pa, pb} // [수정]

	// return err한 경우 ==> 의도한 건 0번 인덱스(정상 Point)가 else구문으로 빠져서 출력되는건데 실제론 err != nil이 작동
	fmt.Println("--- ValidatePointBad (typed nil 함정) ---")
	for idx, item := range points {
		err := ValidatePointBad(item)                                                                       // [수정] 공통 정보(err != nil, %T, %v)를 한눈에 비교하기 위해 먼저 대입
		fmt.Printf("index[%d] ===> err != nil: [%t], type: [%T], value: [%v]\n", idx, err != nil, err, err) // [수정] %t에는 bool(err != nil), %T에는 err 전달
		if err != nil {
			fmt.Println("   -> err.Error() 호출 결과:", err.Error())
		}
	}
	fmt.Println()

	// return nil한 경우 ==> 의도한 대로 err == nil로 돼서 else구문 작동
	fmt.Println("--- ValidatePointGood (리터럴 return nil) ---")
	for idx, item := range points {
		err := ValidatePointGood(item)                                                                      // [수정]
		fmt.Printf("index[%d] ===> err != nil: [%t], type: [%T], value: [%v]\n", idx, err != nil, err, err) // [수정]
		if err != nil {
			fmt.Println("   -> err.Error() 호출 결과:", err.Error())
		}
	}

}

func FormatValue(v any) (string, error) {
	// 그니까 지금 v가 16B인데 여기는 _type, _data의 주소들이 들어갈 공간들이 있기때문에 그렇다는거고
	// if v == nil의 행위가 사실은 Go내부적으로 _type == nil && _data == nil 검사를 한다는 거지??
	if v == nil {
		return "", errors.New("빈 인터페이스 입니다")
	}

	// Go언어에서 사용하는 관용표현 ==> 타입 단언의 경우 각 자료형에 맞는 이니셜을 쓴다!!(int -> n, string -> s 등)
	// 정수인 경우
	if n, ok := v.(int); ok {
		return fmt.Sprintf("정수: %d", n), nil
	}

	// 문자열인 경우
	if s, ok := v.(string); ok {
		if len(s) == 0 {
			return "", errors.New("빈 문자열 입니다")
		}
		return fmt.Sprintf("문자열: %s", s), nil
	}

	// 구조체인 경우
	if p, ok := v.(Point); ok {
		return fmt.Sprintf("구조체(Point) -> X: [%d], Y: [%d]", p.X, p.Y), nil
	}

	// 어느 경우에도 해당하지 않는 경우
	return "", fmt.Errorf("지원하지 않는 타입입니다: %T", v)
}

func FormatValue2(v any) (string, error) {
	// main의 items에서 nil요소는 이 지점에서 걸리는거고 이건 곧 _type == NULL && _data == NULL의 의미인가??
	// 근데 nil이더라도 결국 형식은 포인터니까 _type == NULL이면 안되는거 아닌가..?? 어우 헷갈려
	// [정리] Go의 리터럴 nil은 포인터 전용이 아닌 "타입 없는 제로값"이라, any에 넣으면 _type == 0x0, _data == 0x0인 빈 상자가 됨.

	// switch문에서 v.(type)만으로 검사하게 되면 _type == pointer인 경우에 nil을 방어할수가 없나??
	// [정리] 맞음! case nil은 if v == nil과 완전히 같은 검사(_type == 0x0 && _data == 0x0)라서 nilPtr은 통과해 case *Point로 진입함.
	switch x := v.(type) {
	case nil: // [수정] 위의 if v == nil을 타입 스위치 안으로 통합
		return "", errors.New("빈 인터페이스 입니다")
	case int, float64:
		return fmt.Sprintf("type(%T): %v", x, x), nil
	case string:
		if len(x) == 0 {
			return "", errors.New("빈 문자열 입니다")
		}
		return fmt.Sprintf("type(%T): %s", x, x), nil // [수정] string 확정 타입이므로 %s 사용
	case Point:
		return fmt.Sprintf("type(%T): X[%d], Y[%d]", x, x.X, x.Y), nil // [수정] int 확정 필드이므로 %d 사용
	// *Point 이부분이 좀 헷갈리네. 어찌됐건 포인터형식을 취한 타입이 들어왔는데 _data == nil인 경우를 어떻게 걸러내지??
	// 그냥 x == nil 이라고 하면 되려나?? case문에서 딸려나온 x는 결국 *Point라는 타입(포인터형식)을 의미하는데 x == nil검사는
	// 첫번째 _type != NULL 이니까 두번째 조건인 _data == NULL에 걸리게 되는 상황인건가??
	// [정리] case *Point 안에서 x는 16B 인터페이스가 아니라 8B 순수 포인터(*Point)로 꺼내진 상태라, x == nil은 C의 (x == NULL)과 동일한 주소 비교임.
	case *Point:
		if x == nil {
			return "", errors.New("nil *Point 포인터입니다") // [수정] 호출자가 이해하기 쉬운 메시지로 정리 (원인: _data == NULL)
		}
		return fmt.Sprintf("type(%T): *X[%d], *Y[%d]", x, x.X, x.Y), nil // [수정] %d 사용
	default:
		return "", fmt.Errorf("지원하지 않는 타입입니다: %T", x)
	}
}

// 커스텀 에러 구조체가 뭐였더라..?? 어떤 함수를 실행했을때 발생한 에러들에 대해 갖가지 필요한 정보들을
// 커스텀 에러 구조체 멤버변수들에 저장하는 느낌이었던거 같은데..
func (e *PointError) Error() string {
	if e == nil {
		return "nil 에러"
	}

	// 이 친구 입장에서 생각해보면 Val..Bad/Good 함수로부터 전달받은 값이 각각 err/nil일텐데
	// 처음 e == nil검사에서 err은 통과가 되는건가??
	return e.Reason
}

func ValidatePointBad(p Point) error {
	// 일단 함수 내부에서 바로 err을 만들고 조건식을 통해 값을 채워넣은 다음 return err진행
	// 조건에 안맞는 값이 들어오게 되면 err == nil
	var err *PointError
	if p.X < 0 || p.Y < 0 {
		err = &PointError{
			Reason: fmt.Sprintf("음수 좌표는 불가합니다(입력된 값 -> X:[%d], Y:[%d])", p.X, p.Y),
		}
	}

	// 이 경우에는 any자료형의 경우로 생각해보면 자료형은 포인터지만 data는 NULL인 경우??
	return err
}

func ValidatePointGood(p Point) error {
	if p.X < 0 || p.Y < 0 {
		return &PointError{
			Reason: fmt.Sprintf("음수 좌표는 불가합니다(입력된 값 -> X:[%d], Y:[%d])", p.X, p.Y),
		}
	}

	// 이 경우에는 완벽하게 둘다 NULL인 경우??
	return nil
}
