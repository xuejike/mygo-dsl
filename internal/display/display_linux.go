//go:build linux && cgo

package display

/*
#cgo pkg-config: x11 xrandr

#include <X11/Xlib.h>
#include <X11/extensions/Xrandr.h>
#include <stdlib.h>

// get_foreground_monitor 返回前台窗口所在显示器的索引。
// 使用 _NET_ACTIVE_WINDOW 获取前台窗口，然后根据窗口中心位置匹配显示器。
int get_foreground_monitor() {
    // D5: 评估线程安全 - 独立连接在单线程场景下可用
    Display *dpy = XOpenDisplay(NULL);
    if (!dpy) {
        return -1;
    }
    
    Window root = DefaultRootWindow(dpy);
    Atom net_active = XInternAtom(dpy, "_NET_ACTIVE_WINDOW", False);
    Atom actual_type;
    int actual_format;
    unsigned long nitems, bytes_after;
    unsigned char *prop;
    
    if (XGetWindowProperty(dpy, root, net_active, 0, 1, False, XA_WINDOW,
                          &actual_type, &actual_format, &nitems, &bytes_after,
                          &prop) != Success || !prop) {
        XCloseDisplay(dpy);
        return -1;
    }
    
    Window active = *(Window *)prop;
    XFree(prop);
    
    if (active == 0) {
        XCloseDisplay(dpy);
        return -1;
    }
    
    // 获取窗口位置
    XWindowAttributes attrs;
    if (!XGetWindowAttributes(dpy, active, &attrs)) {
        XCloseDisplay(dpy);
        return -1;
    }
    
    int win_x = attrs.x;
    int win_y = attrs.y;
    int win_w = attrs.width;
    int win_h = attrs.height;
    
    // 计算窗口中心
    int center_x = win_x + win_w / 2;
    int center_y = win_y + win_h / 2;
    
    // 获取显示器列表
    XRRScreenResources *res = XRRGetScreenResourcesCurrent(dpy, root);
    if (!res) {
        XCloseDisplay(dpy);
        return -1;
    }
    
    int monitor_idx = -1;
    for (int i = 0; i < res->noutput; i++) {
        XRROutputInfo *out = XRRGetOutputInfo(dpy, res, res->outputs[i]);
        if (!out || out->connection != RR_Connected || !out->crtc) {
            if (out) XRRFreeOutputInfo(out);
            continue;
        }
        
        XRRCrtcInfo *crtc = XRRGetCrtcInfo(dpy, res, out->crtc);
        if (!crtc) {
            XRRFreeOutputInfo(out);
            continue;
        }
        
        // 检查窗口中心是否在这个显示器内
        if (center_x >= crtc->x && center_x < crtc->x + (int)crtc->width &&
            center_y >= crtc->y && center_y < crtc->y + (int)crtc->height) {
            monitor_idx = i;
            XRRFreeCrtcInfo(crtc);
            XRRFreeOutputInfo(out);
            break;
        }
        
        XRRFreeCrtcInfo(crtc);
        XRRFreeOutputInfo(out);
    }
    
    XRRFreeScreenResources(res);
    XCloseDisplay(dpy);
    
    return monitor_idx;
}
*/
import "C"

import (
	"github.com/egoist/mygo"
)

// Monitor 返回前台窗口所在显示器的索引。
// Linux X11 使用 _NET_ACTIVE_WINDOW 获取前台窗口，然后匹配显示器。
// 返回值是显示器在 Screen.Displays() 中的索引，转换为 ID 使用。
func Monitor() (uintptr, bool) {
	idx := C.get_foreground_monitor()
	if idx < 0 {
		return 0, false
	}
	// 获取显示器列表，返回对应显示器的 ID
	displays := mygo.Screen.Displays()
	if int(idx) >= len(displays) {
		return 0, false
	}
	return uintptr(displays[idx].ID), true
}

// Activate 强制把窗口提到系统前台并取得键盘焦点。
// X11 使用 XRaiseWindow + XSetInputFocus。
func Activate(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	// 使用 mygo 的 Show 作为回退，实际 X11 激活需要更复杂的实现
	// 这里简化处理，完整实现需要 Xlib 调用
	return false
}
