#pragma once
#include <windows.h>

// p가 모니터 전체의 왼쪽/오른쪽 바깥으로 나갔으면 반대편 끝 좌표를 to에 넣고 방향(-1/1)을 돌려준다. 아니면 0.
int wrap_target(const RECT *mon, int n, POINT p, POINT *to);

typedef struct {
    int side;          // 지금 밀고 있는 쪽 (-1/1), 없으면 0
    DWORD start, last; // 밀기 시작한 시각, 마지막으로 민 시각 (ms)
} Push;

// 같은 쪽 끝을 hold_ms 동안 계속 밀었으면 TRUE.
BOOL push_ready(Push *s, int side, DWORD now, DWORD hold_ms);
