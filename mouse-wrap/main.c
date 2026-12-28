// 마우스 감싸기: 모니터 전체의 왼쪽 끝을 계속 밀면 오른쪽 끝에서, 오른쪽 끝을 밀면 왼쪽 끝에서 커서가 나온다.
#include "wrap.h"
#include <shellapi.h>

#define WM_TRAY (WM_APP + 1)
#define MONITOR_CAP 16
#define REG_PATH L"Software\\MouseWrap"

enum { ID_ENABLED = 1, ID_EXIT, ID_HOLD }; // ID_HOLD + HOLDS의 순서

static const struct { DWORD ms; const wchar_t *label; } HOLDS[] = {
    {0, L"끝에 닿으면 바로 넘기기"},
    {200, L"0.2초 밀면 넘기기 (기본)"},
    {400, L"0.4초 밀면 넘기기"},
};

static BOOL g_enabled = TRUE;
static DWORD g_hold = 200;
static Push g_push;
static NOTIFYICONDATAW g_tray = {sizeof g_tray};

typedef struct { RECT r[MONITOR_CAP]; int n; } Monitors;

static BOOL CALLBACK add_monitor(HMONITOR h, HDC dc, LPRECT r, LPARAM lp)
{
    Monitors *m = (Monitors *)lp;
    (void)h; (void)dc;
    m->r[m->n++] = *r;
    return m->n < MONITOR_CAP;
}

// 버튼을 누른 채 끄는 중이거나, 게임처럼 커서를 가둔 프로그램이 있으면 건드리지 않는다
static BOOL busy(void)
{
    if ((GetAsyncKeyState(VK_LBUTTON) | GetAsyncKeyState(VK_RBUTTON) | GetAsyncKeyState(VK_MBUTTON)) & 0x8000)
        return TRUE;
    RECT clip;
    return GetClipCursor(&clip) &&
           (clip.right - clip.left < GetSystemMetrics(SM_CXVIRTUALSCREEN) ||
            clip.bottom - clip.top < GetSystemMetrics(SM_CYVIRTUALSCREEN));
}

static LRESULT CALLBACK mouse_hook(int code, WPARAM wp, LPARAM lp)
{
    if (code == HC_ACTION && wp == WM_MOUSEMOVE && g_enabled) {
        const MSLLHOOKSTRUCT *e = (const MSLLHOOKSTRUCT *)lp; // pt는 화면 밖으로 나간 값 그대로 온다
        LONG left = GetSystemMetrics(SM_XVIRTUALSCREEN);
        if (e->pt.x < left || e->pt.x >= left + GetSystemMetrics(SM_CXVIRTUALSCREEN)) {
            Monitors m = {0};
            POINT to;
            EnumDisplayMonitors(NULL, NULL, add_monitor, (LPARAM)&m);
            int side = wrap_target(m.r, m.n, e->pt, &to);
            if (side && !busy() && push_ready(&g_push, side, e->time, g_hold) && SetCursorPos(to.x, to.y))
                return 1; // 원래 이동을 버리지 않으면 커서가 두 모니터 경계의 엉뚱한 곳으로 간다
        }
    }
    return CallNextHookEx(NULL, code, wp, lp);
}

static void show_menu(HWND w)
{
    HMENU menu = CreatePopupMenu();
    AppendMenuW(menu, g_enabled ? MF_CHECKED : 0, ID_ENABLED, L"켜기");
    AppendMenuW(menu, MF_SEPARATOR, 0, NULL);
    for (UINT i = 0; i < ARRAYSIZE(HOLDS); i++)
        AppendMenuW(menu, HOLDS[i].ms == g_hold ? MF_CHECKED : 0, ID_HOLD + i, HOLDS[i].label);
    AppendMenuW(menu, MF_SEPARATOR, 0, NULL);
    AppendMenuW(menu, 0, ID_EXIT, L"종료");
    POINT p;
    GetCursorPos(&p);
    SetForegroundWindow(w); // 없으면 메뉴 밖을 눌러도 메뉴가 닫히지 않는다
    TrackPopupMenu(menu, TPM_RIGHTBUTTON, p.x, p.y, 0, w, NULL);
    DestroyMenu(menu);
}

static void update_tray(DWORD action)
{
    lstrcpynW(g_tray.szTip, g_enabled ? L"마우스 감싸기: 켜짐" : L"마우스 감싸기: 꺼짐", ARRAYSIZE(g_tray.szTip));
    Shell_NotifyIconW(action, &g_tray);
}

static LRESULT CALLBACK wnd_proc(HWND w, UINT msg, WPARAM wp, LPARAM lp)
{
    static UINT taskbar_created;
    switch (msg) {
    case WM_CREATE:
        taskbar_created = RegisterWindowMessageW(L"TaskbarCreated");
        g_tray.hWnd = w;
        g_tray.uFlags = NIF_ICON | NIF_TIP | NIF_MESSAGE;
        g_tray.uCallbackMessage = WM_TRAY;
        g_tray.hIcon = LoadIconW(GetModuleHandleW(NULL), MAKEINTRESOURCEW(1));
        update_tray(NIM_ADD);
        return 0;
    case WM_TRAY:
        if (lp == WM_RBUTTONUP || lp == WM_LBUTTONUP) show_menu(w);
        return 0;
    case WM_COMMAND: {
        UINT id = LOWORD(wp);
        if (id == ID_EXIT) {
            DestroyWindow(w);
        } else if (id == ID_ENABLED) {
            g_enabled = !g_enabled;
            update_tray(NIM_MODIFY);
        } else if (id >= ID_HOLD && id < ID_HOLD + ARRAYSIZE(HOLDS)) {
            g_hold = HOLDS[id - ID_HOLD].ms;
            RegSetKeyValueW(HKEY_CURRENT_USER, REG_PATH, L"HoldMs", REG_DWORD, &g_hold, sizeof g_hold);
        }
        return 0;
    }
    case WM_DESTROY:
        Shell_NotifyIconW(NIM_DELETE, &g_tray);
        PostQuitMessage(0);
        return 0;
    }
    if (taskbar_created && msg == taskbar_created) update_tray(NIM_ADD); // 탐색기가 다시 시작되면 아이콘을 다시 넣는다
    return DefWindowProcW(w, msg, wp, lp);
}

static void load_hold(void)
{
    DWORD ms, size = sizeof ms;
    if (RegGetValueW(HKEY_CURRENT_USER, REG_PATH, L"HoldMs", RRF_RT_REG_DWORD, NULL, &ms, &size) != ERROR_SUCCESS) return;
    for (int i = 0; i < ARRAYSIZE(HOLDS); i++)
        if (HOLDS[i].ms == ms) g_hold = ms;
}

int WINAPI wWinMain(HINSTANCE inst, HINSTANCE prev, LPWSTR cmd, int show)
{
    (void)prev; (void)cmd; (void)show;
    CreateMutexW(NULL, FALSE, L"Local\\MouseWrap");
    if (GetLastError() == ERROR_ALREADY_EXISTS) return 0;

    // 모니터마다 배율이 달라도 훅·모니터·커서 좌표를 모두 실제 픽셀로 맞춘다
    SetProcessDpiAwarenessContext(DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2);
    load_hold();

    WNDCLASSW wc = {0};
    wc.lpfnWndProc = wnd_proc;
    wc.hInstance = inst;
    wc.lpszClassName = L"MouseWrap";
    RegisterClassW(&wc);
    HHOOK hook = SetWindowsHookExW(WH_MOUSE_LL, mouse_hook, inst, 0);
    if (!hook || !CreateWindowW(L"MouseWrap", L"마우스 감싸기", 0, 0, 0, 0, 0, NULL, NULL, inst, NULL)) {
        MessageBoxW(NULL, L"마우스 움직임을 읽을 수 없어 시작하지 못했습니다.", L"마우스 감싸기", MB_ICONERROR);
        return 1;
    }

    MSG msg;
    while (GetMessageW(&msg, NULL, 0, 0) > 0) DispatchMessageW(&msg);
    UnhookWindowsHookEx(hook);
    return 0;
}
