# 02-struct_pointer-account

`02-struct_pointer` 대단원에서 학습한 패키지 분리, 접근 제어(캡슐화), 생성자, 포인터 리시버 메서드, 슬라이스 방어적 복사, 포인터 맵을 통합 적용한 시나리오 실행형 은행 계좌 관리 실습

## 디렉토리 구조

```text
02-struct_pointer-account/
├── main.go              # 여러 계좌 관리(포인터 맵), 개설·해지·이체 로직 및 전체 시나리오 출력
└── account/
    └── account.go       # 단일 계좌(Account) 캡슐화, 생성자, 입출금·이력 조회 메서드 (fmt 출력 금지)
```