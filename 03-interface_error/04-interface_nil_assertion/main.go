package main

import (
	"errors"
	"fmt"
)

type Point struct {
	X, Y int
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
