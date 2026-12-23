---
title: "설치"
description: "macOS, Windows 또는 Linux에서 Go와 wails3를 설치하고 FluidUI를 활성화한 다음, 컴퓨터에서 실행할 수 있는지 확인합니다."
slug: "experimental/fluidui/install"
sourcePath: "experimental/fluidui/install.md"
---

이 페이지에서는 컴퓨터를 사용할 준비를 합니다. 이 페이지를 마치면 `wails3`로 FluidUI 프로젝트를 만들고 실행할 수 있습니다.

## 필요한 항목

[Go 1.26](https://go.dev/dl/) 이상과 Git이 필요합니다. 렌더러와 텍스트 셰이퍼는 툴킷에 포함되어 있으므로 이를 위해 별도로 다운로드할 항목은 없습니다.

시스템에는 다음 항목도 필요합니다.

@tabs{sync-key="platform"}
[macOS]
Xcode Command Line Tools:

```sh
xcode-select --install
```

[Windows]
추가로 필요한 항목은 없습니다. C 컴파일러도 필요하지 않습니다.

[Linux]
C 컴파일러, `pkg-config`, GTK 4 및 WebKitGTK 6.0 개발 패키지가 필요합니다. Ubuntu 또는 Debian에서는 다음과 같이 설치합니다.

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

다른 배포판에서는 `wails3`을 설치한 후 `wails3 doctor`에서 필요한 항목을 확인할 수 있습니다.

FluidUI 창에는 GTK 4이 필요하므로 `wails3`은 FluidUI 프로젝트에서 `-tags gtk3`을 거부합니다.

@end

선택 사항인 휴대전화나 태블릿에서도 실행하려면 추가로 필요한 항목을 [휴대전화 및 태블릿](/experimental/fluidui/mobile/)에서 확인하세요.

## Go 및 wails3 설치

[Go](https://go.dev/dl/)를 설치하고 새 터미널을 연 다음 확인하세요.

```sh
go version
```

그런 다음 `wails3` 명령을 설치하세요.

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Go는 이 명령을 `GOPATH`의 `bin` 폴더에 저장합니다. 이 폴더가 `PATH`에 있어야 합니다. 터미널에서 `wails3`을 찾지 못하면 [PATH 확인](#path-)을 참조하세요.

## FluidUI 활성화

FluidUI는 실험적 기능이므로 요청하기 전에는 `wails3`에서 제공하지 않습니다. FluidUI 템플릿으로 프로젝트를 만들면 이 기능을 요청한 것으로 간주됩니다.

```sh
wails3 init -n myapp -t fluid-starter
```

프로젝트의 `wails.yaml`에 FluidUI 프로젝트임이 명시되어 있으므로(`native: true`), 해당 폴더에서는 그 밖의 항목을 설정하지 않아도 됩니다. 빌드한 애플리케이션은 아무 설정 없이 컴퓨터에서 실행됩니다.

`wails3 init -l`에서도 FluidUI 템플릿을 표시하려면 `WAILS_EXP_FLUIDUI`을 설정하세요.

@tabs{sync-key="platform"}
[macOS]
```sh
export WAILS_EXP_FLUIDUI=1
```

[Windows]
PowerShell에서는 다음과 같이 실행합니다.

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

[Linux]
```sh
export WAILS_EXP_FLUIDUI=1
```

@end

`wails3 constructor` 및 `wails3 mcp`은 FluidUI를 자체적으로 활성화합니다. 변수를 `0` 또는 `false`으로 설정하면 FluidUI 프로젝트와 `wails3 mcp` 모두에서 FluidUI가 비활성화됩니다. 단, `wails3 constructor`은 예외로 항상 FluidUI를 활성화합니다. 웹 프로젝트는 변경되지 않습니다.

FluidUI 프로젝트는 선택형 빌드 시스템인 [Wake](/experimental/yaml-builds/)로 빌드됩니다. `wails3`에서 해당 프로젝트에 Wake를 활성화하므로 `WAILS_EXP_USE_WAKE`을 직접 설정하지 않아도 됩니다.

## 설정 확인

이제 `wails3`이 설치되었으므로 감지된 항목을 확인하세요.

```sh
wails3 doctor
```

FluidUI 프로젝트 안에서 실행하면 웹 프로젝트에서만 사용하는 npm을 불필요한 항목으로 표시합니다. 다른 위치에서 실행하면 npm도 요구합니다. FluidUI에는 npm이 필요하지 않습니다.

## GPU가 없는 컴퓨터

FluidUI는 GPU로 그립니다. GPU가 없는 Windows 또는 Linux 가상 머신에서는 사용하는 모든 터미널에서 소프트웨어 렌더링을 활성화하세요. 활성화하지 않으면 애플리케이션이 시작을 거부하고 그 이유를 표시합니다. macOS에는 소프트웨어 렌더러가 없으므로 GPU가 필요합니다.

@tabs{sync-key="platform"}
[Windows]
PowerShell에서는 다음과 같이 실행합니다.

```powershell
$env:WAILS_FLUIDUI_SOFTWARE = "1"
```

[Linux]
```sh
export WAILS_FLUIDUI_SOFTWARE=1
```

@end

애플리케이션이 실행을 거부하면 Constructor의 Console에서 동일한 옵션을 버튼으로 제공하며, 데스크톱에서 빌드된 애플리케이션을 시작한 경우에는 대화 상자에서 제공합니다. [빌드 및 패키징](/experimental/fluidui/build/)을 참조하세요.

## PATH 확인

Wails가 이미 설치되어 있었다면 어떤 `wails3`이 실행되는지 확인하세요. `PATH`에서 앞에 있는 이전 버전은 `constructor` 또는 `edit`을 인식하지 못하며, 그 사실도 알리지 않습니다. 아무 문제가 없는 것처럼 도움말을 출력하고 종료합니다. Go의 `bin` 폴더를 맨 앞에 배치한 후 확인하세요.

@tabs{sync-key="platform"}
[macOS]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

[Windows]
PowerShell에서는 다음과 같이 실행합니다.

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
wails3 version
```

[Linux]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

@end

`wails3`을 찾을 수 없거나 방금 설치한 버전이 아니라면 `PATH` 줄이 이 터미널에 적용되지 않은 것입니다. `which -a wails3`(PowerShell에서는 `where.exe wails3`)은 모든 복사본을 시도되는 순서대로 나열합니다.

## Cgo 및 크로스 컴파일

다른 시스템용으로 빌드하려는 경우가 아니라면 이 부분은 건너뛰어도 됩니다.

`wails3 build`, `wails3 dev` 및 Constructor는 웹 프로젝트와 마찬가지로 macOS와 Linux에서는 cgo를 사용하고 Windows에서는 사용하지 않고 프로젝트를 빌드합니다. 일반 `go build`도 사용할 수 있습니다. 다른 시스템용 빌드는 웹 프로젝트와 동일한 방식으로 작동합니다. macOS 또는 Linux에서는 Docker나 Podman을 사용하며, Windows에서는 컨테이너가 실행되지 않으므로 Windows용으로만 빌드할 수 있습니다. Constructor의 **Tools** 탭에는 누락된 항목이 표시됩니다.

C 컴파일러나 개발 패키지 없이 cgo를 사용하지 않고 빌드하려면 `wails.yaml`의 각 macOS 및 Linux 대상에 `CGO_ENABLED: "0"`을 설정하세요. 휴대전화는 항상 cgo를 사용해 빌드되므로 전체 빌드가 아니라 데스크톱 대상에 설정해야 합니다.

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

그러면 해당 대상은 Go 전용 백엔드를 사용하므로 Windows를 포함한 다른 모든 시스템에서 컨테이너 없이 빌드하고 패키징할 수 있습니다. 이 설정을 생략한 대상은 계속 cgo를 사용합니다. cgo로 작성된 패키지를 가져오는 프로젝트는 이 방식으로 빌드할 수 없습니다.

다음: [빠른 시작](/experimental/fluidui/first-app/).
