# 공통 요청 판정

WebSocket 접속과 요청 한 건을 받아도 되는지 판정한다. Go는 사실만 적는다. 참·거짓 값은 모두 참이 정상이고, 값이 없으면 받지 않는다.

- `connection.authenticated`: 루프백 WS의 Bearer 토큰 또는 WSS의 인증서 URI SAN이 지금 유효한 인스턴스 한 개의 것으로 확인됐는지
- `connection.registered`: 이 연결에 `registered` 응답을 보냈고 그 뒤 등록을 해제하지 않았는지
- `connection.idle`: 이 요청보다 먼저 받은 요청에 모두 응답했는지
- `message.text`: 텍스트 프레임인지
- `message.size`: 메시지의 바이트 수
- `message.json`: 본문이 JSON 객체 한 건인지
- `message.type`, `message.version`: 본문에서 읽은 값
- `message.fields`: 해당 `type`의 v1 필드가 빠짐없이 있고 자료형이 맞는지
- `message.own`: `register`와 `unregister`의 `instance`, `publish`의 `publisher`가 인증된 인스턴스와 같은지. `ack`의 `publisher`는 원래 발행자이므로 `ack`에는 쓰지 않는다.

거절 사유는 여러 개가 함께 성립할 수 있다. 사안을 적은 순서가 알릴 사유의 우선순위다.

## tangdown:주제

- 이 문서는 `policy` 의 `Request` 이다

## tangdown:참조

- `비교` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `인증 확인` 은 {value: 맥락["connection"]["authenticated"]} 를 기준으로 하는 `비교`.`IsTrue` 쓰는 규칙이다
- `인증 미확인` 은 {value: 맥락["connection"]["authenticated"]} 를 기준으로 하는 `비교`.`IsNotTrue` 쓰는 규칙이다
- `텍스트 미확인` 은 {value: 맥락["message"]["text"]} 를 기준으로 하는 `비교`.`IsNotTrue` 쓰는 규칙이다
- `한도 안 아님` 은 {value: 맥락["message"]["size"], target: 1048576} 을 기준으로 하는 `비교`.`IsNotAtMost` 쓰는 규칙이다
- `객체 미확인` 은 {value: 맥락["message"]["json"]} 을 기준으로 하는 `비교`.`IsNotTrue` 쓰는 규칙이다
- `일 버전 아님` 은 {value: 맥락["message"]["version"], target: 1} 을 기준으로 하는 `비교`.`NotEquals` 쓰는 규칙이다
- `정한 종류 아님` 은 {value: 맥락["message"]["type"], list: ["register", "unregister", "publish", "ack"]} 를 기준으로 하는 `비교`.`IsNotIn` 쓰는 규칙이다
- `필드 미확인` 은 {value: 맥락["message"]["fields"]} 를 기준으로 하는 `비교`.`IsNotTrue` 쓰는 규칙이다
- `앞 요청 응답 미확인` 은 {value: 맥락["connection"]["idle"]} 을 기준으로 하는 `비교`.`IsNotTrue` 쓰는 규칙이다
- `등록 미확인` 은 {value: 맥락["connection"]["registered"]} 를 기준으로 하는 `비교`.`IsNotTrue` 쓰는 규칙이다
- `본인 미확인` 은 {value: 맥락["message"]["own"]} 을 기준으로 하는 `비교`.`IsNotTrue` 쓰는 규칙이다
- `등록 종류` 는 {value: 맥락["message"]["type"], target: "register"} 를 기준으로 하는 `비교`.`Equals` 쓰는 규칙이다
- `해제 종류` 는 {value: 맥락["message"]["type"], target: "unregister"} 를 기준으로 하는 `비교`.`Equals` 쓰는 규칙이다
- `발행 종류` 는 {value: 맥락["message"]["type"], target: "publish"} 를 기준으로 하는 `비교`.`Equals` 쓰는 규칙이다
- `확인 종류` 는 {value: 맥락["message"]["type"], target: "ack"} 를 기준으로 하는 `비교`.`Equals` 쓰는 규칙이다

## tangdown:사안

- `접속 허용` 의 경우에
  1. `인증 확인` 은 일반 규칙이다
- `인증 안 됨` 의 경우에
  1. `인증 미확인` 은 일반 규칙이다
- `텍스트 아님` 의 경우에
  1. `텍스트 미확인` 은 일반 규칙이다
- `크기 초과` 의 경우에
  1. `한도 안 아님` 은 일반 규칙이다
- `객체 아님` 의 경우에
  1. `객체 미확인` 은 일반 규칙이다
- `버전 다름` 의 경우에
  1. `일 버전 아님` 은 일반 규칙이다
- `모르는 종류` 의 경우에
  1. `정한 종류 아님` 은 일반 규칙이다
- `필드 오류` 의 경우에
  1. `필드 미확인` 은 일반 규칙이다
- `앞 요청 미응답` 의 경우에
  1. `앞 요청 응답 미확인` 은 일반 규칙이다
- `요청 받음` 의 경우에
  1. `인증 확인` 은 일반 규칙이다
  2. `텍스트 미확인` 은 예외 규칙이다
  3. `한도 안 아님` 은 예외 규칙이다
  4. `객체 미확인` 은 예외 규칙이다
  5. `일 버전 아님` 은 예외 규칙이다
  6. `정한 종류 아님` 은 예외 규칙이다
  7. `필드 미확인` 은 예외 규칙이다
  8. `앞 요청 응답 미확인` 은 예외 규칙이다
  9. `텍스트 미확인` 이면 `인증 확인` 무효다
  10. `한도 안 아님` 이면 `인증 확인` 무효다
  11. `객체 미확인` 이면 `인증 확인` 무효다
  12. `일 버전 아님` 이면 `인증 확인` 무효다
  13. `정한 종류 아님` 이면 `인증 확인` 무효다
  14. `필드 미확인` 이면 `인증 확인` 무효다
  15. `앞 요청 응답 미확인` 이면 `인증 확인` 무효다
- `등록 요청` 의 경우에
  1. `등록 종류` 는 일반 규칙이다
- `해제 요청` 의 경우에
  1. `해제 종류` 는 일반 규칙이다
- `발행 요청` 의 경우에
  1. `발행 종류` 는 일반 규칙이다
- `확인 요청` 의 경우에
  1. `확인 종류` 는 일반 규칙이다
- `등록 전 요청` 의 경우에
  1. `등록 미확인` 은 일반 규칙이다
- `본인 아님` 의 경우에
  1. `본인 미확인` 은 일반 규칙이다
