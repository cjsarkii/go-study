package main

import (
	"fmt"
)

type Book struct {
	Title string
	Price int
}

func main() {
	// 기존 map관련 내용 복습 -> map선언, 저장, 조회, 삭제
	books := make(map[string]Book)

	books["B01"] = Book{Title: "책1", Price: 15000}
	books["B02"] = Book{Title: "책2", Price: 20000}

	b, ok := books["B01"]
	if !ok {
		fmt.Println("찾는 책이 없습니다.")
		return
	}

	fmt.Println(b.Title, b.Price)
	b.Price += 15000

	// 값에 의한 복사(원본값은 변동 없음)
	fmt.Println(b.Price, "/", books["B01"].Price)

	delete(books, "B01")
	b, ok = books["B01"]

	fmt.Println("delete후 값:", b, ok)

	fmt.Println("========================================== map 안 쪽 데이터 바꾸기 ==========================================")
	// books["B01"].Price += 15000

	books["B01"] = Book{Title: "어려운 Go언어", Price: 28000}
	fmt.Printf("수정 전 -> B01: %+v\n", books["B01"])

	b, ok = books["B01"]
	if !ok {
		fmt.Println("찾는 책이 없습니다.")
		return
	}

	b.Price += 15000
	books["B01"] = b

	fmt.Printf("수정 후 -> B01: %+v\n", books["B01"])

	fmt.Println("========================================== 없는 키 수정 방어 확인 ==========================================")
	// map에 없는 key값을 조회하려 할 때
	fmt.Printf("B99 => %+v\n", books["B99"])
	b, ok = books["B99"]
	if !ok {
		// 이 시점에선 없는 key를 조회하더라도 길이가 2로 잘 나오는데
		fmt.Println("찾는 책이 없습니다.", len(books))
	}

	// b자체는 그냥 비어있는 구조체 하나 복사해오긴 하네. 근데 좀 이상하다. 왠지 모르겠는데 이질감이 드네??
	// "B99"라는 key값의 해시테이블은 없는데 어떻게 b가 만들어 지는거지?? 그니까 아예 "B99"라는 존재하지 않는 곳을
	// 그냥 임의로 하나 만들고 빈 구조체를 b에다가 던져주는 개념인가??
	b.Price += 15000

	// 그런상태에서 이런 과정을 거치게 되면 우리가 그냥 해시테이블 하나 선언해서 값 집어넣는거랑 마찬가지 행위
	books["B99"] = b
	fmt.Printf("B99: %+v\n", books["B99"])

	fmt.Println("========================================== map에 포인터를 저장하기 ==========================================")
	bookPtr := make(map[string]*Book)
	bookDic := []Book{
		{Title: "life", Price: 15000},
		{Title: "is", Price: 20000},
		{Title: "short", Price: 19000},
		{Title: "so", Price: 21000},
		{Title: "every", Price: 17000},
		{Title: "time", Price: 19000},
		{Title: "do", Price: 28000},
		{Title: "your", Price: 11000},
		{Title: "best", Price: 21000},
		{Title: "anything", Price: 25000},
	}

	for i := range bookDic {
		num := fmt.Sprintf("B-%d", i+1)

		// 물론 위에서 nil인 경우가 없게 만들어 뒀지만 실제 코드를 작성할때는 반드시 방어코드가 있어야한다.
		ptr := newBook(bookDic[i].Title, bookDic[i].Price)
		if ptr == nil {
			fmt.Println("nil포인터 발견")
			continue
		}

		bookPtr[num] = ptr
	}

	// i가 index가 아니라 map[string]에서 string에 해당되는 애들을 데려오는구나
	// 그냥 단순히 index랑 내용만 가져오고 싶으면 어떻게 해야하지?? 애초에 map은 index로 접근이 안되나??
	for i, v := range bookPtr {
		fmt.Printf("[%s]번 책 -> %+v\n", i, *v)
	}

	fmt.Println("========================================== 방어코드 작성해보기 ==========================================")
	// 포인터를 저장한 map에서 바로 값 바꿔보기
	bp, ok := bookPtr["B-1"]
	if !ok || bp == nil {
		fmt.Println("책이 없습니다.")
		return
	}

	// 사실 bookPtr이란 main변수에는 heap영역에 열려있는 map의 시작주소가 들어가있는거 아닐까??
	// 그런 상태에서 map의 각 인덱스에 해당하는 영역에는 B-1, B-2, ... 의 시작주소가 들어가있고
	// 다시 B-1, B-2, ... 가 가리키는 곳을 가보면 구조체들이 있는거지. 근데 위에서 우리가 고민했던
	// books같은 경우엔 연속적인 배열형태로 구조체들이 있는거고 bookPtr같은 경우엔 heap영역 여기저기에
	// 흩어져있지만 그 흩어져있는곳을 B-1, B-2, ... 들이 찌르고 있는 모습아닐까??
	bp.Price += 5000
	fmt.Println(*bp)

	// key 자체가 없는 경우?? 아예 "B-11" 이라는게 없는 경우?? 둘 중 뭐지??
	// 조건 순서를 바꿔서 실행해도 결과가 같음. 그러면 이건 comma, ok로 조회한 결과 값이
	// nil, false가 둘다 만족한다는 뜻인가??
	bp, ok = bookPtr["B-11"]
	if !ok {
		fmt.Println("ok == false")
	} else if bp == nil {
		fmt.Println("bp == nil")
	}

	// key는 있지만 값이 nil인 경우(여기서 B-11이 key값인가?? 아니면 "" -> 빈 문자열 이게 key값인가??)
	// 뭐가 어찌됐건 "B-11" 이라는 공간에다가 생성자 함수를 통해 값을 집어넣었는데 이때 생성자함수에서
	// return nil이 됐을거란 말이지?? 근데 또 생각해보면 생성자함수에서 먼저 들어오는 조건에 따라 nil을
	// 반환하고 바로 종료한단말이야?? 그러면 두번째 인자인 -15000은 안들어가고 그 자리에 0이 있는거 아닌가??
	bookPtr["B-11"] = newBook("", -15000)
	bp, ok = bookPtr["B-11"]
	if !ok {
		fmt.Println("ok == false")
	} else if bp == nil {
		fmt.Println("bp == nil")
	}

	fmt.Println("========================================== 매개변수로 맵 넘기기 ==========================================")
	booksTwo := make(map[string]*Book)

	ok = addBook(booksTwo, "BF-1", "정상1", 15000)
	if !ok {
		fmt.Println("책 추가 실패")
		return
	} else {
		fmt.Println("책 추가 성공")
	}

	ok = addBook(booksTwo, "BF-2", "정상2", 23000)
	if !ok {
		fmt.Println("책 추가 실패")
		return
	} else {
		fmt.Println("책 추가 성공")
	}

	// key값은 정상 생성?? 단지 그 key값에 nil이 있을뿐인가??
	// 아니구나 addBook을 통해 시도 한다고 생각해야겠네 -> code는 무사 통과, title에서 생성X. 이런흐름?
	ok = addBook(booksTwo, "BF-3", "", 8000)
	if !ok {
		fmt.Println("책 추가 실패")
		// return		이게 있으면 아래로 함수가 못내려가잖아..
	} else {
		fmt.Println("책 추가 성공")
	}

	// fmt.Println(len(booksTwo)) 		그래서 얘 값이 2가 나오는듯
	for k, v := range booksTwo {
		if v == nil {
			fmt.Println("nil발견!") // 그럼 v == nil인 경우는 정상적으로 key값이 생겼지만 내부에 nil이 있는 경우가 되어야하는데?
			continue
		}
		fmt.Println(k, v.Title, v.Price)
	}

	fmt.Println("========================================== 값 변경 함수 실행 테스트 ==========================================")
	// 성공하는 경우
	ok = updatePrice(booksTwo, "BF-1", 5000)

	// 실패하는 경우(없는 책 수정)
	ok = updatePrice(booksTwo, "BF-99", 6000)
	if !ok {
		fmt.Println("없는 책입니다.")
	}

	// 실패하는 경우(빈 제목) => 근데 빈 제목을 어떻게 증명해야하지??
	// 위쪽에서 "BF-3" 자체가 아예 안 만들어지던데...
	ok = updatePrice(booksTwo, "BF-3", 6000)
	if !ok {
		fmt.Println("빈 제목입니다..??")
	}

	// 실패하는 경우(음수 값)
	ok = updatePrice(booksTwo, "BF-2", -30000)
	if !ok {
		fmt.Println("값이 음수가 됐습니다.")
	}

	// 근데 이게 각 함수에서 bool값 하나만 가지고 return하니까 제대로 검증이 안되네
	// 이전에 함수파트에서 공부했던것처럼 다중반환으로 (bool, string) 해야 제대로 된 검증이 될 듯??
}

// 생성자함수 -> 앞에 new가 붙으면 관용적으로 생성자함수를 나타냄
// 대/소문자로 공개여부 결정(소문자는 내부에서만 활용)
func newBook(title string, price int) *Book {
	if title == "" || price < 0 {
		return nil
	}

	return &Book{
		Title: title,
		Price: price,
	}
}

func addBook(books map[string]*Book, code, title string, price int) bool {
	// 만약 title이 빈 문자열인지에 해단 검사를 newBook에서 하니까 addBook에 관련된 방어코드를 안 넣은거라면
	// price < 0 --> 이 검사는 왜 넣으라는거지?? code는 key값을 의미하는거 맞나?? 그럼 이 방어코드를 지났다는건
	// 적어도 key값은 생겼다고 봐도 되는건가??
	if books == nil || code == "" {
		return false
	}

	// if code == "" || title == "" {
	// 	return false
	// }

	// if price < 0 {
	// 	return false
	// }

	// 이 지점에서 만약 title == "" 라면 nil이 반환될텐데 그렇다면 위쪽에서 code는 무사히 내려왔으니
	// main에서 booksTwo[code]를 조회하면 안쪽에 nil이 들어가 있는건가?? 그니까 key값은 생겼지만 nil인 경우가 되는거지
	b := newBook(title, price)
	if b == nil {
		return false
	}

	books[code] = b
	return true
}

func updatePrice(books map[string]*Book, code string, delta int) bool {
	if books == nil || code == "" {
		return false
	}

	b, ok := books[code]
	// 마찬가지로 b == nil이라는건 key값은 있다는거고
	// ok == false라는건 key값 자체가 없다는 뜻인가??
	if b == nil || !ok {
		return false
	}

	// 만약 이 결과를 가지고 음수인지를 확인하는 코드를 짠다면 이미 음수가 된 시점의 값이
	// 덮어씌워지게 되버리지 않을까??
	// b.Price += delta

	// 일단 기존에 있는 값은 그대로 둔 상태로 결과부터 확인
	chk := b.Price + delta
	if chk < 0 {
		return false
	}

	// 음수가 아닌게 확실할 때만 덮어 쓴다음 return true
	b.Price = chk
	return true
}
