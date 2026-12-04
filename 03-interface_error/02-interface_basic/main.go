// interface라는 문법에 대해서 -> 메서드를 하나의 멤버변수로 갖는 구조체형식??

package main

import (
	"errors" // [수정] 고정 메시지 에러 생성용 패키지 추가
	"fmt"
	"math"
	"unsafe"
)

// 근데 C랑 Go랑 좀 다른가?? C에서는 float자료형 선언하면 어떤 변수 초기화할때 0.0 이런식으로 표현해야했는데
type Shape interface {
	Area() (float64, error)
	// 처음에 Area() float64 이렇게만 했는데 계속 shapes슬라이스에 안담겨서 '이거 왜이래?' 이랬는데
	// 아.. 이게 메서드를 정의하는 측에서 반환하는 값과 맞춰줘야 오류가 없구나?
}

type Rectangle struct {
	Width  float64
	Height float64
}

type Circle struct {
	Radius float64
}

func main() {
	rec := Rectangle{Width: 4, Height: 3} // [정리] 지역 변수는 소문자 시작이 Go 관례
	cir := Circle{Radius: 3}

	// [정리] 컴파일 에러: Circle does not implement Shape (method Area has pointer receiver)
	// shapes := []Shape{rec, cir}

	// 우선 error는 신경쓰지말고 정상인 상황으로 가정
	// [수정] 에러 반환값은 _로 무시하지 않고 항상 검사 (if 초기화문 활용)

	// [수정] 값(Rectangle), 포인터(*Rectangle), 포인터(*Circle)를 하나의 []Shape 슬라이스에 함께 담기
	// (make([]Shape, 3) 후 shapes[0] = rec 형태로 인덱스 대입하는 방식과 내부 동작은 동일)
	shapes := []Shape{rec, &rec, &cir}
	if total, err := CalcTotalArea(shapes); err != nil {
		fmt.Println("실패:", err)
	} else {
		fmt.Printf("전체 도형 넓이 합계: [%.2f]\n", total)
	}

	// shapes := []Shape{} 이렇게 선언하면 shapes는 자기자신을 의미하는거지??
	// shapes라는 변수는 24B (8+8+8) 인데 이중 ptr을 저장하는 맨 앞 8바이트가 heap영역 주소를 담고 있는거 맞지?
	// 이러면 거기 찾아갔을때 (rec, &rec, &cir) 얘네들이 연속된 3개의 배열에 저장되어있는거 아닌가??
	// 그렇다면 main에서 shapes.ptr[0] = rec, shapes.ptr[1] = &rec, shapes.ptr[2] = &cir 이런식으로 저장해줄수있는 방법은 없나??

	// 각 도형의 넓이 개별 확인
	for i, s := range shapes {
		if area, err := s.Area(); err != nil {
			fmt.Printf("[%d] 실패: %v\n", i, err)
		} else {
			fmt.Printf("[%d] 결과: [%.2f]\n", i, area)
		}
	}
	fmt.Println()
	fmt.Println("================================================ step 3 ================================================")
	fmt.Printf("SIZE -> rec: [%d], &rec: [%d], cir: [%d], &cir: [%d]\n", unsafe.Sizeof(rec), unsafe.Sizeof(&rec), unsafe.Sizeof(cir), unsafe.Sizeof(&cir))
	var empty Shape

	fmt.Println("SIZE -> Shape:", unsafe.Sizeof(empty), empty == nil)
	fmt.Println("SIZE -> shapes:", unsafe.Sizeof(shapes))

	for i, s := range shapes {
		fmt.Printf("index[%d] -> type: [%T], value: [%v], size: [%d]\n", i, s, s, unsafe.Sizeof(s))
	}
}

func (r Rectangle) Area() (float64, error) { // [정리] 리시버 이름은 타입 첫 글자(r) 관례
	if r.Width <= 0 || r.Height <= 0 {
		// [수정] fmt.Errorf를 쓸 때는 어떤 입력이 잘못됐는지 값을 함께 담아 주면 유용함
		return 0, fmt.Errorf("사각형의 가로/세로는 0보다 커야 합니다 (입력: %.2f, %.2f)", r.Width, r.Height)
	}

	return r.Height * r.Width, nil
}

func (c *Circle) Area() (float64, error) { // [정리] 리시버 이름은 타입 첫 글자(c) 관례
	if c == nil {
		return 0, errors.New("원 객체가 nil입니다") // [정리]
	}

	if c.Radius <= 0 {
		return 0, fmt.Errorf("원의 반지름은 0보다 커야 합니다 (입력: %.2f)", c.Radius)
	}

	return math.Pi * c.Radius * c.Radius, nil
}

func CalcTotalArea(shapes []Shape) (float64, error) {
	// 엄밀하게 shapes == nil 인경우는 main에서 var 형식으로 선언한 경우맞나?
	if len(shapes) == 0 {
		// [수정] 고정 메시지는 errors.New 사용, 마침표 생략
		return 0, errors.New("빈 슬라이스입니다")
	}

	// 어우.. 안되겠다. 생각할게 너무 많네
	// errBox := []string{}
	// for _, k := range shapes {
	// 	result, err := k.Area()
	// 	if err != nil {
	// 		errBox = append(errBox, err.Error())
	// 	}
	// }

	var result float64
	for _, s := range shapes {
		// [수정] 에러를 다 모으지 않고, 잘못된 도형을 만난 즉시 조기 반환(Fail Fast)
		area, err := s.Area()
		if err != nil {
			return 0, err
		}
		result += area
	}

	return result, nil
}
