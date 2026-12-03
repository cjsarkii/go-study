// error타입의 기초 - 기본적인 관례(error는 항상 맨 마지막 반환!!)

package main

import (
	"errors"
	"fmt"
)

func main() {
	// Go언어 관례상 ok(변수)는 bool형태를 확인할 때 쓰나보네
	v, ok := Divide(10, 0)
	fmt.Println(v, ok)

	result, err := Divide(10, 0)
	// errors.New -> 이게 문자열로 반환돼서 조건을 nil로 판단하는건가??
	if err != nil {
		fmt.Println("실패:", err)
		return
	}

	fmt.Println("성공:", result)
}

// 함수 선언(기본형)
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("0으로 나눌 수 없습니다.")
	}

	return a / b, nil
}
