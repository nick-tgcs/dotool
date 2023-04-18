package xkbcommon

/*
#cgo pkg-config: xkbcommon
#cgo LDFLAGS: -ldl

#include <stdlib.h>
#include <xkbcommon/xkbcommon-compose.h>
#include <xkbcommon/xkbcommon.h>
*/
import "C"

import "unsafe"

func Utf32ToKeysym(ucs uint32) uint32 {
	return uint32(C.xkb_utf32_to_keysym(C.uint(ucs)))
}

func (state *State) KeyGetLayout(key uint32) uint32 {
	return uint32(C.xkb_state_key_get_layout(state.st, C.uint(key)))
}

func (keymap *Keymap) KeyGetSym(key, layout, level uint32) uint32 {
	var data *C.uint
	if uint32(C.xkb_keymap_key_get_syms_by_level(keymap.km, C.uint(key), C.uint(layout), C.uint(level), &data)) != 0 {
		if data == nil {
			return KeyNoSymbol
		}
		return uint32(*data)
	}
	return KeyNoSymbol
}

// func (keymap *Keymap) KeyGetSymsByLevel(key, layout, level uint32) []uint32 {
// 	var p *C.uint
// 	n := C.xkb_keymap_key_get_syms_by_level(keymap.km, C.uint(key), C.uint(layout), C.uint(level), &p)
// 	data := C.GoBytes(unsafe.Pointer(p), n)
// 	if len(data) != int(n) { panic("bum") }
// 	syms := make([]uint32, n)
// 	for i := 0; i < int(n); i++ {
// // 		syms[i] = uint32(data[i])
// 		syms[i] = uint32(C.uint(data[i]))
// 	}
// 	return syms
// }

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


func (keymap *Keymap) MinKeycode() uint32 {
	return uint32(C.xkb_keymap_min_keycode(keymap.km))
}

func (keymap *Keymap) MaxKeycode() uint32 {
	return uint32(C.xkb_keymap_max_keycode(keymap.km))
}


func (keymap *Keymap) KeyGetMod(key, layout, level uint32) uint32 {
	var mask C.uint
// 	if uint32(C.xkb_keymap_key_get_syms_by_level(keymap.km, C.uint(key), 0, C.uint(level), &mask, 1)) != 0 {
// 		return uint32(mask)
// 	}
// 	return KeyNoSymbol
	C.xkb_keymap_key_get_mods_for_level(keymap.km, C.uint(key), C.uint(layout), C.uint(level), &mask, 1)
	return uint32(mask)
}

func (keymap *Keymap) NumLevelsForKey(key, layout uint32) uint32 {
	return uint32(C.xkb_keymap_num_levels_for_key(keymap.km, C.uint(key), C.uint(layout)))
}

// func (keymap *Keymap) ModGetName(mod uint32) string {
// 	return C.GoString(C.xkb_keymap_mod_get_name(keymap.km, C.uint(mod)))
// }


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

// func (ctx *Context) NewKeymapFromNames(rules *RuleNames, flags KeymapCompileFlags) Keymap {
func (ctx *Context) KeymapNewFromNames(rules *RuleNames, flags KeymapCompileFlags) *Keymap {
	km := C.xkb_keymap_new_from_names(ctx.cx, rules.toC(), C.enum_xkb_keymap_compile_flags(flags))
	if km == nil {
		return nil
	}
	return &Keymap{km}
}

func KeysymGetName(keysym uint32) string {
	s := "................................................................"
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))
	_ = C.xkb_keysym_get_name(C.uint(keysym), cs, C.size_t(len(s)))
	return C.GoString(cs)
}
