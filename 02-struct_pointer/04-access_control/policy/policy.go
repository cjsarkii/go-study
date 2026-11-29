// 변수명 머릿글자가 대/소문자임에 따라 외부패키지에서 가져다 쓸수있냐 없냐를 결정??

package policy

type AccessPolicy struct {
	ClientIP    string //16
	secretToken string //16
	internalID  uint64 //8
	Port        uint16 //2
	Active      bool   //1
}

func isValidToken(token string) bool {
	return len(token) >= 4
}

func NewAccessPolicy(ip string, port uint16, token string) (*AccessPolicy, string, bool) {
	if ip == "" {
		return nil, "IP 주소가 비어 있습니다.", false
	}

	if port == 0 {
		return nil, "포트는 1 이상이어야 합니다.", false
	}

	if !isValidToken(token) {
		return nil, "토큰은 4글자 이상이어야 합니다.", false
	}

	return &AccessPolicy{
		ClientIP:    ip,
		Port:        port,
		internalID:  1001,
		Active:      true,
		secretToken: token,
	}, "", true
}

func GetMaskedToken(p *AccessPolicy) (string, bool) {
	// secretToken의 자료형이 string이라서 len함수에 넣으면 몇글자인지 나오는거는 OK
	// 생성자 함수에서 토큰검사가 있는데 한번더 검사하는 이유가 있나?? 방어적인 성격??
	// 생성자 함수를 안거치고 GetMaskedToken함수를 실행할 경우를 대비??
	if p == nil || len(p.secretToken) < 2 {
		return "", false
	}

	return p.secretToken[:2] + "****", true
}

func GetInternalID(p *AccessPolicy) (uint64, bool) {
	if p == nil {
		return 0, false
	}
	return p.internalID, true
}
