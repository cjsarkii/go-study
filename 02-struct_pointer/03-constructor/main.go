// 패키지 레벨이란?? -> main() 바깥쪽 공간을 의미한다.
// 만약, 변수를 이 패키지 레벨에 둔다면 C에서 전역변수를 의미하는것과 같은 행위이다.
package main

import "fmt"

// 패딩 최적화 -> 8바이트 단위로 읽는걸 좋아하는 특성 활용 -> 큰것들부터
// 만약 어떤 변수가 15바이트를 차지한다고 하면 그 변수 다음엔 bool같은 1바이트 변수를 선언하는게 최적화인가??
type ServerConfig struct {
	Host   string //16(8+8)
	Port   uint16 //2
	Active bool   //1
}

// 앞에 New를 붙이는게 생성자 함수라는 걸 나타내는 관례인건가??
func NewServerConfig(host string, port uint16) (*ServerConfig, string, bool) {
	if host == "" {
		return nil, "호스트가 비어 있습니다.", false
	}

	if port == 0 {
		return nil, "포트는 1 이상이어야 합니다.", false
	}
	return &ServerConfig{
		Host:   host,
		Port:   port,
		Active: true, // 여기서 콤마는 필수인가??
	}, "", true
}

func NewServerConfigLocal(host string, port uint16) (*ServerConfig, string, bool) {
	if host == "" {
		return nil, "호스트가 비어 있습니다.", false
	}

	if port == 0 {
		return nil, "포트는 1 이상이어야 합니다.", false
	}

	cfg := ServerConfig{Host: host, Port: port, Active: true}
	return &cfg, "", true
}

func main() {
	fmt.Println("====================================== 테스트 1 ======================================")
	if cfg1, reason, ok := NewServerConfig("192.168.1.100", 0); ok {
		fmt.Printf("성공-> %v\n", cfg1) // cfg1 자체가 포인터라 출력결과는 성공-> &{} 이런식으로 나오는건가?
		fmt.Println("성공->", *cfg1)
	} else {
		println("실패->", reason)
	}

	fmt.Println("\n====================================== 테스트 2 ======================================")
	// 유효한 값으로 테스트 하기 때문에 if~else문 없이 진행
	cfg1, _, _ := NewServerConfig("192.168.1.10", 443)
	cfg2, _, _ := NewServerConfigLocal("192.168.1.20", 80)

	fmt.Printf("cfg1 -> [%p], %+v\n", cfg1, *cfg1)
	fmt.Printf("cfg2 -> [%p], %+v\n", cfg2, *cfg2)

	fmt.Println("\n====================================== 테스트 3 ======================================")
	// 이거는 너무 당연한거 아닌가..?? 인스턴스 내부에 들어가는 값이 같다고 해서 동일한 인스턴스가 있으니까
	// 새로 안만들지는 않을거아니야
	cfg1, _, _ = NewServerConfig("192.168.1.30", 3306)
	cfg2, _, _ = NewServerConfig("192.168.1.30", 3306)

	fmt.Printf("cfg1 -> [%p], %+v\n", cfg1, *cfg1)
	fmt.Printf("cfg2 -> [%p], %+v\n", cfg2, *cfg2)
	fmt.Println("같은 인스턴스인가? ->", cfg1 == cfg2)
}
