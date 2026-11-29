package main

import (
	"fmt"
	"unsafe"
)

type Account struct {
	Owner   string //16
	Balance int    //8
}

func main() {
	p, reason, ok := NewAccount("홍길동", 10000)
	if !ok {
		fmt.Println("에러:", reason)
		return
	}

	fmt.Println("=============================== 검증 1 ===============================")
	p.TryDepositByValue(5000)
	fmt.Println("계좌잔액(값 전달):", p.GetBalance())
	fmt.Println()

	fmt.Println("=============================== 검증 2 ===============================")
	p.Deposit(5000)
	fmt.Println("계좌잔액(포인터 전달)", p.GetBalance())
	fmt.Println()

	fmt.Println("=============================== 검증 3 ===============================")
	reason, ok = p.Withdraw(20000)

	if !ok {
		fmt.Println("출금 테스트:", reason)
	}
	fmt.Println()

	fmt.Println("=============================== 검증 4 ===============================")
	reason, ok = p.Withdraw(3000)
	if !ok {
		fmt.Println("출금 테스트:", reason)
	}

	fmt.Println("계좌잔액:", p.GetBalance())
	fmt.Println()

	fmt.Println("=============================== 검증 5 ===============================")
	localAcc := Account{Owner: "김철수", Balance: 1000}

	reason, ok = localAcc.Deposit(500)
	if !ok {
		fmt.Println("에러:", reason)
	}

	fmt.Println("계좌잔액:", localAcc.GetBalance())
	fmt.Println()

	fmt.Println("=============================== 검증 6 ===============================")
	// 메서드를 4개 붙였다는게 무슨 의미인거지?? 그니까 Account라는 구조체에 대해서 4가지의 메서드를
	// 만들었다. 이런 의미인가?? 그런데 우리가 선언한 변수 'localAcc'가 자료형이 Account라는 구조체이기 때문에
	// 4가지의 메서드가 메달려있다. 이런식으로 볼 수 있다는건가?? 그렇지만 메서드가 붙어있다고 해서
	// 해당 구조체의 크기가 변하지는 않는다. 뭐 이걸 확인하기 위함인가??

	fmt.Println("localAcc의 크기:", unsafe.Sizeof(localAcc))
	fmt.Println()

	fmt.Println("=============================== 검증 7 ===============================")
	var emptyAcc *Account

	fmt.Println("emptyAcc의 주소:", emptyAcc) // => nil확인

	reason, ok = emptyAcc.Deposit(1000)
	if !ok {
		fmt.Println("ok:", ok)
		fmt.Println("에러:", reason)
	} else {
		// 여기서 emptyAcc.Balance에 노란색 밑줄 뜨는건 단순 경고인가??
		// fmt.Println(emptyAcc.Balance)
	}

	// 아니 그리고 뭔가 허전하다 했더니 go는 c처럼 마지막에 main끝나는 지점에서 return 0(SUCCESS_ 어..?? stdlib.h에 있던 매크로상수 이름 뭐였더라?? 기억이안나네..)
}

func NewAccount(owner string, initialBalance int) (*Account, string, bool) {
	if owner == "" {
		return nil, "이름을 입력해주세요.", false
	}
	if initialBalance < 0 {
		return nil, "예금(?)은 0이상이어야 합니다.", false
	}

	// 매번 돌려줄 구조체의 멤버변수를 직접 찾아서 확인해야하나?? 예를들어 마우스 휠로 올려서 선언된 타입을
	// 확인한다던가 구조체에 마우스를 가져다 대서 멤버변수를 확인한다던가 하는식으로??
	// 초기화 하는 과정에서 좀 더 멤버변수를 편하게 확인하는 방법은 어떤게 있지?? .찍었을때 나오는 것들은 뭘까?
	return &Account{
		Owner:   owner,
		Balance: initialBalance,
	}, "", true
}

// main에서 만든 구조체를 넘기는 방식 -> 외부함수 내부에서 같은 구조체를 만들고 그 안에 값만 변경
// 따라서 main의 구조체 값들엔 영향이 없음
func (a Account) TryDepositByValue(amount int) {
	if amount > 0 {
		a.Balance += amount
	}
}

// main구조체의 위치를 전달하는 방식 -> main에서 선언된 값들에 영향을 줄 수 있음
func (a *Account) Deposit(amount int) (string, bool) {
	if a == nil {
		return "계좌가 없습니다.", false
	}

	if amount <= 0 {
		return "입금액은 1원 이상이어야 합니다.", false
	}

	a.Balance += amount
	return "", true
}

func (a *Account) Withdraw(amount int) (string, bool) {
	if a == nil {
		return "계좌가 없습니다.", false
	}

	if amount <= 0 {
		return "출금금액은 1원 이상이어야 합니다.", false
	}

	if a.Balance < amount {
		return "잔액이 부족합니다.", false
	}

	a.Balance -= amount
	return "", true
}

// 단순 값 출력
func (a Account) GetBalance() int {
	return a.Balance
}
