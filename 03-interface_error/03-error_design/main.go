package main

import (
	"errors"
	"fmt"
)

// 센티널 에러라고 부름
var (
	// [정리] Buy와 Reserve가 함께 쓰는 공용 센티널 에러이므로 중립적인 문구로 변경
	ErrInvalidQty = errors.New("수량은 1 이상이어야 합니다")
	ErrOutOfStock = errors.New("재고가 부족합니다")
)

type Book struct {
	Title string
	Stock int
}

type OutOfStockError struct {
	Title     string
	Available int
	Requested int
}

func main() {
	fmt.Println("======================================== Step 1 ========================================")
	// 하나의 구조체만 선언해서 비교해보면 되는건가??
	book := Book{Title: "어려운 Go", Stock: 5} // [정리] 단일 구조체이므로 단수형 book 사용
	// qty := make([]int, 0, 3)
	// qty = append(qty, 2, -1, 10)

	qty := [3]int{2, -1, 10}

	// fmt.Println(qty)
	for _, v := range qty {
		// [수정] 먼저 err != nil로 에러를 확실히 거르고, switch + default로 예상치 못한 에러가 "성공"으로 빠지는 버그 차단
		if err := book.Buy(v); err != nil {
			switch err {
			case ErrInvalidQty:
				fmt.Printf("[입력 오류] %v (입력 수량: %d)\n", err, v)
			case ErrOutOfStock:
				fmt.Printf("[재고 알림] %v (현재 재고: %d, 요청: %d)\n", err, book.Stock, v)
			default:
				fmt.Println("[알 수 없는 오류]", err)
			}
			continue
		}

		fmt.Printf("성공 -> 구매수량: [%d개], 남은수량: [%d개]\n", v, book.Stock)
	}

	fmt.Println("\n======================================== Step 2 ========================================")
	// 수량 임의 조정
	book.Stock = 5

	// errors.Is 를 안쓴 경우
	for _, v := range qty {
		if err := OrderBook(&book, v); err != nil {
			switch err {
			case ErrInvalidQty:
				fmt.Printf("[입력 오류] %v (입력 수량: %d)\n", err, v) // [수정] \n 위치 오타 교정
			case ErrOutOfStock:
				fmt.Printf("[재고 알림] %v (현재 재고: %d, 요청: %d)\n", err, book.Stock, v)
			default:
				fmt.Println("[알 수 없는 오류]", err) // [정리] 띄어쓰기 통일
			}
			continue
		}
		fmt.Printf("성공 -> 구매수량: [%d개], 남은수량: [%d개]\n", v, book.Stock)
	}
	fmt.Println()

	// 수량 임의 조정
	book.Stock = 5
	// errors.Is 를 쓴 경우
	for _, v := range qty {
		if err := OrderBook(&book, v); err != nil {
			// errors.Is 를 쓰는경우(앞에 err와 합쳐서 사용해야 하는경우 -> C 연결리스트와 비슷) switch의 조건 없이 사용!!
			switch {
			// OrderBook이 반환해준 err에 우리가 앞에 지정해둔 일종의 에러 매크로상수와 함께 출력해주는건가??
			case errors.Is(err, ErrInvalidQty):
				fmt.Printf("[입력 오류] %v (입력 수량: %d)\n", err, v) // [정리] 분기 구분이 한눈에 보이도록 태그 유지
			case errors.Is(err, ErrOutOfStock):
				fmt.Printf("[재고 알림] %v (현재 재고: %d, 요청: %d)\n", err, book.Stock, v) // [정리]
			default:
				fmt.Println("[알 수 없는 오류]", err) // [정리]
			}
			continue
		}
		fmt.Printf("성공 -> 구매수량: [%d개], 남은수량: [%d개]\n", v, book.Stock)
	}

	fmt.Println("\n======================================== Step 3 ========================================")
	book.Stock = 5

	for _, v := range qty {
		if err := ReserveBook(&book, v); err != nil {
			var stockErr *OutOfStockError
			switch {
			case errors.Is(err, ErrInvalidQty):
				fmt.Printf("[입력 오류] %v (입력 수량: %d)\n", err, v)
			case errors.As(err, &stockErr):
				// ReserveBook함수가 반환해주는 err은 그냥 연결리스트 처럼 주소값을 따라가면서 적혀있는걸 단순히 출력해주는건가??
				// 이런식으로 하는거 맞나 모르겠네
				// [정리] fmt의 %v는 error 인터페이스를 받으면 자동으로 Error()를 호출하므로 err만 넘기면 됨
				fmt.Printf("[재고 부족] %v, 부족한 수량: %d\n", err, stockErr.Requested-stockErr.Available)
			default:
				fmt.Println("[알 수 없는 오류]", err)
			}
			continue
		}
		// 기존에 정해둔 에러상수(뭐라고 불러야할지 모르겠어)가 구매에 초점이 맞춰져있어서 b.Reserve가 에러상수를 찾더라도
		// 구매 수량은 1 이상이어야 한다고 출력되는 문제가 있음!!
		fmt.Printf("성공 -> 예약수량: [%d개], 남은수량: [%d개]\n", v, book.Stock)
	}
}

func (b *Book) Buy(qty int) error {
	if b == nil {
		return errors.New("책 정보가 nil입니다") // [정리]
	}

	if qty <= 0 {
		return ErrInvalidQty
	}

	if b.Stock < qty {
		return ErrOutOfStock
	}

	b.Stock -= qty
	return nil
}

func OrderBook(b *Book, qty int) error {
	if b == nil {
		return errors.New("책 정보가 nil입니다")
	}
	// OrderBook함수가 정상적으로 작동한다면 b.Buy메서드에서 수량은 정상적으로 감소됨
	if err := b.Buy(qty); err != nil {
		return fmt.Errorf("주문 처리 실패(%s): %w", b.Title, err)
	}

	return nil
}
func (e *OutOfStockError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("책명(\"%s\") -> 현재: (%d), 요청: (%d)", e.Title, e.Available, e.Requested)
}

func (b *Book) Reserve(qty int) error {
	if b == nil {
		return errors.New("책 정보가 nil입니다")
	}

	if qty <= 0 {
		return ErrInvalidQty
	}

	if b.Stock < qty {
		return &OutOfStockError{
			Title:     b.Title,
			Available: b.Stock,
			Requested: qty,
		}
	}

	b.Stock -= qty
	return nil
}

func ReserveBook(b *Book, qty int) error {
	if b == nil {
		return errors.New("책 정보가 nil입니다")
	}

	// 여기서 OutOfStockError의 주소를 돌려주는지 그냥 에러상수를 돌려주는지 구분해서 반환해야하나??
	// 만약에 b.Reserve가 OutOfStockError의 주소를 반환하면 어떻게 되는거지??
	// 예약 처리 실패: 'OutOfStockError의 주소' -> 이렇게 랩핑돼서 반환되는건가?? 이건 말이 안되는데
	if err := b.Reserve(qty); err != nil {
		return fmt.Errorf("예약 처리 실패: %w", err)
	}
	return nil
}
