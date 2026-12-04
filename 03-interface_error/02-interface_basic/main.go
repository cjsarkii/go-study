// interface라는 문법에 대해서 -> 메서드를 하나의 멤버변수로 갖는 구조체형식??

package main

import (
	"errors" // [수정] 고정 메시지 에러 생성용 패키지 추가
	"fmt"
	"math"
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

	shapes := []Shape{rec, cir}

	// 우선 error는 신경쓰지말고 정상인 상황으로 가정
	// [수정] 에러 반환값은 _로 무시하지 않고 항상 검사 (if 초기화문 활용)
	if total, err := CalcTotalArea(shapes); err != nil {
		fmt.Println("실패:", err)
	} else {
		fmt.Printf("결과: [%.2f]\n", total)
	}
}

func (r Rectangle) Area() (float64, error) { // [정리] 리시버 이름은 타입 첫 글자(r) 관례
	if r.Width <= 0 || r.Height <= 0 {
		// [수정] fmt.Errorf를 쓸 때는 어떤 입력이 잘못됐는지 값을 함께 담아 주면 유용함
		return 0, fmt.Errorf("사각형의 가로/세로는 0보다 커야 합니다 (입력: %.2f, %.2f)", r.Width, r.Height)
	}

	return r.Height * r.Width, nil
}

func (c Circle) Area() (float64, error) { // [정리] 리시버 이름은 타입 첫 글자(c) 관례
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
