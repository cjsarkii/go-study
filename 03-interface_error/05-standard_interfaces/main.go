package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type Book struct {
	Title string
	Price int
}

type Person struct {
	Name string
	Age  int
}

type MemoryWriter struct {
	buf     []byte
	readIdx int
}

func main() {
	book := Book{Title: "Go 입문", Price: 25000}
	person := Person{Name: "홍길동", Age: 28}

	// 질문 1. Error(), String() 이런것들은 Go에서 기본적으로 제공하는 메서드인가?? 내가 정확히 이해를 못하고
	// 쓰고있는듯 이걸 우리가 메서드로 설정해주는 행위가 기본 작동을 안시키고 내가 정한작동으로 덮어씌우는 행위인가??
	// [정리] 기본 메서드를 덮어쓰는 게 아님. fmt 패키지가 "String() string이 있으면 그걸 부르고, 없으면 기본 포맷으로 출력"하도록
	//        약속해 둔 표준 인터페이스(fmt.Stringer)에 내 메서드를 등록하는 구조임.

	// 질문 2. 이전에 배운걸 다시 정리해보자면 어떤 메서드를 호출할 때 Go라는 언어가 내부적으로 어떻게 작동하는지 설명을 들었는데
	// 포인터 메서드는 파라미터로 값형식, 포인터형식 둘다 가능 ==> 왜냐하면 값을 넘기더라도 main에서 선언된 슬라이스의 위치를 알기때문에..??
	// 이 부분에 대해서 다시한번 설명을 봐야할 거 같아.
	// [정리] 1) 직접 호출(person.String()): 스택에 주소가 있는 구조체 변수라 컴파일러가 (&person).String()으로 자동 변환해 줌.
	//        2) 인터페이스 전달(fmt.Println(person)): 값 복사본이 any에 들어가 원본 주소를 모르므로, 값 타입 Person의 메서드 셋에는
	//           포인터 리시버 String()이 아예 포함되지 않음 -> 그래서 fmt.Println(person)은 기본 포맷 {홍길동 28}로 출력됨.

	// 지금 학습파트에서 패키지레벨에 정의해둔 Book구조체로 예를들어 보자면
	// 값 메서드: 호출 ==> 파라미터 판단(1. 값 / 2. 포인터) ==> 값인 경우 ==> 메서드로 들어갈 때 any타입(16B)에다가 정보저장 ==> main.Book + main의 슬라이스 주소값??
	// 														==> 포인터인 경우 ==> any타입(16B) ==> *main.Book + 그냥 전달받은 주소값
	// [정리] book/person은 슬라이스가 아니라 구조체! 값(book)을 any에 넘기면 main 원본 주소가 아니라 "복사본의 주소"가 data에 들어감.

	// 포인터 메서드: 호출 ==> 파라미터 판단(1. 값 / 2. 포인터) ==> 아니 근데 이렇게 보니까 뭐가 다른거지..?? 내가 지금 앞에 내용을 까먹었나봐..
	// [정리] 차이점: 값 리시버(Book)는 값/포인터 모두 Stringer 만족, 포인터 리시버(*Person)는 포인터(&person)만 Stringer 만족!

	// 1. 슬라이스 -> [정리] 구조체 값 전달
	fmt.Println("1. 값 전달:", book, "|", person)
	fmt.Println()

	// 2. 슬라이스.메서드 -> [정리] 구조체 직접 메서드 호출 (person.String()은 컴파일러가 (&person).String()으로 변환)
	fmt.Println("2. 직접 호출:", book.String(), "|", person.String())
	fmt.Println()

	// 3. 주소값(포인터 형식) ==> 여기서 &book.String(), &person.String() 이런 방식은 안되던데 왜그런거지??
	// [정리] 연산자 우선순위 때문에 &(book.String())으로 해석되어 임시 반환값의 주소를 구하려다 에러. (&book).String()으로 괄호 필요.
	fmt.Println("3. 포인터 전달:", &book, "|", &person)
	fmt.Println()

	// [수정] 4. nil 포인터 전달: typed nil 상태의 *Person이 fmt.Stringer로 들어갈 때 p == nil 방어 동작 확인
	var nilPerson *Person
	fmt.Println("4. nil 포인터 전달:", nilPerson)

	fmt.Println("==================================== Write ====================================")
	var mw MemoryWriter
	n, err := fmt.Fprintln(&mw, book)
	if err != nil {
		fmt.Println(err)
	} else {
		// %s로 mv를 찍어보는것과 string(mw.buf)의 작동방식 차이가 뭐지??
		fmt.Printf("기록된 바이트 수: [%d], 내용: [%s]", n, mw.buf)
		fmt.Println(string(mw.buf))
	}

	fmt.Println("==================================== io.Writer(출력대상 갈아끼우기) ====================================")
	// WriteBook의 os.Stdout을 통해 터미널 로그로 직접 출력??
	// [정리] 맞음! os.Stdout(*os.File)의 Write()가 내부적으로 OS의 stdout(fd 1) 쓰기를 호출해 터미널에 출력됨.
	if n, err := WriteBook(os.Stdout, book); err != nil { // [수정] if 초기화문으로 err 검사 습관 유지
		fmt.Println("터미널 출력 실패:", err)
	} else {
		fmt.Printf("터미널 기록 바이트 수: [%d]\n", n)
	}
	fmt.Println()

	// mw2에다가 출력했기때문에 터미널엔 나오면 안됨 ==> 확인완료
	var mw2 MemoryWriter
	if n, err := WriteBook(&mw2, book); err != nil { // [수정]
		fmt.Println("메모리 기록 실패:", err)
	} else {
		fmt.Printf("메모리 기록 바이트 수: [%d]\n", n)
	}

	// 실제 출력되는 시점
	fmt.Printf("%s", mw2.buf)    // ==> 이거는 저장되어있는 곳에서 직접 출력
	fmt.Println(string(mw2.buf)) // ==> 이거는 한번 복사하고 복사본 출력

	// [수정] nil io.Writer 방어 테스트 추가
	if _, err := WriteBook(nil, book); err != nil {
		fmt.Println("nil 테스트 실패(의도된 동작):", err)
	}

	fmt.Println("==================================== io.Reader 실습 ====================================")
	// 문자열 ==> 터미널
	r1 := strings.NewReader("Hello io.Reader!\n")
	if written, err := io.Copy(os.Stdout, r1); err != nil {
		fmt.Println("io.Copy 실패:", err)
	} else {
		fmt.Println("복사한 바이트 수:", written)
	}
	fmt.Println()

	// 문자열 ==> 내 메모리 버퍼
	r2 := strings.NewReader("Go 표준 인터페이스 연결 테스트\n")
	var mw3 MemoryWriter
	if written, err := io.Copy(&mw3, r2); err != nil { // io.Copy지점에서는 터미널에 출력되면 안됨
		fmt.Println("io. Copy 실패:", err)
	} else {
		fmt.Println("복사한 바이트 수:", written)
		fmt.Printf("내용: %s", mw3.buf)
	}

	// 두번째 루프 ==> strings.NewReader가 반환해주는게 단순히 입력받은 문자열 뿐만아니라 어디서부터 해야하는지 오프셋까지 쥐어서 들려보냄
	// 그렇다면 첫번째 루프에서 이미 EOF(파일의 끝)까지 다 읽어서 written == 0이된건 확인함. 그러나 err == nil이 되지는 않음. ==> 그래서 else분기로 진입함
	// [정리] r2.Read 내부에서는 io.EOF가 반환되지만, io.Copy가 io.EOF를 "정상 종료"로 처리해 최종 반환은 (0, nil)이 됨.
	//        즉, err != nil이 거짓(err == nil)이어서 else 분기로 진입한 것!
	if written, err := io.Copy(&mw3, r2); err != nil {
		fmt.Println("io.Copy 실패:", err) // [수정] 공백 오타 정리
	} else {
		fmt.Println("복사한 바이트 수:", written)
		fmt.Printf("내용: %s", mw3.buf)
	}

	fmt.Println()

	fmt.Println("==================================== Read메서드 실습 ====================================")
	var mw4 MemoryWriter
	r3 := strings.NewReader("ABCDEFGHIJ")
	if written, err := io.Copy(&mw4, r3); err != nil {
		fmt.Println("io.Copy 실패:", err)
	} else {
		fmt.Println("복사한 바이트 수:", written)
		fmt.Printf("내용: %s\n", mw4.buf)
	}

	var mw5 MemoryWriter
	if n, err := fmt.Fprintf(&mw5, "Hello Go lang"); err != nil {
		fmt.Println("fmt.Fprintf 실패:", err)
	} else {
		fmt.Println("성공(바이트 수):", n)
		fmt.Printf("내용: %s", mw5.buf)
	}

	fmt.Println()
	tmp := make([]byte, 4)
	idx := 0
	for {
		n, err := mw5.Read(tmp) // [수정] 변수 선언을 빼서 아래 if문들을 Guard Clause로 단순화
		if errors.Is(err, io.EOF) {
			fmt.Println("읽기완료(io.EOF)")
			break
		}
		if err != nil {
			fmt.Println(err)
			break
		}

		idx++
		fmt.Printf("루프 [%d] ==> 읽은 바이트 수: [%d], 내용: [%s], 원본 인덱스: [%d]\n", idx, n, tmp[:n], mw5.readIdx)
	}

	fmt.Println("==================================== ReadWriter메서드 실습 ====================================")
	// 변수를 이런식으로 선언하고 초기화를 해줄수도 있는거구나?
	// 이렇게 선언한 rw가 가지는 의미는 어떻게 되는거지?? 그냥 mv4에 있는 문자열을 rw에 담는행위 인가??
	// [정리] 문자열을 복사하는 게 아니라, 16B 인터페이스 상자 {tab(Read/Write 함수 테이블), data(&mw4 원본 주소)}를 만드는 것.
	var rw io.ReadWriter = &mw4

	// 사실 io.Writer사용 이라는 표현을 잘 모르겠어. 무슨 의미인지..
	// 그냥 fmt.Fprint를 쓸수있다는게 rw가 io.ReadWriter인터페이스를 둘다 가지고 있기때문에 그런건가??
	// [정리] 맞음! rw는 Write와 Read를 둘 다 가진 인터페이스이므로, io.Writer 자리(fmt.Fprint)와 io.Reader 자리(io.Copy) 모두 들어갈 수 있음.
	if n, err := fmt.Fprint(rw, "_END\n"); err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("추가 기록 바이트 수: [%d]\n", n) // [수정] else 분기에서는 err가 항상 nil이므로 n만 출력, %s(rw)의 %!s(int=0) 깨짐 제거
	}
	fmt.Println()

	// 감이 아예 안온다. 제시해준 실습미션에 나와있는대로 따라서 해보는게 전부네..
	if written, err := io.Copy(os.Stdout, rw); err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("터미널 복사 완료 바이트 수: [%d]\n", written) // [수정]
	}

}

// 값 리시버
func (b Book) String() string {
	return fmt.Sprintf("%s (%d원)", b.Title, b.Price)
}

// 포인터 리시버
func (p *Person) String() string {
	if p == nil {
		return "<nil Person>"
	}

	return fmt.Sprintf("%s (%d세)", p.Name, p.Age)
}

func (w *MemoryWriter) Write(p []byte) (int, error) {
	if w == nil {
		return 0, errors.New("nil MemoryWriter 입니다") // [수정] 에러 발생 위치 구분
	}

	w.buf = append(w.buf, p...)
	return len(p), nil
}

// 이 함수랑 Write메서드랑은 어떤 관계인거지??
// 앞에서 배웠던 Error(), String() 이 2개는 Go컴파일러 작동방식과 관계가 있던거 아니었나??
// Write라는 메서드는 결국 MemoryWriter구조체로 선언된 어떤 변수에 대한 메서드라는 뜻 아니야??
// [정리] Error(), String(), Write() 모두 컴파일러 마법이 아니라 표준 라이브러리(fmt 등)가 인터페이스 함수 포인터 테이블을 통해 호출하는 일반 메서드임.
//
//	호출 흐름: WriteBook(w, b) -> fmt.Fprintln(w, b) -> w.Write(바이트배열)
//	w에 os.Stdout을 넣으면 (*os.File).Write가, &mw2를 넣으면 (*MemoryWriter).Write가 실행됨.
func WriteBook(w io.Writer, b Book) (int, error) {
	if w == nil {
		return 0, errors.New("nil io.Writer 입니다") // [수정] 에러 발생 위치 구분
	}

	return fmt.Fprintln(w, b) // [수정] 이 지점에서 Fprintln을 썼기때문에 마지막에 개행문자('\n')추가 후 (n, err) 바로 반환
}

func (w *MemoryWriter) Read(p []byte) (int, error) {
	// 그니까 MemoryWriter구조체의 메서드를 하나 추가한 행위인거지??
	// [정리] 맞음! Read([]byte) (int, error)를 추가했기 때문에 *MemoryWriter는 이제 io.Writer와 io.Reader를 둘 다 만족함.
	if w == nil {
		return 0, errors.New("nil MemoryWriter입니다") // [수정] 오타(Memoy -> Memory) 수정
	}

	if w.readIdx >= len(w.buf) {
		return 0, io.EOF
	}

	n := copy(p, w.buf[w.readIdx:])
	w.readIdx += n
	return n, nil
}
