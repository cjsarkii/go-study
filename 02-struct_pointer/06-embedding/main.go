package main

import (
	"fmt"
	"unsafe"
)

// Go에서는 컴파일러가 패키지 전체를 먼저 스캔하기 때문에 C처럼 순서에 영향을 받지 않는다.
type Person struct {
	Name string
	Age  int
}

// 승격?? 상속??에 대한 개념이 뭔가 잘 와닿지가 않네. 무슨 의미를 가지는지 정확히 모르겠음.
// 확실하게 이해한건 같은 구조체를 2개 이상 써야할 때 각 구조체가 어디에서 사용되는지를
// 명확히 하기위해서 반드시 자료형?? 만 가지고 선언하지 않는다는거.
type NamedEmployee struct {
	Info Person
	Dept string
}

// 이런걸 '임베딩' 이라고 표현하는건가??
type Employee struct {
	Person
	Dept string
}

func main() {
	e, reason, ok := NewEmployee("홍길동", 30, "인프라팀")
	if !ok {
		fmt.Println("오류", reason)
		return
	}

	fmt.Println("================================== 테스트 1 ==================================")
	fmt.Println("e.Name ->", e.Name)
	fmt.Println("e.Person.Name ->", e.Person.Name)

	ok = e.HaveBirthday()
	if !ok {
		fmt.Println(ok, "구조체가 없습니다.")
		return
	}

	fmt.Println("e.Age:", e.Age)
	fmt.Println()

	// 메서드 이름이 겹치는 경우에는 자신이 정의된 부분까지만 정확하게 실행한다
	// 근데 이게 어떤 의미를 갖는거지?? 뭔가 좀 당연해 보이는데.. 충돌하는 상황이 생길수가 있나??
	// 벤 다이어그램으로 생각해보면 메서드명이 같더라도 포함관계때문에 충돌할 일이 없을거같은데
	// 애초에 각 함수에서 방어적으로 코드를 짰기때문에 호출이 안되는 경우는 없지않나??
	fmt.Println("================================== 테스트 2 ==================================")
	fmt.Println("e.Summary ->", e.Summary())
	fmt.Println("e.Person.Summary ->", e.Person.Summary())
	fmt.Println()

	fmt.Println("================================== 테스트 3 ==================================")
	fmt.Println("NamedEmployee ->", unsafe.Sizeof(NamedEmployee{}))
	fmt.Println("Employee ->", unsafe.Sizeof(Employee{}))
	fmt.Println("Person offset ->", unsafe.Offsetof(e.Person))
	fmt.Println("dept offset ->", unsafe.Offsetof(e.Dept))
	fmt.Println()

	fmt.Println("================================== 테스트 4 ==================================")
	test := Employee{Name: "김철수", Dept: "보안팀"}
	fmt.Println(test)
	// 응?? 오류없이 잘 나오는디..?? 입력이 없는건 0으로 잘 채워져서 터미널에 표시됨.
	// 어디까지 같은 필드인지 구분을 {}중괄호를 활용해서 표기해주는 방식으로 출력되는듯?
}

func NewEmployee(name string, age int, dept string) (*Employee, string, bool) {
	if name == "" {
		return nil, "이름을 입력해주세요.", false
	}

	if age <= 0 {
		return nil, "나이를 다시 입력하세요.", false
	}

	if dept == "" {
		return nil, "부서명을 입력해주세요.", false
	}

	return &Employee{
		// Person.Name: name 이런식으로는 안되나??
		Person: Person{
			Name: name,
			Age:  age,
		},
		Dept: dept,
	}, "", true
}

func (p *Person) Summary() string {
	if p == nil {
		return ""
	}

	return fmt.Sprintf("이름: %s (%d)세", p.Name, p.Age)
}

func (p *Person) HaveBirthday() bool {
	if p == nil {
		return false
	}

	p.Age++ // 포인터는 안되지만 값은 가능
	return true
}

func (e *Employee) Summary() string {
	if e == nil {
		return ""
	}

	return fmt.Sprintf("부서: [%s] %s", e.Dept, e.Person.Summary())
}
