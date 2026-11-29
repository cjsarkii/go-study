// 슬라이스에 구조체 집어넣기

package main

import (
	"fmt"
	"unsafe"
)

type Book struct {
	Title string
	Price int
}

func main() {
	books := []Book{
		{Title: "어우 헷갈려", Price: 10000},
		{Title: "왤케 어렵냐", Price: 15000},
		{Title: "이런식으로", Price: 20000},
		{Title: "하는거 맞지??", Price: 25000},
	} // 끝에는 반드시 ,붙여주기

	fmt.Println(unsafe.Sizeof(Book{}))
	fmt.Println(unsafe.Sizeof(books))
	fmt.Println(len(books), cap(books))

	books = append(books, Book{Title: "추가해보자~", Price: 30000})
	fmt.Println(unsafe.Sizeof(Book{}))
	fmt.Println(unsafe.Sizeof(books))
	fmt.Println(len(books), cap(books))

	fmt.Println(books[0])

	for i, b := range books {
		fmt.Println("번호:", i+1, b)
	}

	for i := range books {
		fmt.Println(books[i].Title, books[i].Price)
	}

	fmt.Println("==================================== 값 바꾸기(안되는경우) ====================================")
	for _, b := range books {
		// 내 생각에 이 행위는 books를 직접 가져오는게 아니야. _(언더바)는 books의 인덱스를 담당하고
		// b가 해당하는 인덱스의 단독 슬라이스를 담당하게 되는듯. 즉 이 반복문이 의미하는건 books라는
		// 연속된 슬라이스의 배열에서 인덱스에 해당하는 단독 슬라이스만 복사해서 b에다가 집어넣는 행위
		b.Price += 1000
	}

	for i := range books {
		fmt.Println(books[i].Price)
	}

	fmt.Println("==================================== 값 바꾸기(되는경우) ====================================")
	reason, ok := raisePrice(books, 5000)
	if !ok {
		fmt.Println(reason)
		return
	}

	for _, b := range books {
		fmt.Println(b.Price)
	}

	fmt.Println("==================================== newBook함수 확인 ====================================")
	fmt.Println("책추가 >>>")
	nb, ok := newBook("어렵다 어려워~~", 25000)
	if !ok {
		fmt.Println("매개변수를 확인하세요")
		return
	}

	// newBook 함수 검증
	books = append(books, *nb)

	for i := range books {
		fmt.Println(books[i].Title, books[i].Price)
	}
	fmt.Println()
	// 얘는 자료형이 안맞아서 안되는건가??
	// reason, ok = raisePricePtr(books, 7000)

	fmt.Println("==================================== 포인터를 전달해서 값 바꿔보기 ====================================")
	var ptrBooks []*Book

	fmt.Println("새로운 책 추가 >>>")

	for i := range 4 {
		msg := fmt.Sprintf("새로운 책[%d]", i+1)

		nb, ok = newBook(msg, 10000*(i+1))
		if !ok {
			fmt.Println("매개변수를 확인하세요")
			continue
		}

		ptrBooks = append(ptrBooks, nb)
		fmt.Println(ptrBooks[i].Title, ptrBooks[i].Price)
	}

	reason, ok = raisePricePtr(ptrBooks, 5000)
	if !ok {
		fmt.Println(reason)
		return
	}

	fmt.Println()
	fmt.Println(reason)
	for i := range ptrBooks {
		fmt.Println(ptrBooks[i].Title, ptrBooks[i].Price)
	}

	fmt.Println("==================================== nil방어 확인해보기 ====================================")
	ptrBooks = append(ptrBooks, nil)

	reason, ok = raisePricePtr(ptrBooks, 5000)
	if !ok {
		fmt.Println(reason)
		return
	}

	fmt.Println(reason)
	for i := range ptrBooks {
		if ptrBooks[i] == nil {
			fmt.Println("nil발생 index ->", i)
			continue
		}
		fmt.Println(ptrBooks[i].Title, ptrBooks[i].Price)
	}
}

func raisePrice(books []Book, delta int) (string, bool) {
	if len(books) == 0 {
		return "슬라이스가 없습니다.", false
	}

	if delta <= 0 {
		return "증가금액은 0보다 커야 합니다.", false
	}

	for i := range books {
		books[i].Price += delta
	}

	return "", true
}

func newBook(title string, price int) (*Book, bool) {
	if title == "" {
		return nil, false
	}

	if price <= 0 {
		return nil, false
	}

	return &Book{
		Title: title,
		Price: price,
	}, true
}

func raisePricePtr(books []*Book, delta int) (string, bool) {
	if len(books) == 0 {
		return "데이터가 없습니다.", false
	}

	if delta <= 0 {
		return "0보다 큰 금액을 입력하세요.", false
	}

	errCnt := 0
	for _, b := range books {
		if b == nil {
			errCnt++
			continue
		}

		b.Price += delta
	}

	return fmt.Sprintf("nil건수: [%d]", errCnt), true
}
