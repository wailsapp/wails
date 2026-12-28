---
title: "아바타 그룹"
description: "아바타 그룹은 여러 사람을 한 번에 겹쳐 쌓거나 나란히 표시합니다. 구성원 수가 Max보다 많으면 원을 Max개 표시하며, 마지막 원에는 나머지 인원수를 +N으로 표시합니다."
slug: "experimental/fluidui/reference/components/avatar-group"
sourcePath: "experimental/fluidui/reference/components/avatar-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-group-dark.webp?theme=dark" alt="넷의 원이 겹쳐 쌓여 있고 셋에는 이니셜이, 넷째에는 +3이 적혀 있으며, 그 아래에 더 큰 아바타 셋이 따로 나란히 놓인 모습" width="237" height="190">
<img src="/assets/fluidui/reference/avatar-group-light.webp?theme=light" alt="넷의 원이 겹쳐 쌓여 있고 셋에는 이니셜이, 넷째에는 +3이 적혀 있으며, 그 아래에 더 큰 아바타 셋이 따로 나란히 놓인 모습" width="237" height="190">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`를 반환하며, 창의 트리에서 요소를 받는 곳이라면 어디에나 넣을 수 있습니다.

```go
func avatarGroupExample() fluidui.Element {
	people := []fluidui.AvatarMember{
		{Name: "Maya Kim", Fallback: "MK"}, {Name: "Alex Lee", Fallback: "AL"},
		{Name: "Jon Reyes", Fallback: "JR"}, {Name: "Sam Ortiz", Fallback: "SO"},
		{Name: "Priya Nair", Fallback: "PN"}, {Name: "Tom Berg", Fallback: "TB"},
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		// Max counts the overflow circle, so six people with Max 4 show three and "+3".
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Design team", Max: 4, Size: 40}, people...),
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Reviewers", Layout: fluidui.AvatarGroupRow, Size: 40}, people[:3]...))
}
```

## API

### NewAvatarGroup

```go
func NewAvatarGroup(props AvatarGroupProps, members ...AvatarMember) Element
```

NewAvatarGroup은 유지되는 NewAvatar 위젯들을 플렉스 행에 구성하고, 멤버 수가 Max를 넘으면 포커스할 수 있는 오버플로 버튼을 추가합니다. 그룹은 레이블이 붙은 그룹 노드를 노출하고, 렌더링된 각 아바타는 멤버 이름을 노출하며, 오버플로 버튼은 키보드로 조작할 수 있는 버튼으로서 접근성 레이블과 툴팁에 숨겨진 멤버와 그 수를 나열합니다.

생성되는 자식 ID는 "\<id>::avatar:\<index>"와 "\<id>::overflow"입니다.

### AvatarGroupProps

```go
type AvatarGroupProps struct {
	Label      string
	Size       float64
	Max        int
	Layout     AvatarGroupLayout
	Overlap    float64
	Gap        float64
	Align      FlexAlign
	Ring       *color.NRGBA
	OnOverflow func()
}
```

AvatarGroupProps는 아바타의 가로 그룹을 구성합니다. Size의 기본값은 32 논리 픽셀이며 \[16, 96] 범위로 제한됩니다. Align의 기본값은 AlignCenter입니다.

AvatarGroupStack 모드에서 Overlap은 멤버 지름 중 다음 멤버에 가려지는 비율입니다. 영이면 0.25(기본 크기에서 여덟 픽셀)를 사용하며, 결과는 \[0, 0.9] 범위로 제한됩니다. AvatarGroupRow는 대신 Gap을 사용하며 기본값은 네 픽셀입니다.

Max는 오버플로 표시기를 포함하여 렌더링되는 원의 최대 개수입니다. 영이면 모든 멤버를 렌더링합니다. 예를 들어 멤버가 여덟이고 Max가 4이면 아바타 셋과 "+5" 표시기를 렌더링합니다.

Label은 그룹의 접근성 이름 앞에 붙고, 멤버 수는 자동으로 뒤에 덧붙습니다. Ring은 겹친 멤버 뒤의 구분선 색을 지정하며, nil이면 현재 테마의 배경을 따릅니다.

### AvatarMember

```go
type AvatarMember struct {
	Name     string
	Fallback string
	Image    *Bitmap
	Fit      ImageFit
}
```

AvatarMember는 AvatarGroup 안의 한 사람입니다. Name은 접근성 의미 정보와 오버플로 표시기의 툴팁에 쓰이며, 비어 있으면 Fallback을 사용합니다. Image와 Fit은 NewAvatar로 전달됩니다.

### AvatarGroupLayout

```go
type AvatarGroupLayout uint8
```

AvatarGroupLayout은 멤버를 어떻게 배치할지 선택합니다.

```go
const (
	// AvatarGroupStack overlaps members from left to right. This is the default.
	AvatarGroupStack AvatarGroupLayout = iota
	// AvatarGroupRow places members side by side with AvatarGroupProps.Gap.
	AvatarGroupRow
)
```

터미널에서 이 API를 읽으려면 위의 이름 중 하나를 넣어 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatarGroup`을 실행하세요.
