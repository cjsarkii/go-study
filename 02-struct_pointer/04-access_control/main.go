// Go의 접근 제어 규칙 -> 대/소문자를 기반으로 공개범위를 결정함

package main

import (
	"fmt"
	"go-study/02-struct_pointer/04-access_control/policy"
	"unsafe"
)

func main() {
	fmt.Println("============================== 테스트 1 ==============================")
	// 아~~ policy쪽에서 함수 머릿글자가 소문자인건 main에서 안뜨는구나??

	if _, reason, ok := policy.NewAccessPolicy("192.168.1.10", 80, "123"); ok {
		fmt.Println("생성완료")
	} else {
		fmt.Println(reason)
	}

	if t, reason, ok := policy.NewAccessPolicy("192.168.1.20", 80, "sec9988"); ok {
		fmt.Println(t.ClientIP, t.Port, t.Active)
	} else {
		fmt.Println(reason)
	}

	fmt.Println("============================== 테스트 2 ==============================")

	// if p, reason, ok := policy.NewAccessPolicy("192.168.1.20", 80, "sec9988"); ok {
	// 	fmt.Println(p.secretToken, p.internalID)
	// } else {
	// 	fmt.Println(reason)
	// }

	// policy.isValidToken("abcd")		=> 컴파일 에러 확인

	fmt.Println("============================== 테스트 3 ==============================")
	// 이런식으로 하라는건가??
	if p, reason, ok := policy.NewAccessPolicy("192.168.1.100", 80, "sec3306"); ok {
		fmt.Println(policy.GetInternalID(p))
		fmt.Println(policy.GetMaskedToken(p))
	} else {
		fmt.Println(reason)
	}

	if _, ok := policy.GetMaskedToken(nil); !ok {
		fmt.Println(ok)
	}

	fmt.Println("============================== 테스트 4 ==============================")
	// 이런식으로 하는게 맞나?? 근데 궁금한게 if문 안에서만 살아있는 p를 만들고 진행하면 if문을 나왔을때
	// 해당 p는 쓸수가 없잖아. 그래서 아예 바깥에서 한번 선언한다음에 진행한건데 바깥에서 선언한 p와 if문안에서
	// 선언한 p가 있다면 누가 우선순위가 되는거지?? 당연히 if문 안에서 선언한 p가 우선순위가 되지않나??

	// 그럼 main에다가 결과 받을 놈 하나 선언하고 if문안에서 확인한다음 정상적으로 만들어진다면 해당 주소값을 잃어버리지않게
	// 미리 main에 선언해준 놈에게 쥐어주는 느낌?? 그러면 아래처럼 2가지의 방식이 있을수있나??
	var t1 *policy.AccessPolicy // 얘는 heap영역 주소값을 받을 수 있는거고
	var t3 policy.AccessPolicy  // 얘는 main스택에서 구조체 자체를 덮어쓸 놈이고

	if t2, reason, ok := policy.NewAccessPolicy("192.168.1.123", 3306, "test9999"); ok {
		t1 = t2
		t3 = *t2
		fmt.Println("t1 생성완료", unsafe.Sizeof(t1))
		fmt.Println("t3 생성완료", unsafe.Sizeof(t3)) // c랑 비슷하게 구조체=구조체 대입공식이 되나보네
		// t3의 경우에는 heap에 만들어진 내용물을 main에다가 복사했으니까 더이상 쓸일없는 heap영역은 GC가 알아서 처리??
		// 반면에 t1은 여전히 heap에 있고 main에서 찌르고 있기 때문에 GC가 냅두나??
	} else {
		fmt.Println(reason)
	}

	var p *policy.AccessPolicy
	p, _, _ = policy.NewAccessPolicy("192.168.3.100", 443, "test1234")

	fmt.Println("&p size:", unsafe.Sizeof(p), "/", "*p size:", unsafe.Sizeof(*p))
}
