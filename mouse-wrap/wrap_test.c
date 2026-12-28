#undef NDEBUG
#include <assert.h>
#include <stdio.h>
#include "wrap.h"

static void check(const RECT *m, int n, LONG x, LONG y, int side, LONG tx, LONG ty)
{
    POINT p = {x, y}, to = {0, 0};
    assert(wrap_target(m, n, p, &to) == side);
    if (side) assert(to.x == tx && to.y == ty);
}

int main(void)
{
    // 같은 크기 두 대
    RECT same[] = {{2560, 0, 5120, 1440}, {0, 0, 2560, 1440}};
    check(same, 2, -1, 700, -1, 5115, 700);
    check(same, 2, 5120, 700, 1, 4, 700);
    check(same, 2, 0, 700, 0, 0, 0);
    check(same, 2, 5119, 700, 0, 0, 0);
    check(same, 2, 2560, 700, 0, 0, 0);     // 두 모니터 사이
    check(same, 2, 100, -5, 0, 0, 0);       // 위쪽은 넘기지 않는다
    check(same, 2, -3, -5, -1, 5115, 0);    // 모서리
    // 주 모니터 왼쪽에 작은 모니터가 아래로 어긋나 있음 (음수 좌표)
    RECT skew[] = {{0, 0, 2560, 1440}, {-1920, 600, 0, 1680}};
    check(skew, 2, 2560, 100, 1, -1916, 600);
    check(skew, 2, -1921, 1600, -1, 2555, 1439);
    // 오른쪽 끝에 위아래로 두 대
    RECT stack[] = {{0, 0, 1920, 2160}, {1920, 0, 3840, 1080}, {1920, 1080, 3840, 2160}};
    check(stack, 3, -1, 1500, -1, 3835, 1500);
    // 한 대뿐이면 넘기지 않는다
    check(same, 1, 2000, 700, 0, 0, 0);

    Push s = {0};
    assert(!push_ready(&s, 1, 1000, 200));
    assert(!push_ready(&s, 1, 1090, 200));
    assert(!push_ready(&s, 1, 1180, 200));
    assert(push_ready(&s, 1, 1200, 200));
    assert(!push_ready(&s, 1, 1210, 200));  // 넘어간 뒤에는 다시 센다
    assert(!push_ready(&s, 1, 1500, 200));  // 멈췄다가 다시 밀면 다시 센다
    assert(!push_ready(&s, -1, 1510, 200)); // 반대쪽도 다시 센다
    assert(push_ready(&s, 1, 5000, 0));     // 바로 넘어가기
    s.side = 1; s.start = s.last = 0xFFFFFFC0u;
    assert(!push_ready(&s, 1, 0x10, 200));  // 시각이 한 바퀴 돌아도(49.7일) 문제없음
    assert(push_ready(&s, 1, 0x10 + 90, 150));
    puts("ok");
    return 0;
}
