#include "wrap.h"
#include <stdlib.h>
#include <limits.h>

// 넘어간 자리에서 손이 1~2픽셀 떨려도 되돌아가지 않게 끝에서 조금 안쪽에 놓는다
#define INSET 4
// 이만큼 밀지 않으면 처음부터 다시 센다
#define PUSH_GAP_MS 100

int wrap_target(const RECT *mon, int n, POINT p, POINT *to)
{
    if (n < 2) return 0;

    LONG left = mon[0].left, right = mon[0].right;
    for (int i = 1; i < n; i++) {
        left = min(left, mon[i].left);
        right = max(right, mon[i].right);
    }
    int side = p.x < left ? -1 : p.x >= right ? 1 : 0;
    if (!side) return 0;

    // 반대편 끝에 붙은 모니터 중 지금 높이와 가장 가까운 것. 높이가 안 맞으면 그 모니터 안으로 당긴다.
    LONG best = LONG_MAX;
    for (int i = 0; i < n; i++) {
        if (side < 0 ? mon[i].right != right : mon[i].left != left) continue;
        LONG y = max(mon[i].top, min(p.y, mon[i].bottom - 1));
        LONG dist = labs(y - p.y);
        if (dist < best) {
            best = dist;
            to->x = side < 0 ? right - 1 - INSET : left + INSET;
            to->y = y;
        }
    }
    return side;
}

BOOL push_ready(Push *s, int side, DWORD now, DWORD hold_ms)
{
    if (s->side != side || now - s->last > PUSH_GAP_MS) {
        s->side = side;
        s->start = now;
    }
    s->last = now;
    if (now - s->start < hold_ms) return FALSE;
    s->side = 0;
    return TRUE;
}
