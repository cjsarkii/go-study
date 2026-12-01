package main

import (
	"fmt"
	"go-study/mini-projects/02-struct_pointer-account/account"
)

func main() {
	fmt.Println("==================================== fail-case 3가지 테스트 ====================================")

	// 1. 빈 ID인 경우
	acc, reason, ok := account.NewAccount("", "홍길동", 10000)
	if !ok {
		fmt.Println("결과:", reason)
	}

	// 2. 빈 이름인 경우
	acc, reason, ok = account.NewAccount("A-1", "", 15000)
	if !ok {
		fmt.Println("결과:", reason)
	}

	// 3. 음수 잔액
	acc, reason, ok = account.NewAccount("A-1", "홍길동", -15000)
	if !ok {
		fmt.Println("결과:", reason)
	}

	fmt.Println("\n==================================== 정상 계좌 테스트 ====================================")
	acc, reason, ok = account.NewAccount("A-1", "홍길동", 15000)
	if !ok || acc == nil {
		fmt.Println(reason)
	}

	fmt.Println("결과:", acc.ID(), acc.Owner(), acc.Balance())
	// acc.balance = 9999999

	var nilAcc *account.Account
	fmt.Println("결과:", nilAcc.Balance())

	fmt.Println("\n==================================== Deposit 테스트 ====================================")
	// 입금메서드 테스트
	reason, ok = acc.Deposit(0)
	if !ok {
		fmt.Println(reason, "잔액:", acc.Balance())
	}

	reason, ok = acc.Deposit(-5000)
	if !ok {
		fmt.Println(reason, "잔액:", acc.Balance())
	}

	reason, ok = acc.Deposit(5000)
	if !ok {
		fmt.Println(reason, "잔액:", acc.Balance())
	}

	fmt.Println("결과:", acc.Balance())

	fmt.Println("\n==================================== Withdraw 테스트 ====================================")
	// 출금메서드 테스트
	reason, ok = acc.Withdraw(0)
	if !ok {
		fmt.Println(reason, "잔액:", acc.Balance())
	}

	reason, ok = acc.Withdraw(30000)
	if !ok {
		fmt.Println(reason, "잔액:", acc.Balance())
	}

	reason, ok = acc.Withdraw(7000)
	if !ok {
		fmt.Println(reason, "잔액:", acc.Balance())
	}

	fmt.Println("결과:", acc.Balance())

	fmt.Println("======== >> nil 리시버 방어 테스트")
	reason, ok = nilAcc.Deposit(1000)
	if !ok {
		fmt.Println("nilAcc Deposit 결과:", reason)
	}
	reason, ok = nilAcc.Withdraw(1000)
	if !ok {
		fmt.Println("nilAcc Withdraw 결과:", reason)
	}

	fmt.Println("\n==================================== History메서드 테스트 ====================================")

}
