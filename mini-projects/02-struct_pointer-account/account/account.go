package account

type Transaction struct {
	Type   string // 거래종류(입금, 출금)
	Amount int    // 지금 시점의 금액
	After  int    // 종료 후 잔액
}

type Account struct {
	id      string        // 계좌이름
	owner   string        // 소유자
	balance int           // 현재 잔액
	history []Transaction // 거래 기록
}

func NewAccount(id, owner string, initBalance int) (*Account, string, bool) {
	if id == "" {
		return nil, "고유번호를 입력해주세요.", false
	}

	if owner == "" {
		return nil, "소유자의 이름을 입력해주세요.", false
	}

	if initBalance < 0 {
		return nil, "입금액은 0 이상이어야 합니다.", false
	}

	// 이렇게 선언하는게 nil은 아니다. 슬라이스는 선언된 스코프에서 24B만큼 메모리 할당을 일단 받지만 초기화를
	// 하지않으면 heap영역에 대한 주소값이 zerobase or nil이 될 뿐이다.
	// var history []Transaction => 이렇게 하면 history-ptr칸에 nil, 아래처럼 := 하면 zerobase
	history := []Transaction{}
	if initBalance > 0 {
		history = append(history, Transaction{
			Type:   "개설입금",
			Amount: initBalance,
			After:  initBalance,
		})
	}

	return &Account{
		id:      id,
		owner:   owner,
		balance: initBalance,
		history: history,
	}, "계좌 생성 완료", true
}

func (a *Account) ID() string {
	if a == nil {
		return ""
	}

	return a.id
}

func (a *Account) Owner() string {
	if a == nil {
		return ""
	}

	return a.owner
}

func (a *Account) Balance() int {
	if a == nil {
		return 0
	}
	return a.balance
}

// 입금 메서드
func (a *Account) Deposit(amount int) (string, bool) {
	if a == nil {
		return "계좌가 nil입니다.", false
	}

	if amount <= 0 {
		return "입금금액은 1원 이상이어야 합니다.", false
	}

	a.balance += amount
	a.history = append(a.history, Transaction{
		Type:   "입금",
		Amount: amount,
		After:  a.balance,
	})
	return "입금 완료", true
}

// 출금 메서드
func (a *Account) Withdraw(amount int) (string, bool) {
	if a == nil {
		return "계좌가 nil입니다.", false
	}

	if amount <= 0 {
		return "출금은 1원 이상이어야 합니다.", false
	}

	if a.balance < amount {
		return "잔액이 부족합니다.", false
	}

	a.balance -= amount
	a.history = append(a.history, Transaction{
		Type:   "출금",
		Amount: amount,
		After:  a.balance,
	})
	return "출금 완료", true
}

func (a *Account) History() ([]Transaction, string, bool) {
	// var cpLog []Transaction 혹은 cpLog := []Transaction{} 이런방식으로 []Transaction 이라는 구조체를 여러개 담을수있는
	// 길이가 정해지지 않은 배열을 선언하는 방법은 없나?? 반드시 make로만 가능?
	// [정리] 선언 자체는 둘 다 가능하지만, copy()는 len이 0이면 0건만 복사하고 끝남.
	// 따라서 copy 직전에는 make([]Transaction, len)으로 목적지 길이를 먼저 확보하는 게 정석.
	if a == nil {
		// 여기도 마찬가지로 주소값의 경우는 nil, 정수는 0 이런식으로 주는데 구조체는 뭐로 줄수있지?
		// [정리] 반환 타입이 단일 구조체가 아니라 슬라이스([]Transaction)이므로 제로 값인 nil 반환이 맞음.
		// (단일 구조체 반환이라면 Transaction{} 사용)
		return nil, "계좌가 nil입니다.", false
	}

	// 이렇게 하는게 맞나 싶네.. 처음에는 그냥 하나의 구조체만 선언했다가 함수가 아래로 진행되면 그때 길이 계산하고 기존에 선언했던 구조체를
	// 구조체 슬라이스로 만들어서 덮어씌우고 copy후 반환. 뭔가 내가 복잡하게 생각하는건가?
	// [정리] 위에서 a == nil 방어를 통과한 직후 바로 make로 1회 선언 + copy하는 지금 형태가 가장 깔끔함.
	cpLog := make([]Transaction, len(a.history))
	copy(cpLog, a.history)

	return cpLog, "", true
}
