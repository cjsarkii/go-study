package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Println("=========================================== 에러출력 테스트 ===========================================")
	// 정상인 경우
	result, err := CalcDiscountPrice(10000, 20)
	if err != nil {
		fmt.Println("실패:", err) // [정리] "실패:" 같은 출력 포맷은 호출 측(CLI)이 담당
		// return		return 주석처리를 안하면 아래로 함수가 진행이 안되니까 일단 주석처리함
	} else {
		fmt.Println("결과:", result)
	}

	fmt.Println()

	// 가격 오류인 경우
	result, err = CalcDiscountPrice(0, 10)
	if err != nil {
		fmt.Println("실패:", err) // [정리]
	} else {
		fmt.Println("결과:", result)
	}
	fmt.Println()

	// 할인율이 잘못된 경우
	result, err = CalcDiscountPrice(10000, 120)
	if err != nil {
		fmt.Println("실패:", err) // [정리]
	} else {
		fmt.Println("결과:", result)
	}
	fmt.Println()

	fmt.Println("=========================================== 에러 전파와 if 초기화문 ===========================================")
	// [수정] 각 테스트 케이스의 변수 스코프를 격리하기 위해 main에서 if 초기화문 활용
	// 정상인 경우
	if total, err := CalcTotalPrice(10000, 20, 3); err != nil {
		fmt.Println("실패:", err)
	} else {
		fmt.Println("결과:", total)
	}

	// 수량 오류인 경우
	if total, err := CalcTotalPrice(10000, 20, 0); err != nil {
		fmt.Println("실패:", err)
	} else {
		fmt.Println("결과:", total)
	}

	// 가격 오류인 경우
	if total, err := CalcTotalPrice(-5000, 20, 3); err != nil {
		fmt.Println("실패:", err)
	} else {
		fmt.Println("결과:", total)
	}

	// 할인율 오류인 경우
	if total, err := CalcTotalPrice(10000, -20, 3); err != nil {
		fmt.Println("실패:", err)
	} else {
		fmt.Println("결과:", total)
	}
}

// price: 정가, rate: 할인율
func CalcDiscountPrice(price, rate int) (int, error) {
	if price <= 0 {
		// [정리] Go 관례상 에러 문자열에는 "에러:" 접두사나 끝 마침표(.)를 생략함
		return 0, errors.New("원가는 0 이하일 수 없습니다")
	}

	if rate < 0 || rate > 100 {
		// [수정] fmt.Errorf 자체가 error 타입을 반환하므로 errors.New로 다시 감쌀 필요 없음
		return 0, fmt.Errorf("올바른 할인율을 입력하세요 (입력받은 값: [%d%%])", rate)
	}

	// 근데 C공부할 때 자료형이 int면 소수점 계산이 안됐는데
	return price * (100 - rate) / 100, nil
}

func CalcTotalPrice(price, rate, quantity int) (int, error) {
	// 당연히 quantity부터 검사해야하지 않을까?? 왜냐하면 CalcDiscountPrice부터 검사를 하게 되면
	// 결국 안쪽에 함수를 가기위해 2번의 포인터를 거쳐야하는데 그럴 필요가 없는거 아닌가??
	// 먼저 걸러낼 데이터가 있으면 굳이 깊은곳으로 갈 필요가 있어??
	if quantity <= 0 {
		// [정리] 에러 메시지 끝 마침표(.) 생략
		return 0, fmt.Errorf("수량을 다시 입력하세요 (입력받은 값: [%d])", quantity)
	}

	// [수정] 정상 흐름을 else 없이 평평하게 유지하고, 에러 시 명시적으로 제로값(0) 반환
	unitPrice, err := CalcDiscountPrice(price, rate)
	if err != nil {
		return 0, err
	}

	// Go는 return 뒤에 else를 쓰지 않는게 원칙이다!!
	return unitPrice * quantity, nil
}
