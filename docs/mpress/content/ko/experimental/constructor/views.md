---
title: "뷰 파일"
description: "뷰는 일반 JSON 파일로 화면을 기술하며, Go의 FluidUI와 동일한 위젯으로 구성되고 애플리케이션 실행 중에도 변경됩니다."
slug: "experimental/constructor/views"
sourcePath: "experimental/constructor/views.md"
---

뷰는 화면을 기술하는 일반 파일입니다. Go 코드와 동일한 위젯으로 컴파일되며, 실행 중인 애플리케이션은 컴파일 없이 파일을 저장하는 즉시 뷰를 다시 그립니다. 이 섹션에서는 Constructor로 만든 프로젝트를 사용합니다.

@image{light="/assets/constructor/view-json-light.webp" dark="/assets/constructor/view-json-dark.webp" alt="Constructor의 Code 단계에서 연 preferences.view.json: 프로젝트 파일 옆에 표시된 뷰의 JSON" expand}

## 프로젝트의 파일

프로젝트를 둘러보세요. 다음은 작업하게 될 파일입니다.

| 파일 | 용도 |
| --- | --- |
| `views/preferences.view.json` | 인터페이스 |
| `views/preferences.go` | 인터페이스의 기반이 되는 상태와 액션 |
| `main.go` | 애플리케이션을 시작하고 창을 엽니다 |
| `AGENTS.md` | 프로젝트에서 작업하는 AI 에이전트를 위한 지침 |

`views/`의 나머지 항목은 모두 생성된 파일입니다.

## 실행 중에 변경하기

애플리케이션을 계속 실행해 두세요. 편집기에서 `views/preferences.view.json`을 열고 제목을 찾아 텍스트를 변경하세요.

```json
{ "id": "title", "type": "heading", "props": { "text": "Hello from a file", "level": 2 } }
```

저장하세요. 컴파일 없이 창이 즉시 업데이트되며, 폼에 입력한 내용도 그대로 유지됩니다. 상태는 Go에 있고 뷰만 다시 그렸기 때문입니다. Go 코드를 변경하면 애플리케이션이 다시 시작되지만, 애플리케이션이 유지하던 내용은 대부분 복원됩니다. 자세한 내용은 [다시 빌드해도 상태 유지하기](/experimental/fluidui/rebuild-state/)에서 설명합니다.

### 실수해 보기

이제 일부러 실수해 보세요. `"heading"`을 `"headng"`으로 변경하고 저장하세요. 창에는 마지막으로 정상 작동한 버전이 유지되고 무엇이 잘못되었는지 표시됩니다. 오류를 수정한 뒤 다시 저장하세요.

다음: [뷰를 Go에 연결하기](/experimental/constructor/go/).
