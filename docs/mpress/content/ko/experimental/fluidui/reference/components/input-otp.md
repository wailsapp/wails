---
title: "OTP 입력"
description: "OTP 입력은 짧은 코드를 별도의 셀에 한 문자씩 입력받으며, 포커스를 자동으로 이동하고 붙여넣기를 지원합니다. 코드 입력이 완료되면 알려 줍니다."
slug: "experimental/fluidui/reference/components/input-otp"
sourcePath: "experimental/fluidui/reference/components/input-otp.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-otp-dark.webp?theme=dark" alt="3개씩 두 그룹으로 나뉜 6개의 코드 셀에서 첫 3개 셀에 각각 4, 2, 8가 입력되어 있고, 그 위에 6자리 코드를 입력하라는 문구가 표시된 모습" width="415" height="147">
<img src="/assets/fluidui/reference/input-otp-light.webp?theme=light" alt="3개씩 두 그룹으로 나뉜 6개의 코드 셀에서 첫 3개 셀에 각각 4, 2, 8가 입력되어 있고, 그 위에 6자리 코드를 입력하라는 문구가 표시된 모습" width="415" height="147">
</figure>

## 예제

위 그림을 그린 코드입니다. `Element`을 반환하며, 이를 허용하는 창 트리의 어느 위치에나 배치할 수 있습니다.

```go
func inputOTPExample() fluidui.Element {
	status := fluidui.NewText("Enter the six-digit code", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewInputOTP(fluidui.InputOTPProps{
			Value: "428",
			Options: fluidui.InputOTPOptions{
				Groups:     []int{3, 3},
				Pattern:    fluidui.OTPDigits,
				OnComplete: func(code string) { status.Widget.Text = "Code " + code + " entered" },
			},
		}),
		status)
}
```

## API

### NewInputOTP

```go
func NewInputOTP(props InputOTPProps) Element
```

### InputOTPProps

```go
type InputOTPProps struct {
	Value              string
	Options            InputOTPOptions
	Disabled, Invalid  bool
	OnChange, OnCommit func(string)
}
```

### InputOTPOptions

```go
type InputOTPOptions struct {
	MaxLength        int
	Groups           []int
	HideSeparators   bool
	Pattern          string
	PasteTransformer func(string) string
	OnComplete       func(string)
	// contains filtered or unexported fields
}
```

InputOTPOptions는 고정된 슬롯에 표시되는 하나의 편집 가능한 값을 구성합니다. MaxLength의 기본값은 6개의 rune 슬롯입니다. Groups는 해당 슬롯을 분할하며, nil이면 하나의 그룹을 사용합니다. 그룹은 빼기 기호로 구분하며, 이를 숨기면 8px 간격만 둡니다. Pattern은 Go regexp 문법을 사용하며, 입력하려는 비어 있지 않은 값 전체를 검사합니다. 전체 값이 일치해야 한다면 사용자 지정 표현식에 앵커를 지정하십시오. 빈 값은 항상 유효합니다. Pattern이 nil이거나 비어 있으면 모든 문자를 허용합니다. PasteTransformer는 패턴 검증 전에 실행되며, 예를 들어 복사한 인증 코드에서 하이픈을 제거할 수 있습니다. 입력, 클립보드 및 기록 메서드는 OTP 위젯 ID를 직접 사용합니다. Widget.Text가 값입니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputOTP`을 실행하십시오.
