//go:build darwin && cgo

package display

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework CoreGraphics
#import <Cocoa/Cocoa.h>
#import <CoreGraphics/CoreGraphics.h>

// Monitor 返回前台窗口所在显示器的 ID。
// 使用 window.screen 获取窗口所在的显示器（D2 修复：CGDisplayForWindow 不存在）。
uintptr_t get_foreground_monitor() {
    NSWindow *frontWindow = [NSApp keyWindow];
    if (!frontWindow) {
        frontWindow = [NSApp mainWindow];
    }
    if (!frontWindow) {
        return 0;
    }
    
    // 使用 NSScreen 获取显示器 ID（D2 修复）
    NSScreen *screen = [frontWindow screen];
    if (!screen) {
        return 0;
    }
    NSNumber *displayID = [screen.deviceDescription objectForKey:@"NSScreenNumber"];
    if (!displayID) {
        return 0;
    }
    return (uintptr_t)[displayID unsignedIntValue];
}

// Activate 激活窗口并提到前台。
// D2 修复：参数改为 void* 而非 uintptr_t 以避免 cgo 编译错误。
void activate_window(void *hwnd) {
    NSWindow *window = (__bridge NSWindow *)hwnd;
    if (!window) {
        return;
    }
    [NSApp activateIgnoringOtherApps:YES];
    [window makeKeyAndOrderFront:nil];
}
*/
import "C"
import "unsafe"

// Monitor 返回前台窗口所在显示器的 ID，与 mygo.Display.ID 对应。
// macOS 使用 NSScreen.deviceDescription 获取显示器 ID（D2 修复）。
// 注意：NSApp keyWindow 取的是本应用窗口，与 Windows GetForegroundWindow（系统前台）语义不同。
// 热键场景前台可能是别的应用，此时 keyWindow 为 nil，退回鼠标选屏。
func Monitor() (uintptr, bool) {
	mon := C.get_foreground_monitor()
	if mon == 0 {
		return 0, false
	}
	return uintptr(mon), true
}

// Activate 强制把窗口提到系统前台并取得键盘焦点。
// D2 修复：使用 unsafe.Pointer 传递 NSWindow 指针。
func Activate(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	C.activate_window(unsafe.Pointer(hwnd))
	return true
}
