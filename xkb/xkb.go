package xkb

/*
#cgo pkg-config: xkbcommon
#cgo LDFLAGS: -ldl

#include <stdlib.h>
#include <xkbcommon/xkbcommon-compose.h>
#include <xkbcommon/xkbcommon.h>
*/
import "C"
import (
	"runtime"
	"unsafe"
)

const (
	// ModNameShift is the name of Shift Modifier
	ModNameShift = "Shift"
	// ModNameCaps is the name of Caps Lock Modifier
	ModNameCaps = "Lock"
	// ModNameCtrl is the name of Control Modifier
	ModNameCtrl = "Control"
	// ModNameAlt is the name of Alt Modifier
	ModNameAlt = "Mod1"
	// ModNameNum is the name of Num Lock Modifier
	ModNameNum = "Mod2"
	// ModNameLogo is the name of Logo Modifier
	ModNameLogo = "Mod4"
	// LedNameCaps is the name of Caps Lock Led
	LedNameCaps = "Caps Lock"
	// LedNameNum is the name of Num Lock Led
	LedNameNum = "Num Lock"
	// LedNameScroll is the name of Scroll Lock Led
	LedNameScroll = "Scroll Lock"
)

type KeymapCompileFlags int

const (
	KeymapCompileNoFlags KeymapCompileFlags = C.XKB_KEYMAP_COMPILE_NO_FLAGS
)

type RuleNames struct {
	Rules   string
	Model   string
	Layout  string
	Variant string
	Options string
}

func (rn *RuleNames) toC() *C.struct_xkb_rule_names {
	if rn == nil {
		return nil
	}
	return &C.struct_xkb_rule_names{
		rules:   C.CString(rn.Rules),
		model:   C.CString(rn.Model),
		layout:  C.CString(rn.Layout),
		variant: C.CString(rn.Variant),
		options: C.CString(rn.Options),
	}
}

func KeysymGetName(keysym uint32) string {
	s := "................................................................"
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))
	_ = C.xkb_keysym_get_name(C.uint(keysym), cs, C.size_t(len(s)))
	return C.GoString(cs)
}

// KeysymToUtf32 Gets the Unicode/UTF-32 representation of a keysym.
//
// It returns The Unicode/UTF-32 representation of keysym, which is also
// compatible with UCS-4.  If the keysym does not have a Unicode
// representation, returns 0.
//
// This function does not perform any keysym-transformations.
// Therefore, prefer to use StateKeyGetUtf32() if possible.
//
// See also StateKeyGetUtf32()
func KeysymToUtf32(keysym uint32) uint32 {
	return uint32(C.xkb_keysym_to_utf32(C.uint(keysym)))
}

func Utf32ToKeysym(ucs uint32) uint32 {
	return uint32(C.xkb_utf32_to_keysym(C.uint(ucs)))
}

// ContextNoFlags provides no flags for the context.
const ContextNoFlags = 0

// Context is an Opaque top level library context object.
type Context struct {
	cx *C.struct_xkb_context
}

// ContextNew Creates a new context.
//
// Parameter flags Optional flags for the context, or 0.
//
// It returns A new context, or nil on failure.
func ContextNew(flags uint32) (cx *Context) {

	cx = new(Context)

	cx.cx = C.xkb_context_new(flags)
	runtime.SetFinalizer(cx, contextUnref)
	return cx
}

func (ctx *Context) KeymapNewFromNames(rules *RuleNames, flags KeymapCompileFlags) *Keymap {
	km := C.xkb_keymap_new_from_names(ctx.cx, rules.toC(), C.enum_xkb_keymap_compile_flags(flags))
	if km == nil {
		return nil
	}
	return &Keymap{km}
}

// ContextUnref Releases a reference on a context, and possibly free it.
//
// Parameter context The context.  If it is nil, this function does nothing.
func ContextUnref(*Context) {
}

func contextUnref(context *Context) {
	C.xkb_context_unref(context.cx)
	context.cx = nil
}


// Keymap is an Opaque compiled keymap object.
type Keymap struct {
	km *C.struct_xkb_keymap
}

func (keymap *Keymap) KeyGetMod(key, layout, level uint32) uint32 {
	var mask C.uint
	C.xkb_keymap_key_get_mods_for_level(keymap.km, C.uint(key), C.uint(layout), C.uint(level), &mask, 1)
	return uint32(mask)
}

func (keymap *Keymap) KeyGetSymsByLevel(key, layout, level uint32) []uint32 {
	var syms *C.xkb_keysym_t
	n := int(C.xkb_keymap_key_get_syms_by_level(keymap.km, C.uint(key), C.uint(layout), C.uint(level), &syms))
	if n == 0 || syms == nil {
		return nil
	}
	slice := (*[1 << 30]C.xkb_keysym_t)(unsafe.Pointer(syms))[:n:n]

	res := make([]uint32, n)
	for i := 0; i < n; i++ {
		res[i] = uint32(slice[i])
	}

	return res
}

func (keymap *Keymap) MaxKeycode() uint32 {
	return uint32(C.xkb_keymap_max_keycode(keymap.km))
}

func (keymap *Keymap) MinKeycode() uint32 {
	return uint32(C.xkb_keymap_min_keycode(keymap.km))
}

// ModGetIndex Gets the index of a modifier by name.
//
// It returns The index.  If no modifier with this name exists, returns
// ModInvalid.
//
// see also xkb_mod_index_t
func (keymap *Keymap) ModGetIndex(mod string) uint {
	return uint(C.xkb_keymap_mod_get_index(keymap.km, C.CString(mod)))
}

func (keymap *Keymap) NumLevelsForKey(key, layout uint32) uint32 {
	return uint32(C.xkb_keymap_num_levels_for_key(keymap.km, C.uint(key), C.uint(layout)))
}

// KeymapUnref Releases a reference on a keymap, and possibly free it.
//
// Parameter keymap The keymap.  If it is nil, this function does nothing.
func KeymapUnref(*Keymap) {
}

func keymapUnref(keymap *Keymap) {
	C.xkb_keymap_unref(keymap.km)
	keymap.km = nil
}
