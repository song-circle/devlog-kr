# 마우스 감싸기 (가칭)

모니터를 두 대 이상 쓸 때, 커서를 **왼쪽 끝으로 계속 밀면 오른쪽 끝에서** 나오게 하는 작은 Windows 프로그램입니다. 반대 방향도 됩니다. **[내려받기 0.1.0](https://github.com/song-circle/devlog-kr/releases/tag/mouse-wrap-v0.1.0)** (무료, 설치 불필요)

- 끝에 부딪히기만 하면 넘어가지 않고, **0.2초 동안 계속 밀어야** 넘어갑니다. 그래서 모서리의 닫기 버튼이나 스크롤바는 평소처럼 누를 수 있습니다.
- 트레이 아이콘을 누르면 켜기/끄기와 넘기는 시간(바로 / 0.2초 / 0.4초)을 고를 수 있습니다.
- 마우스 버튼을 누르고 있거나, 게임처럼 커서를 창 안에 가둔 프로그램이 있으면 넘기지 않습니다.
- 커서 위치만 확인합니다. 저장하는 것은 넘기는 시간 설정 하나이고, 어디에도 보내지 않습니다.

## 한계
- 왼쪽·오른쪽만 넘깁니다. 위·아래와 모니터 한 대는 지원하지 않습니다.
- 관리자 권한으로 실행한 창(작업 관리자 등)이 앞에 있으면 동작하지 않을 수 있습니다.
- 윈도우를 켤 때 자동으로 시작되지 않습니다.

## 비슷한 프로그램
Microsoft [PowerToys의 CursorWrap](https://learn.microsoft.com/windows/powertoys/mouse-utilities)도 무료이고, 위·아래와 단축키까지 지원합니다. 다만 2026년 12월 기준으로 밀어야 넘어가는 설정은 없습니다([요청 #44855](https://github.com/microsoft/PowerToys/issues/44855)). 이미 PowerToys를 쓰고 끝에서 바로 넘어가는 게 편하다면 그쪽이 낫습니다. 둘을 동시에 켜지는 마세요.

## 빌드
Visual Studio 2022 Build Tools(MSVC, CMake)가 필요합니다.

```bash
cmake -S . -B build -G "Visual Studio 17 2022" -A x64
cmake --build build --config Release
ctest --test-dir build -C Release
```
