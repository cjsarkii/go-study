// 구조체 선언과 배치 순서에 따른 메모리 차지비율 차이
// C와 거의 동일한 방식으로 작용
package main

import (
	"fmt"
	"unsafe"
)

type GoodSession struct {
	IP      string
	UserID  int64
	Port    uint16
	Active  bool
	IsAdmin bool
}

type BadSession struct {
	Active  bool
	UserID  int64
	Port    uint16
	IP      string
	IsAdmin bool
}

func main() {
	var good GoodSession
	var bad BadSession

	fmt.Println("Good:", unsafe.Sizeof(good))
	fmt.Println("Bad:", unsafe.Sizeof(bad))

	fmt.Println("========================== 실습 1 ==========================")
	fmt.Println("--- GoodSession Offsets ---")
	fmt.Println("Port:", unsafe.Offsetof(good.Port))
	fmt.Println("Active:", unsafe.Offsetof(good.Active))
	fmt.Println("IP:", unsafe.Offsetof(good.IP))
	fmt.Println("UserID:", unsafe.Offsetof(good.UserID))

	fmt.Println("--- BadSession Offsets ---")
	fmt.Println("Active:", unsafe.Offsetof(bad.Active))
	fmt.Println("UserID:", unsafe.Offsetof(bad.UserID))
	fmt.Println("Port:", unsafe.Offsetof(bad.Port))
	fmt.Println("IP:", unsafe.Offsetof(bad.IP))

	fmt.Println("========================== 실습 2 ==========================")
	var empty GoodSession

	fmt.Println("선언만 한 경우 >>>")
	fmt.Printf("%v\n", empty)
	fmt.Printf("%+v\n", empty)
	fmt.Printf("%#v\n", empty)
	fmt.Println()

	fmt.Println("필드명과 값을 명시한 경우 >>>")
	sess := GoodSession{IP: "192.168.1.23", UserID: 1001, Port: 80, Active: true}

	fmt.Printf("%v\n", sess)
	fmt.Printf("%+v\n", sess)
	fmt.Printf("%#v\n\n", sess)

	fmt.Println("========================== 실습 3 ==========================")
	fmt.Println("구조체 전달(복사) -> 함수 내부에서 구조체 멤버변수 변화 시도 >>>")

	deactivateByValue(sess)
	fmt.Printf("%v\n", sess)
	fmt.Printf("%+v\n", sess)
	fmt.Printf("%#v\n", sess)

	fmt.Println("========================== 실습 4 ==========================")
	fmt.Println("구조체 전달(주소전달) -> 함수 내부에서 구조체 멤버변수 변화 시도 >>>")

	if ok, reason := updatePort(nil, 443); ok {
		fmt.Printf("%v\n", nil)
		fmt.Printf("%+v\n", nil)
		fmt.Printf("%#v\n", nil)
	} else {
		fmt.Println(reason)
	}

	if ok, reason := updatePort(&sess, 0); ok {
		fmt.Printf("%v\n", sess)
		fmt.Printf("%+v\n", sess)
		fmt.Printf("%#v\n", sess)
	} else {
		fmt.Println(reason)
	}

	if ok, reason := updatePort(&sess, 443); ok {
		fmt.Printf("%v\n", sess)
		fmt.Printf("%+v\n", sess)
		fmt.Printf("%#v\n", sess)
	} else {
		fmt.Println(reason)
	}
}

func deactivateByValue(s GoodSession) {
	s.Active = false
	// fmt.Println("함수 내부에선 바뀌나??", s.Active) -> 변화 확인
	// -> 이로써 알수있는건 main에서 선언된 구조체의 멤버변수값을 바꾸기 위해선 해당 위치를 가리키는 포인터를 전달해야한다.
}

func updatePort(s *GoodSession, newPort uint16) (bool, string) {
	if s == nil {
		return false, "유효하지 않은 세션입니다."
	}

	if newPort == 0 {
		return false, "포트는 1 이상이어야 합니다."
	}

	s.Port = newPort
	return true, "포트 변경 완료"
}
