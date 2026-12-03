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
	// 위에서 사용한 변수가 있더라도 이번에 처음쓰는 변수가 있다면 := 이거로 해야하는구나??
	// [정리] 맞음! 같은 블록에서 새 변수가 1개 이상 포함되면 := 사용 가능 (기존 변수는 재할당됨).
	// fmt.Println(acc)
	result, reason, ok := nilAcc.History()
	if !ok {
		fmt.Println(reason)
	}

	result, reason, ok = acc.History()
	if !ok {
		fmt.Println(reason)
	}

	for i, v := range result {
		// fmt.Println(i, v)
		msg := fmt.Sprintf("[Log %d] => 거래종류: [%s], 금액: [%d], 잔액: [%d]", i+1, v.Type, v.Amount, v.After)
		fmt.Println(msg)
	}

	fmt.Println("\n==================================== 복사받은 슬라이스에서 원소 값 변경 후 테스트 ====================================")
	// [수정] 이력이 0건일 때 인덱스 초과 패닉 방지를 위해 길이 검사 추가
	if len(result) > 0 {
		result[0].Amount = 999999
	}
	result, reason, ok = acc.History()
	if !ok {
		fmt.Println(reason)
	}

	for i, v := range result {
		msg := fmt.Sprintf("[Log %d] => 거래종류: [%s], 금액: [%d], 잔액: [%d]", i+1, v.Type, v.Amount, v.After)
		fmt.Println(msg)
	}

	fmt.Println("\n==================================== 여러개의 계좌 관리(Map) ====================================")
	var nilMap map[string]*account.Account
	accounts := map[string]*account.Account{}

	fmt.Println("nilMap 테스트>>>")
	reason, ok = openAccount(nilMap, "A-01", "김철수", 10000)
	fmt.Println(reason, "accounts len:", len(accounts))

	fmt.Println("\n일반 Map 테스트>>>")
	reason, ok = openAccount(accounts, "A-01", "김철수", 10000)
	fmt.Println(reason, "accounts len:", len(accounts))

	reason, ok = openAccount(accounts, "A-02", "홍길동", 15000)
	fmt.Println(reason, "accounts len:", len(accounts))

	reason, ok = openAccount(accounts, "A-03", "이영희", 3000)
	fmt.Println(reason, "accounts len:", len(accounts))

	reason, ok = openAccount(accounts, "A-01", "박지훈", 5000)
	fmt.Println(reason, "accounts len:", len(accounts))

	reason, ok = openAccount(accounts, "", "오청묘", 5000)
	fmt.Println(reason, "accounts len:", len(accounts))

	reason, ok = openAccount(accounts, "A-BAD", "남궁다정", -5000)
	fmt.Println(reason, "accounts len:", len(accounts))

	// 어떤 함수를 호출하는건 아니기때문에 그냥 id="A-ERR"에 nil값이 들어간거겠지?
	// nil값이 들어가더라도 일단 "A-ERR"이 생기긴 한거니까 len == 4가 된건가??
	// [정리] 맞음! 해시 테이블에 "A-ERR" 키 칸이 생기고 8B 포인터 자리에 0x0(nil)이 저장되어 len == 4.
	accounts["A-ERR"] = nil
	fmt.Println("손상 데이터 수동 주입(nil) ->", "accounts len:", len(accounts))

	fmt.Println("\n==================================== 계좌 해지 테스트 ====================================")
	// [수정] closeAccount의 nilMap 방어 분기 검증 추가
	reason, ok = closeAccount(nilMap, "A-01")
	fmt.Println("nilMap 해지:", reason)

	reason, ok = closeAccount(accounts, "")
	fmt.Println(reason)

	reason, ok = closeAccount(accounts, "A-99")
	fmt.Println(reason)

	reason, ok = closeAccount(accounts, "A-03")
	fmt.Println(reason)
	fmt.Println()

	tcc, ok := accounts["A-03"]
	if !ok {
		fmt.Println("존재하지 않는 계좌입니다.")
	} else if tcc == nil {
		fmt.Println("존재하지만 nil값이 들어가 있습니다.")
	} else {
		// 잔액이 남아있는 상태에서 삭제 시도
		reason, ok = closeAccount(accounts, "A-03")
		fmt.Println(reason)

		// 잔액을 없애고 삭제 시도
		reason, ok = tcc.Withdraw(3000)
		fmt.Println(reason)

		reason, ok = closeAccount(accounts, "A-03")
		fmt.Println(reason)
	}
	fmt.Println()
	fmt.Println("손상된 계좌 제거 테스트 >>>")

	tcc, ok = accounts["A-ERR"]
	if !ok {
		fmt.Println("존재하지 않는 계좌입니다.")
	} else if tcc == nil {
		fmt.Println("존재하지만 nil값이 들어가 있습니다.")
		result, _ := closeAccount(accounts, "A-ERR")
		fmt.Println(result)
	} else {
		// 잔액이 남아있는 상태에서 삭제 시도
		reason, ok = closeAccount(accounts, "A-03")
		fmt.Println(reason)

		// 잔액을 없애고 삭제 시도
		reason, ok = tcc.Withdraw(3000)
		fmt.Println(reason)

		reason, ok = closeAccount(accounts, "A-03")
		fmt.Println(reason)
	}

	fmt.Println("\n==================================== 현 시점 남은 계좌 목록 ====================================")
	for id, acc := range accounts {
		if acc == nil {
			continue
		}
		fmt.Println(id, acc.Balance())
	}

	fmt.Println("\n==================================== 이체 기능 테스트 ====================================")
	fmt.Println("계좌 개수:", len(accounts))
	accounts["A-ERR"] = nil
	fmt.Println("A-ERR추가 후:", len(accounts))

	// [수정] 기존 accounts, "A-ERR" 오타 -> nilMap 방어 분기 테스트로 수정
	reason, _ = transfer(nilMap, "A-01", "A-02", 1000)
	fmt.Println("결과 =>", reason)

	reason, _ = transfer(accounts, "", "A-02", 1000)
	fmt.Println("결과 =>", reason)

	reason, _ = transfer(accounts, "A-01", "A-01", 1000)
	fmt.Println("결과 =>", reason)

	reason, _ = transfer(accounts, "A-01", "A-02", 0)
	fmt.Println("결과 =>", reason)

	reason, _ = transfer(accounts, "A-99", "A-02", 3000)
	fmt.Println("결과 =>", reason)

	reason, _ = transfer(accounts, "A-ERR", "A-02", 1500)
	fmt.Println("결과 =>", reason)

	reason, _ = transfer(accounts, "A-01", "A-99", 2000)
	fmt.Println("결과 =>", reason)

	reason, _ = transfer(accounts, "A-01", "A-ERR", 2000)
	fmt.Println("결과 =>", reason)

	reason, _ = transfer(accounts, "A-01", "A-02", 50000)
	fmt.Println("결과 =>", reason, accounts["A-01"].Balance(), accounts["A-02"].Balance())

	reason, _ = transfer(accounts, "A-01", "A-02", 4000)
	fmt.Println("결과 =>", reason, accounts["A-01"].Balance(), accounts["A-02"].Balance())

	fmt.Println("계좌 개수:", len(accounts))
	// [수정] 반환값을 무시하지 않고 결과 확인
	reason, _ = closeAccount(accounts, "A-ERR")
	fmt.Println("A-ERR 삭제 후:", reason, "| 남은 개수:", len(accounts))

	fmt.Println("\n==================================== 최종 map 확인 ====================================")
	for id, acc := range accounts {
		// [수정] 포인터 맵 순회 시 nil 방어 추가
		if acc == nil {
			continue
		}
		fmt.Println(id, acc.Balance())
	}

	fmt.Println("\n==================================== 계좌별 로그 확인 ====================================")
	// [수정] 성공 시 빈 reason 출력 대신 !ok 검사 + 계좌 ID 라벨 출력
	log, reason, ok := accounts["A-01"].History()
	fmt.Println("[A-01 거래 이력]")
	if !ok {
		fmt.Println(reason)
	}
	for i, v := range log {
		msg := fmt.Sprintf("[Log %d] => 거래종류: [%s], 금액: [%d], 잔액: [%d]", i+1, v.Type, v.Amount, v.After)
		fmt.Println(msg)
	}

	log, reason, ok = accounts["A-02"].History()
	fmt.Println("\n[A-02 거래 이력]")
	if !ok {
		fmt.Println(reason)
	}
	for i, v := range log {
		msg := fmt.Sprintf("[Log %d] => 거래종류: [%s], 금액: [%d], 잔액: [%d]", i+1, v.Type, v.Amount, v.After)
		fmt.Println(msg)
	}
}

func openAccount(accounts map[string]*account.Account, id, owner string, initBalance int) (string, bool) {
	if accounts == nil {
		return "Map이 nil입니다.", false
	}

	if id == "" {
		return "고유번호가 비어있습니다.", false
	}

	// O(N) -> map의 모든값을 순회 -> 해시테이블(map)의 장점이 없어짐
	// for k := range accounts {
	// 	if k == id {
	// 		return "고유번호가 중복됩니다.", false
	// 	}
	// }

	// O(1) -> map(해시테이블)의 장점 활용
	if _, exist := accounts[id]; exist {
		return "고유번호가 중복됩니다.", false
	}

	acc, reason, ok := account.NewAccount(id, owner, initBalance)
	if acc == nil || !ok {
		return reason, false
	}

	accounts[id] = acc
	return "계좌 개설 완료", true
}

func closeAccount(accounts map[string]*account.Account, id string) (string, bool) {
	// 계좌삭제 함수
	if accounts == nil {
		return "Map이 nil입니다.", false
	}

	if id == "" {
		return "고유번호가 비어있습니다.", false
	}

	acc, ok := accounts[id]
	if !ok {
		return "없는 계좌입니다.", false
	}
	// [수정] Guard Clause 관례에 맞춰 return 뒤의 불필요한 else 제거
	if acc == nil {
		delete(accounts, id)
		return "손상된 계좌 (nil) 정리 완료", true
	}

	if acc.Balance() > 0 {
		return "계좌 잔액이 남아있습니다.", false
	}

	delete(accounts, id)
	return "계좌 제거 완료", true
}

// [수정] Go 약어 관례(ID 대문자)에 맞춰 sendId, recvId -> sendID, recvID로 변경
func transfer(accounts map[string]*account.Account, sendID, recvID string, money int) (string, bool) {
	if accounts == nil {
		return "map이 nil입니다.", false
	}

	if sendID == "" || recvID == "" {
		return "고유번호를 두개 다 채워주세요", false
	}

	// 자기 자신에게 이체하는 상황은 고려하지 못했음 -> 추후 추가
	if sendID == recvID {
		return "동일한 계좌로 이체할 수 없습니다.", false
	}

	if money <= 0 {
		return "이체는 1원 이상이어야 합니다.", false
	}

	// 먼저 양 쪽의 계좌가 전부 존재하는지 검사
	sendAcc, ok := accounts[sendID]
	if !ok {
		return "(send)존재하지 않는 계좌입니다.", false
	}
	// [수정] Guard Clause 관례에 맞춰 else 제거
	if sendAcc == nil {
		// delete(accounts, sendID)
		// [정리] 이체 함수에서 임의 삭제하지 않고 주석 처리한 판단이 SRP 관점에서 정확함.
		return "손상된 계좌입니다. (nil)", false
	}

	recvAcc, ok := accounts[recvID]
	if !ok {
		return "(recv)존재하지 않는 계좌입니다.", false
	}
	// [수정] Guard Clause 관례에 맞춰 else 제거
	if recvAcc == nil {
		// delete(accounts, recvID)
		return "손상된 계좌입니다. (nil)", false
	}

	// 보내는 쪽의 잔액과 보내려는 금액 비교
	// Withdraw메서드에 이미 잔액비교 구간이 있으니까 위쪽에서 굳이 비교할 필요는 없으려나??
	// 그렇다면 transfer함수에서 굳이 money<=0 인 경우를 검사할 필요가 있을까??
	// [정리] money <= 0 검사는 불필요한 맵 조회 2회를 막는 Fail-Fast 역할이라 유지하는 게 좋고,
	// 잔액 비교는 아래 Withdraw 반환값(ok)을 체크하면 중복 검사를 깔끔하게 없앨 수 있음.
	// if sendAcc.Balance() < money {
	// 	return "잔액이 부족합니다.", false
	// }

	// [수정] Withdraw / Deposit 반환값(ok) 체크 및 입금 실패 시 출금 원복 방어 추가
	if reason, ok := sendAcc.Withdraw(money); !ok {
		return reason, false
	}
	if reason, ok := recvAcc.Deposit(money); !ok {
		_, _ = sendAcc.Deposit(money) // 반쪽 이체 방지용 원복
		return reason, false
	}
	// 이 지점에서 이체로그를 추가하는 메서드가 있으면 좋을거같네. 그러려면 transfer는 account/account.go에서 함수가 정의되어야겠지?
	// [정리] 맞음! history가 소문자(비공개)이므로 "이체출금"/"이체입금" 전용 로그를 남기려면
	// account 패키지에 Transfer(from, to *Account, amount int)를 두는 구조가 정석.

	return "이체가 완료되었습니다.", true
}
