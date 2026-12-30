//go:build !noebitengine && !ios

package launch

import (
	"runtime"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/andrewsjg/alice/amiga"
)

// macClipboard is the Mac's general pasteboard. It is reached through
// purego rather than cgo, so that a release can be built on any system.
type macClipboard struct {
	pasteboard, str, pool objc.Class
}

// hostClipboard returns nil, for no clipboard sharing, if AppKit won't load.
func hostClipboard() amiga.HostClipboard {
	// Ebitengine loads AppKit too, but a headless machine runs without it.
	if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_GLOBAL|purego.RTLD_LAZY); err != nil {
		return nil
	}
	return macClipboard{
		pasteboard: objc.GetClass("NSPasteboard"),
		str:        objc.GetClass("NSString"),
		pool:       objc.GetClass("NSAutoreleasePool"),
	}
}

var (
	selAlloc             = objc.RegisterName("alloc")
	selInit              = objc.RegisterName("init")
	selRelease           = objc.RegisterName("release")
	selGeneralPasteboard = objc.RegisterName("generalPasteboard")
	selChangeCount       = objc.RegisterName("changeCount")
	selStringForType     = objc.RegisterName("stringForType:")
	selClearContents     = objc.RegisterName("clearContents")
	selSetStringForType  = objc.RegisterName("setString:forType:")
	selStringWithUTF8    = objc.RegisterName("stringWithUTF8String:")
	selUTF8String        = objc.RegisterName("UTF8String")
)

// use calls f with the pasteboard. What f's calls autorelease is freed when
// it returns; a pool belongs to one thread, so f stays on it.
func (c macClipboard) use(f func(pb objc.ID)) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := objc.ID(c.pool).Send(selAlloc).Send(selInit)
	defer pool.Send(selRelease)
	f(objc.ID(c.pasteboard).Send(selGeneralPasteboard))
}

func (c macClipboard) nsString(s string) objc.ID {
	return objc.ID(c.str).Send(selStringWithUTF8, s)
}

// textType is the value of AppKit's NSPasteboardTypeString.
func (c macClipboard) textType() objc.ID { return c.nsString("public.utf8-plain-text") }

func (c macClipboard) ChangeCount() (n int) {
	c.use(func(pb objc.ID) { n = objc.Send[int](pb, selChangeCount) })
	return n
}

func (c macClipboard) Text() (text string, ok bool) {
	c.use(func(pb objc.ID) {
		if s := pb.Send(selStringForType, c.textType()); s != 0 {
			text, ok = objc.Send[string](s, selUTF8String), true
		}
	})
	return text, ok
}

func (c macClipboard) SetText(text string) {
	c.use(func(pb objc.ID) {
		pb.Send(selClearContents)
		pb.Send(selSetStringForType, c.nsString(text), c.textType())
	})
}
