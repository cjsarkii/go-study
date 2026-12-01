package main

import "fmt"

type Book struct {
	Title string
	Price int
}

func main() {
	// nilMap이라는 변수자체는 만들어짐 -> size: 8B, 다만 값이 nil
	var nilMap map[string]*Book

	// fmt.Println(unsafe.Sizeof(nilMap))
	// fmt.Printf("%p\n", nilMap)	=> 검증완료

	fmt.Println("===================================== nil 맵 방어 테스트 =====================================")
	reason, ok := addBook(nilMap, "B-0", "nil테스트", 1000)
	if !ok {
		fmt.Println(reason)
	} else {
		fmt.Println(reason)
	}

	fmt.Println("===================================== 정상 맵과 addBook함수 테스트 =====================================")
	books := make(map[string]*Book) // 이때는 runtime.zerobase라는 nil과 다른 실제 존재하는 주소값이 들어가있음(맞나??)

	reason, ok = addBook(books, "B-1", "Go 입문", 15000)
	if !ok {
		fmt.Println(reason)
	} else {
		fmt.Println(reason)
	}
	reason, ok = addBook(books, "B-2", "C 포인터", 20000)
	if !ok {
		fmt.Println(reason)
	} else {
		fmt.Println(reason)
	}
	reason, ok = addBook(books, "", "코드없음", 10000)
	if !ok {
		fmt.Println(reason)
	} else {
		fmt.Println(reason)
	}
	reason, ok = addBook(books, "B-3", "", 8000)
	if !ok {
		fmt.Println(reason)
	} else {
		fmt.Println(reason)
	}
	// 근데 이렇게 해놓고 보니까 굳이 bool이 필요한가?? 싶기도 하네..?? ok값이 의미를 가지려면 각 값에 따른 행위가 지정되어야 하는데
	// 어차피 string으로 어떤 오류인지 출력하는게 끝아닌가??

	fmt.Println("len(books):", len(books))

	fmt.Println("===================================== map에 강제 nil 주입 테스트 =====================================")
	books["B-ERR"] = nil
	fmt.Println("len(books):", len(books))

	fmt.Println("===================================== updatePrice 함수 테스트 =====================================")
	// ok값 사용 없이 reason만 써서 해도 문제 없을 듯??
	reason, _ = updatePrice(books, "B-1", 5000)
	fmt.Println(reason)
	reason, _ = updatePrice(books, "B-99", 5000)
	fmt.Println(reason)
	reason, _ = updatePrice(books, "B-ERR", 5000)
	fmt.Println(reason)
	reason, _ = updatePrice(books, "B-2", -30000)
	fmt.Println(reason)

	fmt.Println("===================================== 전체 map순회, 출력 =====================================")
	for k, v := range books {
		if v == nil {
			fmt.Println("nil발견!")
			continue
		}
		fmt.Println(k, v.Title, v.Price)
	}
}

// 좀 더 자세하게 오류 내용을 출력하고 싶다면 여기서도 반환값이 (string, bool, *Book) 되어야 하지 않을까?
func newBook(title string, price int) *Book {
	if title == "" || price < 0 {
		return nil
	}

	return &Book{
		Title: title,
		Price: price,
	}
}

func addBook(books map[string]*Book, code, title string, price int) (string, bool) {
	if books == nil {
		return "map주소가 nil입니다.", false
	}

	if code == "" {
		return "책 코드가 비어있습니다.", false
	}

	bp := newBook(title, price)
	if bp == nil {
		return "유효하지 않은 책 정보입니다.", false
	}

	books[code] = bp

	msg := fmt.Sprintf("책 추가 완료 -> 품명: [%s], 가격: [%d]", title, price)
	return msg, true
}

func updatePrice(books map[string]*Book, code string, delta int) (string, bool) {
	if books == nil {
		return "map주소가 nil입니다.", false
	}

	// code == "" 인 경우는 고려하지 않아도 상관없나??
	// 어차피 map을 조회할때 ok값이 false로 나올테니까 그거로 해결??
	b, ok := books[code]
	if !ok {
		return "존재하지 않는 코드입니다.", false
	}

	// 그니까 map에 code값이 존재하면서 거기에 저장된 주소값이 nil인 경우가 있나??
	if b == nil {
		return "손상된 데이터(nil)입니다.", false
	}

	// if문 안에서 변수를 선언하고 검사까지 진행하는게 go스타일
	// 어차피 if문에서 선언한 변수는 해당 분기가 끝나면 사라진다.
	if chk := b.Price + delta; chk < 0 {
		return "가격은 0 미만일 수 없습니다.", false
	} else {
		b.Price = chk
		return "가격 수정 성공", true // 모든게 정상 통과 된 경우
	}
}
