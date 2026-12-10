---
title: "Myna"
description: "동영상 하나를 모든 소셜 네트워크에, 데스크톱에서 게시"
slug: "community/showcase/myna"
sourcePath: "community/showcase/myna.md"
---

![Myna 스크린샷](/assets/showcase-images/myna.webp)

Myna는 같은 동영상을 YouTube, TikTok, LinkedIn, Instagram, Bluesky, X에 계정마다 다른 시간으로 게시하고 예약하는 오픈 소스 데스크톱 앱입니다. macOS, Windows, Linux에서 실행되며, 앱 창에서 직접 쓰거나 내장된 명령줄과 MCP 서버를 통해 AI 에이전트가 사용할 수 있습니다.

계정은 24개 단어로 된 ID이며, 기기들은 Kolo 라이브러리를 통해 게시물 목록을 피어 투 피어 방식으로 암호화해 서로 동기화합니다. 동영상은 저장되지 않고 사용자가 직접 발급받은 개발자 키로 컴퓨터에서 각 플랫폼으로 바로 전송됩니다. 기기들은 기본적으로 Kolo의 공개 진입 노드를 통해 서로를 찾으며, 이 노드는 연결 메타데이터를 볼 수 있습니다. 두 기기가 직접 연결되지 않을 때는 선택적 릴레이가 암호화된 동기화를 중계합니다. Wails 3, Go, React로 만들었습니다.

[웹사이트](https://myna.ciranda.dev) | [GitHub](https://github.com/ciranda-dev/myna)
