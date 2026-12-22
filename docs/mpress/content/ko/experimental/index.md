---
title: "실험적 기능"
description: "Wails v3에서 진행 중인 실험을 모아 둔 곳입니다. 실험의 내용과 존재 이유, 피드백을 제공하는 방법을 설명합니다."
slug: "experimental"
sourcePath: "experimental/index.md"
---

@note{type="caution" title="실험 기능이 있는 곳"}
이 섹션의 모든 기능은 정의상 실험입니다. 여기 있는 기능은 대부분 명시적으로 활성화해야 하며 기본적으로 꺼져 있습니다. 또한 릴리스 사이에 형태나 이름이 바뀌거나 완전히 제거될 수 있습니다. 잦은 변경에 대응할 준비가 되어 있지 않다면 핵심 기능을 이러한 실험에 의존해 구축하지 마세요.

@end

## "실험적"의 의미

Wails는 실험을 공개적으로 제공합니다. 실험은 사용자에게 일찍 선보일 만큼 유망하다고 판단했지만 아직 완전히 채택하기로 확정하지 않은 아이디어입니다. 실제 사용 사례를 통해 배운 뒤 Wails에서 영구적으로 지원할 기능으로 채택할지 결정하기 *때문에* 공개합니다.

따라서 이 섹션의 모든 기능에는 다음 사항이 적용됩니다.

- **명시적으로 활성화해야 합니다.** 실험은 `wails3`의 기본 동작을 절대 변경하지 않습니다. 사용자가 의도적으로 활성화해야 하며(일반적으로 환경 변수나 빌드 플래그 사용), 비활성화된 상태에서는 기존 워크플로가 전혀 바뀌지 않습니다. FluidUI 템플릿으로 프로젝트를 만들거나 `WAILS_EXP_FLUIDUI=1`을 사용하면 FluidUI가 활성화됩니다. Constructor는 예외입니다. `wails3 constructor`은 두 방법 없이도 작동하며, 이를 실행하는 것 자체가 활성화에 해당합니다. [활성화하기](/experimental/fluidui/#turn-it-on)를 참조하세요.
- **유지되지 않을 수도 있습니다.** 일부 실험은 안정적인 기능으로 발전합니다. 반면 알아볼 수 없을 정도로 재설계되거나 폐기되는 실험도 있습니다. 이미 확신하는 기능만 출시하기보다는 공개적으로 시도하고 빠르게 배우고자 합니다.
- **API는 아직 확정되지 않았습니다.** 실험이 형태를 갖춰 가는 동안 릴리스 사이에 이름, 플래그, 기본값 및 동작이 바뀔 수 있습니다. 변경 사항은 릴리스 노트에 명시하지만, 안정적인 기능과 동일한 수준의 안정성 보장을 기대해서는 안 됩니다.

## 여러분의 피드백이 필요합니다

이 부분이 중요합니다. 실험의 존속 여부는 실제 사용자의 피드백에 달려 있습니다. 이러한 실험 중 하나를 사용해 보셨다면 다음 사항을 꼭 알려 주세요.

- 프로젝트에서 제대로 작동했나요? 어디에서 문제가 발생했나요?
- 더 빠르고 명확하며 편리했나요? 아니면 전환할 가치가 없었나요?
- 기본적으로 사용하려면 어떤 조건이 충족되어야 하나요?

가장 유용한 피드백은 구체적입니다. 무엇을 실행했고, 어떤 결과를 예상했으며, 실제로 무슨 일이 일어났는지 알려 주세요. 각 실험에는 GitHub Discussions의 **실험** 카테고리에 전용 스레드가 있습니다.

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="실험 토론" href="https://github.com/wailsapp/wails/discussions/categories/experiments" description="사용 중인 실험의 스레드를 찾아 사용 결과와 발생한 문제 또는 부족한 점을 알려 주세요."}
@end

## 현재 진행 중인 실험

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="FluidUI" href="/experimental/fluidui/" description="웹 프런트엔드 없이 Go로 네이티브 데스크톱 애플리케이션을 빌드하세요. 인터페이스는 AI 에이전트가 확인하고 조작할 수 있으며 GPU로 렌더링되는 하나의 Go 파일입니다."}
@linkcard{title="Constructor" href="/experimental/constructor/" description="FluidUI 툴킷에서 뷰를 시각적으로 배치하고 Go에 연결한 뒤 애플리케이션을 빌드하고 패키징하세요."}
@linkcard{title="Wake" href="/experimental/wake/" description="네이티브 YAML 빌드 시스템을 사용해 보세요. 하나의 마법사에서 프로젝트를 생성하고 구성한 뒤 빌드하고 패키징하거나, Taskfile에서 단방향으로 마이그레이션하는 내용을 검토할 수 있습니다."}
@linkcard{title="CGO 없는 빌드" href="/experimental/purego/" description="CGO_ENABLED=0로 macOS 및 Linux 앱을 빌드하세요. C 툴체인이 필요 없으며 Docker 없이 크로스 컴파일할 수 있습니다. WAILS_PUREGO=1 또는 purego 빌드 태그로 활성화합니다."}
@end
