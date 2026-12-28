---
title: "컴포넌트"
description: "모든 FluidUI 컴포넌트의 이미지, 예제 및 API를 살펴봅니다."
slug: "experimental/fluidui/reference/components"
sourcePath: "experimental/fluidui/reference/components/index.md"
---

모든 컴포넌트는 `github.com/wailsapp/wails/v3/pkg/fluidui` 패키지에 있으며 어떤 스킨에서도 올바르게 표시됩니다. 각 페이지에서는 컴포넌트의 실행 모습, 이를 만든 Go 코드 및 API를 보여 줍니다. 모든 컴포넌트를 한 번에 보려면 [컴포넌트 갤러리](/experimental/fluidui/components/)를 만드세요.

## 동작

@cards{cols="3"}
[버튼](/experimental/fluidui/reference/components/button/)
![기본, 보조, 윤곽선, 고스트, 삭제, 색상 텍스트로 표시된 링크, 흐리게 표시된 비활성 버튼까지 총 7개의 버튼이 있고, 그 아래에는 아이콘이 있는 버튼 행과 버튼을 누른 횟수를 나타내는 문구가 있습니다](/assets/fluidui/reference/button-dark.webp?theme=dark)
![기본, 보조, 윤곽선, 고스트, 삭제, 색상 텍스트로 표시된 링크, 흐리게 표시된 비활성 버튼까지 총 7개의 버튼이 있고, 그 아래에는 아이콘이 있는 버튼 행과 버튼을 누른 횟수를 나타내는 문구가 있습니다](/assets/fluidui/reference/button-light.webp?theme=light)
---
[버튼 그룹](/experimental/fluidui/reference/components/button-group/)
![얇은 구분선으로 나뉜 목록, 그리드 및 보드라는 3개의 보조 버튼이 하나의 행으로 연결되어 있고, 확대/축소 레이블과 아이콘만 있는 버튼 2개가 포함된 두 번째 연결 그룹 및 레이아웃을 선택하라는 문구가 있습니다](/assets/fluidui/reference/button-group-dark.webp?theme=dark)
![얇은 구분선으로 나뉜 목록, 그리드 및 보드라는 3개의 보조 버튼이 하나의 행으로 연결되어 있고, 확대/축소 레이블과 아이콘만 있는 버튼 2개가 포함된 두 번째 연결 그룹 및 레이아웃을 선택하라는 문구가 있습니다](/assets/fluidui/reference/button-group-light.webp?theme=light)
---
[토글](/experimental/fluidui/reference/components/toggle/)
![윤곽선이 있는 굵게, 기울임꼴(눌림) 및 아이콘만 있는 밑줄 토글 버튼 3개가 한 행에 있고, 그 아래에는 굵게가 꺼져 있다는 문구가 있습니다](/assets/fluidui/reference/toggle-dark.webp?theme=dark)
![윤곽선이 있는 굵게, 기울임꼴(눌림) 및 아이콘만 있는 밑줄 토글 버튼 3개가 한 행에 있고, 그 아래에는 굵게가 꺼져 있다는 문구가 있습니다](/assets/fluidui/reference/toggle-light.webp?theme=light)
---
[토글 그룹](/experimental/fluidui/reference/components/toggle-group/)
![아이콘과 윤곽선이 있는 왼쪽(눌리고 색조가 적용됨), 가운데 및 오른쪽 토글 3개가 하나의 행으로 연결되어 있고, 그 아래에는 정렬: 왼쪽이라는 문구가 있으며, 두 번째 행에는 굵게와 기울임꼴이 눌린 상태인 굵게, 기울임꼴 및 밑줄 토글이 있습니다](/assets/fluidui/reference/toggle-group-dark.webp?theme=dark)
![아이콘과 윤곽선이 있는 왼쪽(눌리고 색조가 적용됨), 가운데 및 오른쪽 토글 3개가 하나의 행으로 연결되어 있고, 그 아래에는 정렬: 왼쪽이라는 문구가 있으며, 두 번째 행에는 굵게와 기울임꼴이 눌린 상태인 굵게, 기울임꼴 및 밑줄 토글이 있습니다](/assets/fluidui/reference/toggle-group-light.webp?theme=light)
---
[길게 눌러 확인](/experimental/fluidui/reference/components/hold-to-confirm/)
![빨간색 프로젝트 삭제 버튼 아래에 길게 눌러 삭제하라는 문구가 있습니다](/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark)
![빨간색 프로젝트 삭제 버튼 아래에 길게 눌러 삭제하라는 문구가 있습니다](/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light)
@end

## 폼

@cards{cols="3"}
[입력 필드](/experimental/fluidui/reference/components/input/)
![이름이라는 레이블과 Ada Lovelace 플레이스홀더가 있는 텍스트 입력 필드 아래에 인사말이 있고, ada@example이 입력된 이메일 필드는 유효하지 않음을 나타내는 빨간색 윤곽선으로 표시되어 있습니다](/assets/fluidui/reference/input-dark.webp?theme=dark)
![이름이라는 레이블과 Ada Lovelace 플레이스홀더가 있는 텍스트 입력 필드 아래에 인사말이 있고, ada@example이 입력된 이메일 필드는 유효하지 않음을 나타내는 빨간색 윤곽선으로 표시되어 있습니다](/assets/fluidui/reference/input-light.webp?theme=light)
---
[레이블](/experimental/fluidui/reference/components/label/)
![이메일 주소 레이블 아래에 name@example.com 플레이스홀더가 있는 빈 텍스트 입력 필드가 있습니다](/assets/fluidui/reference/label-dark.webp?theme=dark)
![이메일 주소 레이블 아래에 name@example.com 플레이스홀더가 있는 빈 텍스트 입력 필드가 있습니다](/assets/fluidui/reference/label-light.webp?theme=light)
---
[필드](/experimental/fluidui/reference/components/field/)
![필수 항목임을 나타내는 별표, 입력 필드 및 그 아래의 설명이 있는 이메일 필드, 빨간색 윤곽선의 입력 필드와 그 아래의 빨간색 메시지가 있는 사용자 이름 필드, 레이블 옆에 스위치가 있는 알림 필드까지 총 3개의 필드가 있습니다](/assets/fluidui/reference/field-dark.webp?theme=dark)
![필수 항목임을 나타내는 별표, 입력 필드 및 그 아래의 설명이 있는 이메일 필드, 빨간색 윤곽선의 입력 필드와 그 아래의 빨간색 메시지가 있는 사용자 이름 필드, 레이블 옆에 스위치가 있는 알림 필드까지 총 3개의 필드가 있습니다](/assets/fluidui/reference/field-light.webp?theme=light)
---
[텍스트 영역](/experimental/fluidui/reference/components/textarea/)
![레이블, 플레이스홀더 텍스트 및 크기 조절 모서리가 있는 메시지 텍스트 영역 아래에 0자라는 문구가 있습니다](/assets/fluidui/reference/textarea-dark.webp?theme=dark)
![레이블, 플레이스홀더 텍스트 및 크기 조절 모서리가 있는 메시지 텍스트 영역 아래에 0자라는 문구가 있습니다](/assets/fluidui/reference/textarea-light.webp?theme=light)
---
[입력 그룹](/experimental/fluidui/reference/components/input-group/)
![왼쪽의 https:// 텍스트, example.com 플레이스홀더가 있는 입력 필드 및 오른쪽의 이동 버튼이 하나의 컨트롤로 연결되어 있고, 그 아래에는 주소를 입력하라는 문구가 있습니다](/assets/fluidui/reference/input-group-dark.webp?theme=dark)
![왼쪽의 https:// 텍스트, example.com 플레이스홀더가 있는 입력 필드 및 오른쪽의 이동 버튼이 하나의 컨트롤로 연결되어 있고, 그 아래에는 주소를 입력하라는 문구가 있습니다](/assets/fluidui/reference/input-group-light.webp?theme=light)
---
[숫자 입력 필드](/experimental/fluidui/reference/components/number-input/)
![숫자 입력 필드가 2개 있으며, 첫 번째에는 240과 px 단위 드롭다운이 표시되고 두 번째에는 0.3과 s 접미사가 표시됩니다. 그 아래에는 너비: 240px라는 문구가 있습니다](/assets/fluidui/reference/number-input-dark.webp?theme=dark)
![숫자 입력 필드가 2개 있으며, 첫 번째에는 240과 px 단위 드롭다운이 표시되고 두 번째에는 0.3과 s 접미사가 표시됩니다. 그 아래에는 너비: 240px라는 문구가 있습니다](/assets/fluidui/reference/number-input-light.webp?theme=light)
---
[검색 필드](/experimental/fluidui/reference/components/search-field/)
![돋보기 아이콘과 파일 찾기 플레이스홀더가 있는 검색 필드의 오른쪽에 이전 및 다음 갈매기형 아이콘이 있고, 그 아래 상태 문구에는 파일 5개라고 표시되어 있습니다](/assets/fluidui/reference/search-field-dark.webp?theme=dark)
![돋보기 아이콘과 파일 찾기 플레이스홀더가 있는 검색 필드의 오른쪽에 이전 및 다음 갈매기형 아이콘이 있고, 그 아래 상태 문구에는 파일 5개라고 표시되어 있습니다](/assets/fluidui/reference/search-field-light.webp?theme=light)
---
[OTP 입력 필드](/experimental/fluidui/reference/components/input-otp/)
![각각 3개씩 두 그룹으로 나뉜 6개의 코드 셀 중 처음 3개에 4, 2 및 8이 입력되어 있고, 그 아래에는 6자리 코드를 입력하라는 문구가 있습니다](/assets/fluidui/reference/input-otp-dark.webp?theme=dark)
![각각 3개씩 두 그룹으로 나뉜 6개의 코드 셀 중 처음 3개에 4, 2 및 8이 입력되어 있고, 그 아래에는 6자리 코드를 입력하라는 문구가 있습니다](/assets/fluidui/reference/input-otp-light.webp?theme=light)
---
[태그 입력 필드](/experimental/fluidui/reference/components/tag-input/)
![주제 필드의 레이블 아래에 설명이 있으며, 각각 제거 버튼이 있는 go, gpu 및 desktop 태그 3개 다음에 태그를 추가할 수 있는 빈 상자가 있습니다](/assets/fluidui/reference/tag-input-dark.webp?theme=dark)
![주제 필드의 레이블 아래에 설명이 있으며, 각각 제거 버튼이 있는 go, gpu 및 desktop 태그 3개 다음에 태그를 추가할 수 있는 빈 상자가 있습니다](/assets/fluidui/reference/tag-input-light.webp?theme=light)
---
[체크박스](/experimental/fluidui/reference/components/checkbox/)
![선택되지 않은 이용 약관에 동의, 선택된 제품 소식 받기, 대시로 불확정 상태를 나타내는 모두 선택이라는 레이블이 붙은 체크박스 3개가 있고, 그 아래에는 흐리게 표시된 계속 버튼이 있습니다](/assets/fluidui/reference/checkbox-dark.webp?theme=dark)
![선택되지 않은 이용 약관에 동의, 선택된 제품 소식 받기, 대시로 불확정 상태를 나타내는 모두 선택이라는 레이블이 붙은 체크박스 3개가 있고, 그 아래에는 흐리게 표시된 계속 버튼이 있습니다](/assets/fluidui/reference/checkbox-light.webp?theme=light)
---
[스위치](/experimental/fluidui/reference/components/switch/)
![꺼진 상태의 비행기 모드 스위치, 비행기 모드가 꺼져 있다는 문구 및 켜진 상태의 Wi-Fi 스위치가 있습니다](/assets/fluidui/reference/switch-dark.webp?theme=dark)
![꺼진 상태의 비행기 모드 스위치, 비행기 모드가 꺼져 있다는 문구 및 켜진 상태의 Wi-Fi 스위치가 있습니다](/assets/fluidui/reference/switch-light.webp?theme=light)
---
[라디오 그룹](/experimental/fluidui/reference/components/radio-group/)
![Starter(선택됨), Pro, Team 및 흐리게 표시된 Enterprise라는 4개의 라디오 옵션이 있고, 그 아래에는 플랜: Starter라는 문구가 있습니다](/assets/fluidui/reference/radio-group-dark.webp?theme=dark)
![Starter(선택됨), Pro, Team 및 흐리게 표시된 Enterprise라는 4개의 라디오 옵션이 있고, 그 아래에는 플랜: Starter라는 문구가 있습니다](/assets/fluidui/reference/radio-group-light.webp?theme=light)
---
[선택 메뉴](/experimental/fluidui/reference/components/select/)
![Banana가 표시된 선택 메뉴 아래에 팝업이 열려 있으며, Apple, Banana(체크됨), Cherry 및 Grape가 나열되어 있습니다](/assets/fluidui/reference/select-dark.webp?theme=dark)
![Banana가 표시된 선택 메뉴 아래에 팝업이 열려 있으며, Apple, Banana(체크됨), Cherry 및 Grape가 나열되어 있습니다](/assets/fluidui/reference/select-light.webp?theme=light)
---
[네이티브 선택 메뉴](/experimental/fluidui/reference/components/native-select/)
![언어 선택 플레이스홀더와 갈매기형 아이콘이 있는 드롭다운 상자 아래에 언어를 고르라는 문구가 있습니다](/assets/fluidui/reference/native-select-dark.webp?theme=dark)
![언어 선택 플레이스홀더와 갈매기형 아이콘이 있는 드롭다운 상자 아래에 언어를 고르라는 문구가 있습니다](/assets/fluidui/reference/native-select-light.webp?theme=light)
---
[콤보박스](/experimental/fluidui/reference/components/combobox/)
![프레임워크 검색 플레이스홀더가 있는 콤보박스 아래에 목록이 열려 있으며, Wails, Gio, Ebitengine 및 Fyne가 표시되어 있습니다](/assets/fluidui/reference/combobox-dark.webp?theme=dark)
![프레임워크 검색 플레이스홀더가 있는 콤보박스 아래에 목록이 열려 있으며, Wails, Gio, Ebitengine 및 Fyne가 표시되어 있습니다](/assets/fluidui/reference/combobox-light.webp?theme=light)
---
[슬라이더](/experimental/fluidui/reference/components/slider/)
![가로 슬라이더 두 개. 첫 번째는 100 중 40로 설정되어 있고 그 아래에 볼륨: 40 줄이 있으며, 두 번째는 트랙의 첫 3분의 1 지점보다 약간 앞에 설정되어 있음](/assets/fluidui/reference/slider-dark.webp?theme=dark)
![가로 슬라이더 두 개. 첫 번째는 100 중 40로 설정되어 있고 그 아래에 볼륨: 40 줄이 있으며, 두 번째는 트랙의 첫 3분의 1 지점보다 약간 앞에 설정되어 있음](/assets/fluidui/reference/slider-light.webp?theme=light)
---
[다이얼](/experimental/fluidui/reference/components/dial/)
![가운데로 설정된 원형 다이얼과 그 옆의 브러시 크기: 50 텍스트](/assets/fluidui/reference/dial-dark.webp?theme=dark)
![가운데로 설정된 원형 다이얼과 그 옆의 브러시 크기: 50 텍스트](/assets/fluidui/reference/dial-light.webp?theme=light)
---
[날짜 선택기](/experimental/fluidui/reference/components/date-picker/)
![마감일 선택이라고 표시된 버튼 아래에 2026년 10월을 보여 주는 달력 팝업이 열려 있고, 그 아래에 선택한 날짜 없음 줄이 있음](/assets/fluidui/reference/date-picker-dark.webp?theme=dark)
![마감일 선택이라고 표시된 버튼 아래에 2026년 10월을 보여 주는 달력 팝업이 열려 있고, 그 아래에 선택한 날짜 없음 줄이 있음](/assets/fluidui/reference/date-picker-light.webp?theme=light)
---
[달력](/experimental/fluidui/reference/components/calendar/)
![월 및 연도 드롭다운이 있고 12일부터 16일까지가 범위로 강조된 2026년 10월 달력과 그 아래의 범위 선택 줄](/assets/fluidui/reference/calendar-dark.webp?theme=dark)
![월 및 연도 드롭다운이 있고 12일부터 16일까지가 범위로 강조된 2026년 10월 달력과 그 아래의 범위 선택 줄](/assets/fluidui/reference/calendar-light.webp?theme=light)
---
[시간 선택기](/experimental/fluidui/reference/components/time-picker/)
![07:30이 표시된 시간 필드. 그 위에는 Alarm at 07:30](/assets/fluidui/reference/time-picker-dark.webp?theme=dark) 문구가 있습니다.
![07:30이 표시된 시간 필드. 그 위에는 Alarm at 07:30](/assets/fluidui/reference/time-picker-light.webp?theme=light) 문구가 있습니다.
---
[색상 선택기](/experimental/fluidui/reference/components/color-picker/)
![보라색 채도 사각형, 색조 슬라이더, 7C3AED를 표시하는 16진수 필드가 있는 색상 선택기와 그 아래의 강조색 #7C3AED 줄](/assets/fluidui/reference/color-picker-dark.webp?theme=dark)
![보라색 채도 사각형, 색조 슬라이더, 7C3AED를 표시하는 16진수 필드가 있는 색상 선택기와 그 아래의 강조색 #7C3AED 줄](/assets/fluidui/reference/color-picker-light.webp?theme=light)
@end

## 표시

@cards{cols="3"}
[텍스트](/experimental/fluidui/reference/components/text/)
![일반 문장, 더 크고 굵은 줄, 말줄임표로 잘린 긴 줄로 구성된 텍스트 세 줄](/assets/fluidui/reference/text-dark.webp?theme=dark)
![일반 문장, 더 크고 굵은 줄, 말줄임표로 잘린 긴 줄로 구성된 텍스트 세 줄](/assets/fluidui/reference/text-light.webp?theme=light)
---
[타이포그래피](/experimental/fluidui/reference/components/typography/)
![큰 제목, 더 작은 섹션 제목, 도입 문단, 본문 텍스트, 들여쓴 인용문, 흐리게 표시된 메모가 큰 것부터 작은 것 순으로 배치됨](/assets/fluidui/reference/typography-dark.webp?theme=dark)
![큰 제목, 더 작은 섹션 제목, 도입 문단, 본문 텍스트, 들여쓴 인용문, 흐리게 표시된 메모가 큰 것부터 작은 것 순으로 배치됨](/assets/fluidui/reference/typography-light.webp?theme=light)
---
[배지](/experimental/fluidui/reference/components/badge/)
![기본, 보조, 윤곽선, 위험의 배지 네 개가 한 줄에 있고, 그 아래 줄에는 초록색의 배송 완료, 황색의 검토 중, 보라색의 베타 배지 세 개가 색조와 함께 표시됨](/assets/fluidui/reference/badge-dark.webp?theme=dark)
![기본, 보조, 윤곽선, 위험의 배지 네 개가 한 줄에 있고, 그 아래 줄에는 초록색의 배송 완료, 황색의 검토 중, 보라색의 베타 배지 세 개가 색조와 함께 표시됨](/assets/fluidui/reference/badge-light.webp?theme=light)
---
[아바타](/experimental/fluidui/reference/components/avatar/)
![MK, AL, JR 이니셜이 표시되고 점점 커지는 원형 아바타 세 개](/assets/fluidui/reference/avatar-dark.webp?theme=dark)
![MK, AL, JR 이니셜이 표시되고 점점 커지는 원형 아바타 세 개](/assets/fluidui/reference/avatar-light.webp?theme=light)
---
[아바타 그룹](/experimental/fluidui/reference/components/avatar-group/)
![서로 겹쳐 쌓인 원 네 개. 세 개에는 이니셜이 있고 네 번째에는 +3이 표시되며, 그 아래 줄에는 서로 떨어진 더 큰 아바타 세 개가 있음](/assets/fluidui/reference/avatar-group-dark.webp?theme=dark)
![서로 겹쳐 쌓인 원 네 개. 세 개에는 이니셜이 있고 네 번째에는 +3이 표시되며, 그 아래 줄에는 서로 떨어진 더 큰 아바타 세 개가 있음](/assets/fluidui/reference/avatar-group-light.webp?theme=light)
---
[키보드 키](/experimental/fluidui/reference/components/kbd/)
![각각 키 캡이 뒤따르는 텍스트 두 줄. 저장 뒤에는 Ctrl과 S 키가, 명령 팔레트 뒤에는 command, shift, P 키가 있음](/assets/fluidui/reference/kbd-dark.webp?theme=dark)
![각각 키 캡이 뒤따르는 텍스트 두 줄. 저장 뒤에는 Ctrl과 S 키가, 명령 팔레트 뒤에는 command, shift, P 키가 있음](/assets/fluidui/reference/kbd-light.webp?theme=light)
---
[아이콘](/experimental/fluidui/reference/components/icon/)
![한 줄에 있는 아이콘 네 개: 돋보기, 빨간색 하트, 선이 가는 톱니바퀴, 더 큰 별](/assets/fluidui/reference/icon-dark.webp?theme=dark)
![한 줄에 있는 아이콘 네 개: 돋보기, 빨간색 하트, 선이 가는 톱니바퀴, 더 큰 별](/assets/fluidui/reference/icon-light.webp?theme=light)
---
[이미지](/experimental/fluidui/reference/components/image/)
![파란색, 보라색, 청록색 그라데이션 그림이 둥근 모서리로 두 번 표시됨. 하나는 넓은 16:9 직사각형이고 다른 하나는 정사각형이며, 둘 다 영역을 채우도록 잘려 있음. 그 옆에는 흰색 체크 표시가 들어 있는 보라색 원의 SVG가 있음](/assets/fluidui/reference/image-dark.webp?theme=dark)
![파란색, 보라색, 청록색 그라데이션 그림이 둥근 모서리로 두 번 표시됨. 하나는 넓은 16:9 직사각형이고 다른 하나는 정사각형이며, 둘 다 영역을 채우도록 잘려 있음. 그 옆에는 흰색 체크 표시가 들어 있는 보라색 원의 SVG가 있음](/assets/fluidui/reference/image-light.webp?theme=light)
---
[사용자 지정 그리기](/experimental/fluidui/reference/components/custom/)
![저장 공간, 72% 사용, 메모리, 35% 사용, 배터리, 90% 남음으로 표시된 막대 3개. 각 막대는 해당 비율만큼 강조색으로 채워진 모서리가 둥근 회색 트랙](/assets/fluidui/reference/custom-dark.webp?theme=dark)
![저장 공간, 72% 사용, 메모리, 35% 사용, 배터리, 90% 남음으로 표시된 막대 3개. 각 막대는 해당 비율만큼 강조색으로 채워진 모서리가 둥근 회색 트랙](/assets/fluidui/reference/custom-light.webp?theme=light)
---
[구분선](/experimental/fluidui/reference/components/separator/)
![제목과 태그라인, 가로선, 그리고 그 아래에서 짧은 세로선으로 구분된 문서, 소스, 블로그 링크 세 개](/assets/fluidui/reference/separator-dark.webp?theme=dark)
![제목과 태그라인, 가로선, 그리고 그 아래에서 짧은 세로선으로 구분된 문서, 소스, 블로그 링크 세 개](/assets/fluidui/reference/separator-light.webp?theme=light)
---
[스켈레톤](/experimental/fluidui/reference/components/skeleton/)
![회색 원과 그 옆의 길이가 서로 다른 회색 막대 두 개로 구성된, 제목과 부제목이 있는 아바타의 윤곽](/assets/fluidui/reference/skeleton-dark.webp?theme=dark)
![회색 원과 그 옆의 길이가 서로 다른 회색 막대 두 개로 구성된, 제목과 부제목이 있는 아바타의 윤곽](/assets/fluidui/reference/skeleton-light.webp?theme=light)
---
[스피너](/experimental/fluidui/reference/components/spinner/)
![라이브러리 동기화 중 텍스트 옆의 작은 스피너](/assets/fluidui/reference/spinner-dark.webp?theme=dark)
![라이브러리 동기화 중 텍스트 옆의 작은 스피너](/assets/fluidui/reference/spinner-light.webp?theme=light)
---
[진행률](/experimental/fluidui/reference/components/progress/)
![캡션이 있는 진행률 표시줄 두 개. 사진 업로드 중은 60퍼센트로 일부만 채워져 있고, 백업 완료는 끝까지 채워져 있음](/assets/fluidui/reference/progress-dark.webp?theme=dark)
![캡션이 있는 진행률 표시줄 두 개. 사진 업로드 중은 60퍼센트로 일부만 채워져 있고, 백업 완료는 끝까지 채워져 있음](/assets/fluidui/reference/progress-light.webp?theme=light)
---
[상태 점](/experimental/fluidui/reference/components/status-dot/)
![각각 색이 있는 점과 레이블로 구성된 네 줄. 빌드 실행 중은 황색, 테스트 통과는 초록색, 배포 실패는 빨간색, 에이전트 오프라인은 회색 점으로 표시됨](/assets/fluidui/reference/status-dot-dark.webp?theme=dark)
![각각 색이 있는 점과 레이블로 구성된 네 줄. 빌드 실행 중은 황색, 테스트 통과는 초록색, 배포 실패는 빨간색, 에이전트 오프라인은 회색 점으로 표시됨](/assets/fluidui/reference/status-dot-light.webp?theme=light)
---
[알림](/experimental/fluidui/reference/components/alert/)
![테두리가 있는 배너 두 개. 변경 사항 저장됨에는 설명이 있고, 연결할 수 없음은 빨간색 위험 스타일로 표시됨](/assets/fluidui/reference/alert-dark.webp?theme=dark)
![테두리가 있는 배너 두 개. 변경 사항 저장됨에는 설명이 있고, 연결할 수 없음은 빨간색 위험 스타일로 표시됨](/assets/fluidui/reference/alert-light.webp?theme=light)
---
[알림 메시지](/experimental/fluidui/reference/components/notification/)
![세로로 쌓인 알림 카드 세 개. 업데이트 준비됨은 정보, 업로드 완료는 성공, 저장 공간이 거의 가득 참은 경고로 표시되며, 각 카드에는 기호와 닫기 버튼이 있음](/assets/fluidui/reference/notification-dark.webp?theme=dark)
![세로로 쌓인 알림 카드 세 개. 업데이트 준비됨은 정보, 업로드 완료는 성공, 저장 공간이 거의 가득 참은 경고로 표시되며, 각 카드에는 기호와 닫기 버튼이 있음](/assets/fluidui/reference/notification-light.webp?theme=light)
---
[빈 상태](/experimental/fluidui/reference/components/empty/)
![아직 프로젝트 없음 제목 위에 폴더 아이콘이 있고, 설명 한 줄과 프로젝트 만들기 버튼이 중앙에 정렬되어 있음](/assets/fluidui/reference/empty-dark.webp?theme=dark)
![아직 프로젝트 없음 제목 위에 폴더 아이콘이 있고, 설명 한 줄과 프로젝트 만들기 버튼이 중앙에 정렬되어 있음](/assets/fluidui/reference/empty-light.webp?theme=light)
---
[카드](/experimental/fluidui/reference/components/card/)
![팀 플랜이라는 제목의 카드. 제목 오른쪽에는 인기 배지가 있고, 설명, 가격, 좌석에 관한 한 줄, 플랜 선택 버튼이 있음](/assets/fluidui/reference/card-dark.webp?theme=dark)
![팀 플랜이라는 제목의 카드. 제목 오른쪽에는 인기 배지가 있고, 설명, 가격, 좌석에 관한 한 줄, 플랜 선택 버튼이 있음](/assets/fluidui/reference/card-light.webp?theme=light)
---
[항목](/experimental/fluidui/reference/components/item/)
![두 개의 목록 행: 아이콘과 윤곽선이 있는 문서, 아이콘과 윤곽선이 없는 릴리스 정보](/assets/fluidui/reference/item-dark.webp?theme=dark)
![두 개의 목록 행: 아이콘과 윤곽선이 있는 문서, 아이콘과 윤곽선이 없는 릴리스 정보](/assets/fluidui/reference/item-light.webp?theme=light)
---
[종횡비](/experimental/fluidui/reference/components/aspect-ratio/)
![16 : 9 텍스트가 표시되고, 가로가 세로보다 길며, 16 대 9 비율인 카드](/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark)
![16 : 9 텍스트가 표시되고, 가로가 세로보다 길며, 16 대 9 비율인 카드](/assets/fluidui/reference/aspect-ratio-light.webp?theme=light)
@end

## 오버레이 및 메뉴

@cards{cols="3"}
[대화 상자](/experimental/fluidui/reference/components/dialog/)
![어두워진 창 위에 열린 프로필 편집 대화 상자. 설명, 텍스트 입력란, 완료 버튼이 있으며, 아래 창에는 이 대화 상자를 연 대화 상자 열기 버튼이 있음](/assets/fluidui/reference/dialog-dark.webp?theme=dark)
![어두워진 창 위에 열린 프로필 편집 대화 상자. 설명, 텍스트 입력란, 완료 버튼이 있으며, 아래 창에는 이 대화 상자를 연 대화 상자 열기 버튼이 있음](/assets/fluidui/reference/dialog-light.webp?theme=light)
---
[경고 대화 상자](/experimental/fluidui/reference/components/alert-dialog/)
![어두워진 창 위에 열린 ‘이 프로젝트를 삭제하시겠습니까?’ 경고 대화 상자. 작업을 되돌릴 수 없다는 경고와 취소 및 삭제 버튼이 있으며, 아래 창에는 프로젝트 삭제 버튼이 있음](/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark)
![어두워진 창 위에 열린 ‘이 프로젝트를 삭제하시겠습니까?’ 경고 대화 상자. 작업을 되돌릴 수 없다는 경고와 취소 및 삭제 버튼이 있으며, 아래 창에는 프로젝트 삭제 버튼이 있음](/assets/fluidui/reference/alert-dialog-light.webp?theme=light)
---
[시트](/experimental/fluidui/reference/components/sheet/)
![어두워진 창의 오른쪽 가장자리에 열린 설정 시트. 설명, 표시 이름 입력란, 켜진 이메일 알림 스위치, 변경 사항 저장 버튼이 있음](/assets/fluidui/reference/sheet-dark.webp?theme=dark)
![어두워진 창의 오른쪽 가장자리에 열린 설정 시트. 설명, 표시 이름 입력란, 켜진 이메일 알림 스위치, 변경 사항 저장 버튼이 있음](/assets/fluidui/reference/sheet-light.webp?theme=light)
---
[드로어](/experimental/fluidui/reference/components/drawer/)
![어둡게 처리된 창 위로 열린 하단 드로어. 드래그 핸들, ‘일일 활동 목표’ 제목, 설명, 슬라이더, 완료 버튼이 표시되어 있음](/assets/fluidui/reference/drawer-dark.webp?theme=dark)
![어둡게 처리된 창 위로 열린 하단 드로어. 드래그 핸들, ‘일일 활동 목표’ 제목, 설명, 슬라이더, 완료 버튼이 표시되어 있음](/assets/fluidui/reference/drawer-light.webp?theme=light)
---
[팝오버](/experimental/fluidui/reference/components/popover/)
![치수 버튼 아래에 열린 팝오버. 치수 제목, 흐리게 표시된 안내 문구, 너비와 높이를 입력하는 두 개의 입력란이 있음](/assets/fluidui/reference/popover-dark.webp?theme=dark)
![치수 버튼 아래에 열린 팝오버. 치수 제목, 흐리게 표시된 안내 문구, 너비와 높이를 입력하는 두 개의 입력란이 있음](/assets/fluidui/reference/popover-light.webp?theme=light)
---
[도구 설명](/experimental/fluidui/reference/components/tooltip/)
![공유 버튼 옆의 저장 버튼. 버튼 아래 왼쪽 가장자리에 맞춰 ‘문서 저장(Ctrl+S)’이라는 작은 안내 문구가 있음](/assets/fluidui/reference/tooltip-dark.webp?theme=dark)
![공유 버튼 옆의 저장 버튼. 버튼 아래 왼쪽 가장자리에 맞춰 ‘문서 저장(Ctrl+S)’이라는 작은 안내 문구가 있음](/assets/fluidui/reference/tooltip-light.webp?theme=light)
---
[호버 카드](/experimental/fluidui/reference/components/hover-card/)
![‘릴리스:’이라는 문구와 @wails 링크. 링크 아래에는 Wails 팀이라는 제목과 짧은 설명이 있는 카드가 열려 있음](/assets/fluidui/reference/hover-card-dark.webp?theme=dark)
![‘릴리스:’이라는 문구와 @wails 링크. 링크 아래에는 Wails 팀이라는 제목과 짧은 설명이 있는 카드가 열려 있음](/assets/fluidui/reference/hover-card-light.webp?theme=light)
---
[토스트](/experimental/fluidui/reference/components/toast/)
![저장 및 실패 버튼이 있는 창. 오른쪽 아래 모서리에는 실행 취소 및 닫기 버튼이 있는 ‘변경 사항이 저장됨’ 토스트 카드와 빨간색 ‘저장할 수 없음’ 토스트 카드가 있음](/assets/fluidui/reference/toast-dark.webp?theme=dark)
![저장 및 실패 버튼이 있는 창. 오른쪽 아래 모서리에는 실행 취소 및 닫기 버튼이 있는 ‘변경 사항이 저장됨’ 토스트 카드와 빨간색 ‘저장할 수 없음’ 토스트 카드가 있음](/assets/fluidui/reference/toast-light.webp?theme=light)
---
[드롭다운 메뉴](/experimental/fluidui/reference/components/dropdown-menu/)
![내 계정 버튼 아래에 열린 메뉴. 바로 가기가 표시된 프로필, 결제, 구분선, 선택된 간략히 보기, 하위 메뉴 화살표가 있는 도움말 항목이 나열됨](/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark)
![내 계정 버튼 아래에 열린 메뉴. 바로 가기가 표시된 프로필, 결제, 구분선, 선택된 간략히 보기, 하위 메뉴 화살표가 있는 도움말 항목이 나열됨](/assets/fluidui/reference/dropdown-menu-light.webp?theme=light)
---
[컨텍스트 메뉴](/experimental/fluidui/reference/components/context-menu/)
![Quarterly report.pdf이라는 파일 행. 옆에 열린 메뉴에는 열기, 이름 바꾸기, 구분선, 빨간색 휴지통으로 이동 항목이 나열됨](/assets/fluidui/reference/context-menu-dark.webp?theme=dark)
![Quarterly report.pdf이라는 파일 행. 옆에 열린 메뉴에는 열기, 이름 바꾸기, 구분선, 빨간색 휴지통으로 이동 항목이 나열됨](/assets/fluidui/reference/context-menu-light.webp?theme=light)
---
[명령](/experimental/fluidui/reference/components/command/)
![‘명령을 입력하거나 검색’이라고 표시된 검색 상자와 파일 및 보기라는 두 작업 그룹이 있는 명령 팔레트. 각 작업에 키보드 단축키가 표시됨](/assets/fluidui/reference/command-dark.webp?theme=dark)
![‘명령을 입력하거나 검색’이라고 표시된 검색 상자와 파일 및 보기라는 두 작업 그룹이 있는 명령 팔레트. 각 작업에 키보드 단축키가 표시됨](/assets/fluidui/reference/command-light.webp?theme=light)
---
[메뉴 모음](/experimental/fluidui/reference/components/menubar/)
![파일, 편집, 보기 항목이 있는 메뉴 모음 위에 ‘마지막 작업: 없음’이라는 문구가 표시됨. 메뉴 모음 아래에는 파일 메뉴가 열려 있으며, 각각 바로 가기가 표시된 새 창, 열기, 구분선, 종료 항목이 나열됨](/assets/fluidui/reference/menubar-dark.webp?theme=dark)
![파일, 편집, 보기 항목이 있는 메뉴 모음 위에 ‘마지막 작업: 없음’이라는 문구가 표시됨. 메뉴 모음 아래에는 파일 메뉴가 열려 있으며, 각각 바로 가기가 표시된 새 창, 열기, 구분선, 종료 항목이 나열됨](/assets/fluidui/reference/menubar-light.webp?theme=light)
@end

## 탐색

@cards{cols="3"}
[탭](/experimental/fluidui/reference/components/tabs/)
![계정, 비밀번호, 흐리게 표시된 결제 탭으로 이루어진 행. 계정 탭이 선택되어 있으며, 아래 카드에는 표시 이름 필드가 있음](/assets/fluidui/reference/tabs-dark.webp?theme=dark)
![계정, 비밀번호, 흐리게 표시된 결제 탭으로 이루어진 행. 계정 탭이 선택되어 있으며, 아래 카드에는 표시 이름 필드가 있음](/assets/fluidui/reference/tabs-light.webp?theme=light)
---
[아코디언](/experimental/fluidui/reference/components/accordion/)
![펼침 화살표가 있는 세 가지 질문 목록. 배송에 관한 첫 번째 질문은 열려 답변이 표시되고, 나머지 두 질문은 닫혀 있음](/assets/fluidui/reference/accordion-dark.webp?theme=dark)
![펼침 화살표가 있는 세 가지 질문 목록. 배송에 관한 첫 번째 질문은 열려 답변이 표시되고, 나머지 두 질문은 닫혀 있음](/assets/fluidui/reference/accordion-light.webp?theme=light)
---
[접이식 영역](/experimental/fluidui/reference/components/collapsible/)
![확장 아이콘과 ‘변경된 파일 표시’ 레이블이 있는 윤곽선 버튼. 아래에는 세 파일 이름의 목록이 펼쳐져 있음](/assets/fluidui/reference/collapsible-dark.webp?theme=dark)
![확장 아이콘과 ‘변경된 파일 표시’ 레이블이 있는 윤곽선 버튼. 아래에는 세 파일 이름의 목록이 펼쳐져 있음](/assets/fluidui/reference/collapsible-light.webp?theme=light)
---
[이동 경로](/experimental/fluidui/reference/components/breadcrumb/)
![홈, 구성 요소, 이동 경로가 화살표로 구분된 경로. 마지막 항목은 굵게 표시되며, 아래에는 경로 항목을 클릭하라는 문구가 있음](/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark)
![홈, 구성 요소, 이동 경로가 화살표로 구분된 경로. 마지막 항목은 굵게 표시되며, 아래에는 경로 항목을 클릭하라는 문구가 있음](/assets/fluidui/reference/breadcrumb-light.webp?theme=light)
---
[경로 표시줄](/experimental/fluidui/reference/components/path-bar/)
![홈, Projects, website, assets, images의 다섯 단계가 화살표로 구분된 경로. 마지막 단계가 강조 표시되며, 아래에는 폴더를 클릭하라는 문구가 있음](/assets/fluidui/reference/path-bar-dark.webp?theme=dark)
![홈, Projects, website, assets, images의 다섯 단계가 화살표로 구분된 경로. 마지막 단계가 강조 표시되며, 아래에는 폴더를 클릭하라는 문구가 있음](/assets/fluidui/reference/path-bar-light.webp?theme=light)
---
[페이지 매김](/experimental/fluidui/reference/components/pagination/)
![1부터 12까지의 페이지 번호가 있는 행. 4페이지는 현재 페이지를 나타내도록 윤곽선이 표시되며, 위에는 ‘12페이지 중 4페이지’라는 문구가 있음](/assets/fluidui/reference/pagination-dark.webp?theme=dark)
![1부터 12까지의 페이지 번호가 있는 행. 4페이지는 현재 페이지를 나타내도록 윤곽선이 표시되며, 위에는 ‘12페이지 중 4페이지’라는 문구가 있음](/assets/fluidui/reference/pagination-light.webp?theme=light)
---
[탐색 메뉴](/experimental/fluidui/reference/components/navigation-menu/)
![가이드, 구성 요소, 변경 기록 항목이 있는 메뉴 모음. 아래에 가이드 팝업이 열려 있으며, 도구 키트 알아보기 제목과 설치 및 첫 번째 앱이라는 두 개의 고스트 버튼이 있음](/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark)
![가이드, 구성 요소, 변경 기록 항목이 있는 메뉴 모음. 아래에 가이드 팝업이 열려 있으며, 도구 키트 알아보기 제목과 설치 및 첫 번째 앱이라는 두 개의 고스트 버튼이 있음](/assets/fluidui/reference/navigation-menu-light.webp?theme=light)
---
[사이드바](/experimental/fluidui/reference/components/sidebar/)
![상단에 Acme가 표시되고 Inbox, Projects, Calendar, Settings가 나열된 세로로 긴 사이드바. Inbox가 활성화되어 있고 바닥글에는 Signed in as Alex가 표시되며, 옆에는 대상을 선택하라는 텍스트 한 줄이 있음](/assets/fluidui/reference/sidebar-dark.webp?theme=dark)
![상단에 Acme가 표시되고 Inbox, Projects, Calendar, Settings가 나열된 세로로 긴 사이드바. Inbox가 활성화되어 있고 바닥글에는 Signed in as Alex가 표시되며, 옆에는 대상을 선택하라는 텍스트 한 줄이 있음](/assets/fluidui/reference/sidebar-light.webp?theme=light)
---
[소스 목록](/experimental/fluidui/reference/components/source-list/)
![Recents, Documents, Downloads가 있는 Favourites 섹션과 Macintosh HD, Cloud가 있는 Locations 섹션으로 구성된 색조가 적용된 사이드바. Recents가 선택되어 있고 옆에는 선택 항목의 이름이 표시됨](/assets/fluidui/reference/source-list-dark.webp?theme=dark)
![Recents, Documents, Downloads가 있는 Favourites 섹션과 Macintosh HD, Cloud가 있는 Locations 섹션으로 구성된 색조가 적용된 사이드바. Recents가 선택되어 있고 옆에는 선택 항목의 이름이 표시됨](/assets/fluidui/reference/source-list-light.webp?theme=light)
---
[캐러셀](/experimental/fluidui/reference/components/carousel/)
![캐러셀에 있는 Mountains라는 제목의 카드. Photo 1 of 4가 표시되며 양쪽에 각각 원형 이전 및 다음 화살표 버튼이 있음](/assets/fluidui/reference/carousel-dark.webp?theme=dark)
![캐러셀에 있는 Mountains라는 제목의 카드. Photo 1 of 4가 표시되며 양쪽에 각각 원형 이전 및 다음 화살표 버튼이 있음](/assets/fluidui/reference/carousel-light.webp?theme=light)
---
[카드 스택](/experimental/fluidui/reference/components/card-stack/)
![Create an account라는 제목과 Step 1 of 3가 표시된 카드. 뒤에는 카드 두 장의 가장자리가 보이고, 오른쪽 아래에는 이전 및 다음 화살표와 1 / 3 카운터가 있음](/assets/fluidui/reference/card-stack-dark.webp?theme=dark)
![Create an account라는 제목과 Step 1 of 3가 표시된 카드. 뒤에는 카드 두 장의 가장자리가 보이고, 오른쪽 아래에는 이전 및 다음 화살표와 1 / 3 카운터가 있음](/assets/fluidui/reference/card-stack-light.webp?theme=light)
@end

## 레이아웃

@cards{cols="3"}
[플렉스](/experimental/fluidui/reference/components/flex/)
![릴리스 카드: Release 2.4 제목과 오른쪽의 Share 및 Publish 버튼이 있는 행, 여러 줄로 배치된 태그 행, 구분선, 왼쪽에 날짜와 오른쪽에 크기가 표시된 바닥글로 구성됨](/assets/fluidui/reference/flex-dark.webp?theme=dark)
![릴리스 카드: Release 2.4 제목과 오른쪽의 Share 및 Publish 버튼이 있는 행, 여러 줄로 배치된 태그 행, 구분선, 왼쪽에 날짜와 오른쪽에 크기가 표시된 바닥글로 구성됨](/assets/fluidui/reference/flex-light.webp?theme=light)
---
[그리드](/experimental/fluidui/reference/components/grid/)
![한 행에 배치된 같은 크기의 Visitors, Orders, Revenue 카드 세 개. 각 카드에는 큰 숫자가 표시되며, 그 아래에는 텍스트 한 줄이 있는 네 번째 Summary 카드가 전체 너비로 배치됨](/assets/fluidui/reference/grid-dark.webp?theme=dark)
![한 행에 배치된 같은 크기의 Visitors, Orders, Revenue 카드 세 개. 각 카드에는 큰 숫자가 표시되며, 그 아래에는 텍스트 한 줄이 있는 네 번째 Summary 카드가 전체 너비로 배치됨](/assets/fluidui/reference/grid-light.webp?theme=light)
---
[스크롤 영역](/experimental/fluidui/reference/components/scroll-area/)
![2.30.0부터 아래로 이어지는 버전 목록을 보여 주는 윤곽선 상자. 목록은 상자 아래쪽에서 잘리고 스크롤바가 있으며, 그 아래에는 목록을 스크롤하라는 문구가 있음](/assets/fluidui/reference/scroll-area-dark.webp?theme=dark)
![2.30.0부터 아래로 이어지는 버전 목록을 보여 주는 윤곽선 상자. 목록은 상자 아래쪽에서 잘리고 스크롤바가 있으며, 그 아래에는 목록을 스크롤하라는 문구가 있음](/assets/fluidui/reference/scroll-area-light.webp?theme=light)
---
[크기 조절](/experimental/fluidui/reference/components/resizable/)
![왼쪽의 Folders 카드와 오른쪽의 Message 카드가 나란히 배치되어 있고, 그 사이에는 그립 핸들이 있는 구분선이 있음](/assets/fluidui/reference/resizable-dark.webp?theme=dark)
![왼쪽의 Folders 카드와 오른쪽의 Message 카드가 나란히 배치되어 있고, 그 사이에는 그립 핸들이 있는 구분선이 있음](/assets/fluidui/reference/resizable-light.webp?theme=light)
---
[도킹 작업 영역](/experimental/fluidui/reference/components/dock-workspace/)
![왼쪽에는 Files 탭 그룹, 오른쪽 위에는 main.go 및 notes.md 편집기 그룹, 그 아래에는 Console 그룹이 있는 작업 영역. 각 그룹에는 탭 표시줄이 있음](/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark)
![왼쪽에는 Files 탭 그룹, 오른쪽 위에는 main.go 및 notes.md 편집기 그룹, 그 아래에는 Console 그룹이 있는 작업 영역. 각 그룹에는 탭 표시줄이 있음](/assets/fluidui/reference/dock-workspace-light.webp?theme=light)
---
[방향](/experimental/fluidui/reference/components/direction/)
![오른쪽에서 왼쪽으로 배치된 폼: 오른쪽에 사용자 이름을 나타내는 아랍어 레이블, 아랍어 플레이스홀더 텍스트가 있는 텍스트 필드, 오른쪽 가장자리부터 배치된 아랍어 Save 및 Cancel 버튼 두 개가 있음](/assets/fluidui/reference/direction-dark.webp?theme=dark)
![오른쪽에서 왼쪽으로 배치된 폼: 오른쪽에 사용자 이름을 나타내는 아랍어 레이블, 아랍어 플레이스홀더 텍스트가 있는 텍스트 필드, 오른쪽 가장자리부터 배치된 아랍어 Save 및 Cancel 버튼 두 개가 있음](/assets/fluidui/reference/direction-light.webp?theme=light)
---
[이동 및 확대/축소](/experimental/fluidui/reference/components/pan-zoom/)
![Launch poster라는 제목의 카드가 있는 점무늬 캔버스. 스크롤하여 확대하거나 축소하고 배경을 드래그하여 이동하라는 텍스트 한 줄이 있음](/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark)
![Launch poster라는 제목의 카드가 있는 점무늬 캔버스. 스크롤하여 확대하거나 축소하고 배경을 드래그하여 이동하라는 텍스트 한 줄이 있음](/assets/fluidui/reference/pan-zoom-light.webp?theme=light)
@end

## 데이터

@cards{cols="3"}
[데이터 그리드](/experimental/fluidui/reference/components/data-grid/)
![Name, Kind, Size, Modified 열로 구성된 파일 데이터 그리드. 정렬 및 크기 조절 핸들이 있는 헤더와 행 수, 페이지 크기, 페이지 컨트롤이 있는 바닥글이 있음](/assets/fluidui/reference/data-grid-dark.webp?theme=dark)
![Name, Kind, Size, Modified 열로 구성된 파일 데이터 그리드. 정렬 및 크기 조절 핸들이 있는 헤더와 행 수, 페이지 크기, 페이지 컨트롤이 있는 바닥글이 있음](/assets/fluidui/reference/data-grid-light.webp?theme=light)
---
[표](/experimental/fluidui/reference/components/table/)
![Invoice, Customer, Status, Amount 열로 구성된 송장 네 개의 표. 금액은 오른쪽 정렬되어 있음](/assets/fluidui/reference/table-dark.webp?theme=dark)
![Invoice, Customer, Status, Amount 열로 구성된 송장 네 개의 표. 금액은 오른쪽 정렬되어 있음](/assets/fluidui/reference/table-light.webp?theme=light)
---
[데이터 표](/experimental/fluidui/reference/components/data-table/)
![검색 상자, Columns 버튼, 정렬 가능한 열 헤더, 각 행의 체크박스, 페이지 컨트롤과 선택 개수가 표시된 바닥글이 있는 송장 데이터 표](/assets/fluidui/reference/data-table-dark.webp?theme=dark)
![검색 상자, Columns 버튼, 정렬 가능한 열 헤더, 각 행의 체크박스, 페이지 컨트롤과 선택 개수가 표시된 바닥글이 있는 송장 데이터 표](/assets/fluidui/reference/data-table-light.webp?theme=light)
---
[트리 보기](/experimental/fluidui/reference/components/tree-view/)
![cmd 및 internal 폴더가 펼쳐진 Go 프로젝트 트리. 파일 아이콘과 각 이름 뒤의 파일 크기가 표시되며 server 파일이 선택되어 있음](/assets/fluidui/reference/tree-view-dark.webp?theme=dark)
![cmd 및 internal 폴더가 펼쳐진 Go 프로젝트 트리. 파일 아이콘과 각 이름 뒤의 파일 크기가 표시되며 server 파일이 선택되어 있음](/assets/fluidui/reference/tree-view-light.webp?theme=light)
---
[가상 목록](/experimental/fluidui/reference/components/virtual-list/)
![고정폭 글꼴로 표시된 번호가 매겨진 로그 줄의 스크롤 목록. 아래에는 어떤 줄인지 알려 주는 문구가 있음](/assets/fluidui/reference/virtual-list-dark.webp?theme=dark)
![고정폭 글꼴로 표시된 번호가 매겨진 로그 줄의 스크롤 목록. 아래에는 어떤 줄인지 알려 주는 문구가 있음](/assets/fluidui/reference/virtual-list-light.webp?theme=light)
---
[가상 그리드](/experimental/fluidui/reference/components/virtual-grid/)
![각각 색상이 있는 미리 보기와 파일 이름을 포함하는 사진 카드 그리드. 카드 하나가 선택되어 있고 아래에는 어떤 카드인지 알려 주는 문구가 있음](/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark)
![각각 색상이 있는 미리 보기와 파일 이름을 포함하는 사진 카드 그리드. 카드 하나가 선택되어 있고 아래에는 어떤 카드인지 알려 주는 문구가 있음](/assets/fluidui/reference/virtual-grid-light.webp?theme=light)
---
[차트](/experimental/fluidui/reference/components/chart/)
![6개월간의 월별 방문 수를 보여 주는 막대 차트. 각 월마다 파란색 Web 막대와 두 번째 Mobile 막대가 있고, 범례와 그 아래 텍스트 한 줄이 있음](/assets/fluidui/reference/chart-dark.webp?theme=dark)
![6개월간의 월별 방문 수를 보여 주는 막대 차트. 각 월마다 파란색 Web 막대와 두 번째 Mobile 막대가 있고, 범례와 그 아래 텍스트 한 줄이 있음](/assets/fluidui/reference/chart-light.webp?theme=light)
---
[허니콤](/experimental/fluidui/reference/components/honeycomb/)
![도시별 육각형 타일로 구성된 제목 있는 그리드. 각 타일에는 주문 수가 표시되며, 그 수에 따라 연한 보라색에서 진한 보라색까지 음영 처리되어 있고 아래에는 18부터 95까지의 범례가 있음](/assets/fluidui/reference/honeycomb-dark.webp?theme=dark)
![도시별 육각형 타일로 구성된 제목 있는 그리드. 각 타일에는 주문 수가 표시되며, 그 수에 따라 연한 보라색에서 진한 보라색까지 음영 처리되어 있고 아래에는 18부터 95까지의 범례가 있음](/assets/fluidui/reference/honeycomb-light.webp?theme=light)
---
[인스펙터 목록](/experimental/fluidui/reference/components/inspector-list/)
![button.primary의 CSS 선언 목록. 각 선언에는 체크박스, 이름, 값, 소스 줄이 있으며, 색상 하나에는 파란색 견본이 표시되고 선언 하나에는 취소선이 그어져 있음](/assets/fluidui/reference/inspector-list-dark.webp?theme=dark)
![button.primary의 CSS 선언 목록. 각 선언에는 체크박스, 이름, 값, 소스 줄이 있으며, 색상 하나에는 파란색 견본이 표시되고 선언 하나에는 취소선이 그어져 있음](/assets/fluidui/reference/inspector-list-light.webp?theme=light)
---
[개요 보기](/experimental/fluidui/reference/components/outline-view/)
![html, body, main이 펼쳐진 HTML 문서의 개요. 각 요소는 태그로 표시되며, 아래에는 어떤 요소가 선택되었는지 알려 주는 문구가 있음](/assets/fluidui/reference/outline-view-dark.webp?theme=dark)
![html, body, main이 펼쳐진 HTML 문서의 개요. 각 요소는 태그로 표시되며, 아래에는 어떤 요소가 선택되었는지 알려 주는 문구가 있음](/assets/fluidui/reference/outline-view-light.webp?theme=light)
---
[박스 모델](/experimental/fluidui/reference/components/box-model/)
![320 × 96 크기의 콘텐츠 상자를 둘러싸며 margin, border, padding이라는 레이블이 붙은 중첩 상자](/assets/fluidui/reference/box-model-dark.webp?theme=dark)
![320 × 96 크기의 콘텐츠 상자를 둘러싸며 margin, border, padding이라는 레이블이 붙은 중첩 상자](/assets/fluidui/reference/box-model-light.webp?theme=light)
---
[픽셀 그리드](/experimental/fluidui/reference/components/pixel-grid/)
![빨간색 셀로 하트 모양을 만든 셀 그리드와 포인터가 위치한 행과 열을 알려 주는 아래쪽 문구](/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark)
![빨간색 셀로 하트 모양을 만든 셀 그리드와 포인터가 위치한 행과 열을 알려 주는 아래쪽 문구](/assets/fluidui/reference/pixel-grid-light.webp?theme=light)
---
[포스 그래프](/experimental/fluidui/reference/components/force-graph/)
![선으로 연결된 색색의 원으로 일곱 개의 Go 패키지를 나타낸 그래프와 선택된 server 패키지의 이름을 표시하는 아래쪽 문구](/assets/fluidui/reference/force-graph-dark.webp?theme=dark)
![선으로 연결된 색색의 원으로 일곱 개의 Go 패키지를 나타낸 그래프와 선택된 server 패키지의 이름을 표시하는 아래쪽 문구](/assets/fluidui/reference/force-graph-light.webp?theme=light)
---
[플로](/experimental/fluidui/reference/components/flow/)
![점선 배경의 워크플로 캔버스에서 Webhook 노드가 Validate 및 Save 노드에 연결되고, 이 두 노드가 모두 Notify 노드에 연결되어 있으며 화살표와 레이블이 한 줄에 표시된 모습](/assets/fluidui/reference/flow-dark.webp?theme=dark)
![점선 배경의 워크플로 캔버스에서 Webhook 노드가 Validate 및 Save 노드에 연결되고, 이 두 노드가 모두 Notify 노드에 연결되어 있으며 화살표와 레이블이 한 줄에 표시된 모습](/assets/fluidui/reference/flow-light.webp?theme=light)
@end

## 문서

@cards{cols="3"}
[Markdown 뷰](/experimental/fluidui/reference/components/markdown-view/)
![Getting started 제목, 링크, 명령을 담은 2열 표, Go 코드 블록 및 마지막 링크를 표시하는 아래쪽 문구가 있는 Markdown 문서](/assets/fluidui/reference/markdown-view-dark.webp?theme=dark)
![Getting started 제목, 링크, 명령을 담은 2열 표, Go 코드 블록 및 마지막 링크를 표시하는 아래쪽 문구가 있는 Markdown 문서](/assets/fluidui/reference/markdown-view-light.webp?theme=light)
---
[텍스트 뷰](/experimental/fluidui/reference/components/text-view/)
![줄 번호가 있고 키워드, 문자열 및 함수 호출이 구문별 색상으로 표시된 Go 소스 파일](/assets/fluidui/reference/text-view-dark.webp?theme=dark)
![줄 번호가 있고 키워드, 문자열 및 함수 호출이 구문별 색상으로 표시된 Go 소스 파일](/assets/fluidui/reference/text-view-light.webp?theme=light)
---
[리치 텍스트 편집기](/experimental/fluidui/reference/components/rich-text-editor/)
![제목, 굵은 글꼴과 기울임꼴 단어가 포함된 문단 및 글머리 기호 목록으로 구성된 릴리스 정보를 담고 있으며 아래에 문자 수가 표시된 편집기](/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark)
![제목, 굵은 글꼴과 기울임꼴 단어가 포함된 문단 및 글머리 기호 목록으로 구성된 릴리스 정보를 담고 있으며 아래에 문자 수가 표시된 편집기](/assets/fluidui/reference/rich-text-editor-light.webp?theme=light)
---
[Diff 뷰](/experimental/fluidui/reference/components/diff-view/)
![왼쪽에 줄 번호가 있고 Go 함수에서 삭제된 한 줄은 빨간색, 추가된 두 줄은 녹색으로 표시된 통합 diff](/assets/fluidui/reference/diff-view-dark.webp?theme=dark)
![왼쪽에 줄 번호가 있고 Go 함수에서 삭제된 한 줄은 빨간색, 추가된 두 줄은 녹색으로 표시된 통합 diff](/assets/fluidui/reference/diff-view-light.webp?theme=light)
---
[터미널](/experimental/fluidui/reference/components/terminal/)
![위쪽에 Run tests 버튼이 있고 녹색 프롬프트, go test 명령, 통과한 패키지를 나타내는 한 줄, 빨간색 FAIL이 있는 한 줄 및 새 프롬프트가 표시된 터미널](/assets/fluidui/reference/terminal-dark.webp?theme=dark)
![위쪽에 Run tests 버튼이 있고 녹색 프롬프트, go test 명령, 통과한 패키지를 나타내는 한 줄, 빨간색 FAIL이 있는 한 줄 및 새 프롬프트가 표시된 터미널](/assets/fluidui/reference/terminal-light.webp?theme=light)
@end

## 미디어

@cards{cols="3"}
[지도](/experimental/fluidui/reference/components/map/)
![London, Paris 및 Berlin을 나타내는 세 개의 마커, 한쪽 모서리의 확대/축소 버튼과 아래쪽의 저작자 표시 문구가 있는 서유럽 지도와 그 위에 마커를 드래그하고 스크롤하고 클릭하라고 안내하는 문구](/assets/fluidui/reference/map-dark.webp?theme=dark)
![London, Paris 및 Berlin을 나타내는 세 개의 마커, 한쪽 모서리의 확대/축소 버튼과 아래쪽의 저작자 표시 문구가 있는 서유럽 지도와 그 위에 마커를 드래그하고 스크롤하고 클릭하라고 안내하는 문구](/assets/fluidui/reference/map-light.webp?theme=light)
---
[PDF 뷰어](/experimental/fluidui/reference/components/pdf-viewer/)
![페이지 이동 화살표, 페이지 입력란 및 확대/축소 버튼으로 구성된 도구 모음과 왼쪽의 페이지 미리 보기 열이 있으며, 그 옆에는 교회 첨탑 아래 알록달록한 집들이 늘어선 항구 도시를 그린 This is Wales 브로슈어 표지가 표시된 PDF 뷰어](/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark)
![페이지 이동 화살표, 페이지 입력란 및 확대/축소 버튼으로 구성된 도구 모음과 왼쪽의 페이지 미리 보기 열이 있으며, 그 옆에는 교회 첨탑 아래 알록달록한 집들이 늘어선 항구 도시를 그린 This is Wales 브로슈어 표지가 표시된 PDF 뷰어](/assets/fluidui/reference/pdf-viewer-light.webp?theme=light)
---
[이미지 비교](/experimental/fluidui/reference/components/image-comparison/)
![수직 구분선 왼쪽에는 차가운 색조로, 오른쪽에는 따뜻한 색조로 각각 그린 같은 풍경과 모서리의 Original 및 Graded 레이블, 구분선 위의 둥근 핸들](/assets/fluidui/reference/image-comparison-dark.webp?theme=dark)
![수직 구분선 왼쪽에는 차가운 색조로, 오른쪽에는 따뜻한 색조로 각각 그린 같은 풍경과 모서리의 Original 및 Graded 레이블, 구분선 위의 둥근 핸들](/assets/fluidui/reference/image-comparison-light.webp?theme=light)
---
[동영상](/experimental/fluidui/reference/components/video/)
![Casi의 뮤직비디오 Lion이 재생되고 있으며 아래에 일시 정지, 타임라인, 시간, 음소거, 볼륨 및 전체 화면 컨트롤이 한 줄로 표시된 모습](/assets/fluidui/reference/video-dark.webp?theme=dark)
![Casi의 뮤직비디오 Lion이 재생되고 있으며 아래에 일시 정지, 타임라인, 시간, 음소거, 볼륨 및 전체 화면 컨트롤이 한 줄로 표시된 모습](/assets/fluidui/reference/video-light.webp?theme=light)
@end

## 대화

@cards{cols="3"}
[대화](/experimental/fluidui/reference/components/conversation/)
![사용자와 어시스턴트 간의 채팅으로, 두 개의 사용자 메시지와 완료로 표시된 Read config.go 행 및 실행 중으로 표시된 Run go test 행이 포함된 어시스턴트 답변](/assets/fluidui/reference/conversation-dark.webp?theme=dark)
![사용자와 어시스턴트 간의 채팅으로, 두 개의 사용자 메시지와 완료로 표시된 Read config.go 행 및 실행 중으로 표시된 Run go test 행이 포함된 어시스턴트 답변](/assets/fluidui/reference/conversation-light.webp?theme=light)
---
[메시지 스크롤러](/experimental/fluidui/reference/components/message-scroller/)
![Today 마커 다음에 사용자와 CI의 메시지가 번갈아 이어지고 오른쪽에 스크롤 막대가 있는 스크롤 기록](/assets/fluidui/reference/message-scroller-dark.webp?theme=dark)
![Today 마커 다음에 사용자와 CI의 메시지가 번갈아 이어지고 오른쪽에 스크롤 막대가 있는 스크롤 기록](/assets/fluidui/reference/message-scroller-light.webp?theme=light)
---
[메시지](/experimental/fluidui/reference/components/message/)
![오른쪽의 사용자 메시지, 왼쪽에 Seen 상태와 Reply 및 Copy 동작이 표시된 Riley의 메시지, Riley가 참여했다는 시스템 알림으로 구성된 세 개의 메시지](/assets/fluidui/reference/message-dark.webp?theme=dark)
![오른쪽의 사용자 메시지, 왼쪽에 Seen 상태와 Reply 및 Copy 동작이 표시된 Riley의 메시지, Riley가 참여했다는 시스템 알림으로 구성된 세 개의 메시지](/assets/fluidui/reference/message-light.webp?theme=light)
---
[말풍선](/experimental/fluidui/reference/components/bubble/)
![Lunch at noon이라고 적힌 수신 말풍선과 오른쪽에 Like 반응 및 반응 수가 표시된 발신 말풍선 2](/assets/fluidui/reference/bubble-dark.webp?theme=dark)
![Lunch at noon이라고 적힌 수신 말풍선과 오른쪽에 Like 반응 및 반응 수가 표시된 발신 말풍선 2](/assets/fluidui/reference/bubble-light.webp?theme=light)
---
[메시지 작성기](/experimental/fluidui/reference/components/composer/)
![Write a reply 자리표시자, Enter 및 Shift+Enter에 관한 안내와 Send 버튼이 있는 메시지 입력란 및 아래쪽의 상태 문구](/assets/fluidui/reference/composer-dark.webp?theme=dark)
![Write a reply 자리표시자, Enter 및 Shift+Enter에 관한 안내와 Send 버튼이 있는 메시지 입력란 및 아래쪽의 상태 문구](/assets/fluidui/reference/composer-light.webp?theme=light)
---
[프롬프트 입력](/experimental/fluidui/reference/components/prompt-input/)
![Ask the assistant to change something 자리표시자, 아래쪽의 안내와 Send 버튼이 있는 여러 줄 프롬프트 입력란 및 그 아래의 상태 문구](/assets/fluidui/reference/prompt-input-dark.webp?theme=dark)
![Ask the assistant to change something 자리표시자, 아래쪽의 안내와 Send 버튼이 있는 여러 줄 프롬프트 입력란 및 그 아래의 상태 문구](/assets/fluidui/reference/prompt-input-light.webp?theme=light)
---
[첨부 파일](/experimental/fluidui/reference/components/attachment/)
![제거 버튼이 있고 완료된 report.pdf, 60% 업로드된 design-assets.zip, 오류 상태인 contract.docx로 구성된 세 개의 파일 칩](/assets/fluidui/reference/attachment-dark.webp?theme=dark)
![제거 버튼이 있고 완료된 report.pdf, 60% 업로드된 design-assets.zip, 오류 상태인 contract.docx로 구성된 세 개의 파일 칩](/assets/fluidui/reference/attachment-light.webp?theme=light)
---
[마커](/experimental/fluidui/reference/components/marker/)
![메시지 위의 Today 마커와 그 아래에 새 활동이 여기에서 시작된다는 안내가 있는 Unread messages 마커](/assets/fluidui/reference/marker-dark.webp?theme=dark)
![메시지 위의 Today 마커와 그 아래에 새 활동이 여기에서 시작된다는 안내가 있는 Unread messages 마커](/assets/fluidui/reference/marker-light.webp?theme=light)
---
[추론](/experimental/fluidui/reference/components/reasoning/)
![두 개의 추론 행으로, 하나는 두 개의 Markdown 문단이 표시된 열린 Thought 행이고 다른 하나는 아직 실행 중인 Thinking 행](/assets/fluidui/reference/reasoning-dark.webp?theme=dark)
![두 개의 추론 행으로, 하나는 두 개의 Markdown 문단이 표시된 열린 Thought 행이고 다른 하나는 아직 실행 중인 Thinking 행](/assets/fluidui/reference/reasoning-light.webp?theme=light)
---
[도구 호출](/experimental/fluidui/reference/components/tool-call/)
![도구 호출 행 4개: 완료된 Read, 색상으로 표시된 diff가 펼쳐진 Edit, 실행 중인 Bash 행, 실패한 Bash 행](/assets/fluidui/reference/tool-call-dark.webp?theme=dark)
![도구 호출 행 4개: 완료된 Read, 색상으로 표시된 diff가 펼쳐진 Edit, 실행 중인 Bash 행, 실패한 Bash 행](/assets/fluidui/reference/tool-call-light.webp?theme=light)
---
[작업 그룹](/experimental/fluidui/reference/components/work-group/)
![명령 2개를 실행하고 파일 2개를 읽었다고 표시하는 접힌 작업 그룹과, 그 아래에 완료된 Read와 실행 중인 go test가 표시된 펼쳐진 실행 중 작업 그룹](/assets/fluidui/reference/work-group-dark.webp?theme=dark)
![명령 2개를 실행하고 파일 2개를 읽었다고 표시하는 접힌 작업 그룹과, 그 아래에 완료된 Read와 실행 중인 go test가 표시된 펼쳐진 실행 중 작업 그룹](/assets/fluidui/reference/work-group-light.webp?theme=light)
---
[작업 목록](/experimental/fluidui/reference/components/task-list/)
![4단계 목록: 첫 번째는 완료 표시, 두 번째는 실행 중 표시, 나머지 두 단계는 대기 중](/assets/fluidui/reference/task-list-dark.webp?theme=dark)
![4단계 목록: 첫 번째는 완료 표시, 두 번째는 실행 중 표시, 나머지 두 단계는 대기 중](/assets/fluidui/reference/task-list-light.webp?theme=light)
---
[계획 카드](/experimental/fluidui/reference/components/plan-card/)
![제목, 번호가 매겨진 3단계, 헤더의 메뉴 버튼, 계획 계속 및 계획 구현 버튼이 있고 아래에 상태 줄이 있는 계획 카드](/assets/fluidui/reference/plan-card-dark.webp?theme=dark)
![제목, 번호가 매겨진 3단계, 헤더의 메뉴 버튼, 계획 계속 및 계획 구현 버튼이 있고 아래에 상태 줄이 있는 계획 카드](/assets/fluidui/reference/plan-card-light.webp?theme=light)
---
[승인 요청](/experimental/fluidui/reference/components/approval-request/)
![고정폭 글꼴로 표시된 go test 명령과 실행 이유, 거부 및 승인 버튼과 더 보기 메뉴가 있는 승인 대기 줄을 보여 주며 아래에 상태 줄이 있는 명령 승인 카드](/assets/fluidui/reference/approval-request-dark.webp?theme=dark)
![고정폭 글꼴로 표시된 go test 명령과 실행 이유, 거부 및 승인 버튼과 더 보기 메뉴가 있는 승인 대기 줄을 보여 주며 아래에 상태 줄이 있는 명령 승인 카드](/assets/fluidui/reference/approval-request-light.webp?theme=light)
---
[설문지](/experimental/fluidui/reference/components/questionnaire/)
![첫 번째 질문인 작업 공간 선택과 개인 및 팀 선택지, 진행률 표시줄, 뒤로 및 계속 버튼이 있고 아래에 상태 줄이 있는 설문지](/assets/fluidui/reference/questionnaire-dark.webp?theme=dark)
![첫 번째 질문인 작업 공간 선택과 개인 및 팀 선택지, 진행률 표시줄, 뒤로 및 계속 버튼이 있고 아래에 상태 줄이 있는 설문지](/assets/fluidui/reference/questionnaire-light.webp?theme=light)
@end
