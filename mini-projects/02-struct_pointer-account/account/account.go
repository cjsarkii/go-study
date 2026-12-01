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
	// var history []Transaction{} => 이렇게 하면 history-ptr칸에 nil, 아래처럼 := 하면 zerobase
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
