#Requires AutoHotkey v2.0

; 该文件用于 worker 侧嵌入脚本（go:embed）。
; 运行期会在 plugins/autohotkey/scripts/lib/jsongo.v2.ahk 中使用更完整版本。

class jsongo {
    static Stringify(base_item, replacer := "", spacer := "", extract_all := 0) {
        ; 最小实现：支持 Map/Array/String/Number/Bool
        if base_item is Map {
            return this._stringifyMap(base_item)
        }
        if base_item is Array {
            return this._stringifyArray(base_item)
        }
        if base_item is String {
            return this._quote(base_item)
        }
        if IsNumber(base_item) {
            return base_item
        }
        if (base_item == true) {
            return "true"
        }
        if (base_item == false) {
            return "false"
        }
        return this._quote("")
    }

    static _stringifyMap(map) {
        items := []
        for k, v in map {
            items.Push(this._quote(k) . ":" . this.Stringify(v))
        }
        return "{" . StrJoin(items, ",") . "}"
    }

    static _stringifyArray(arr) {
        items := []
        for v in arr {
            items.Push(this.Stringify(v))
        }
        return "[" . StrJoin(items, ",") . "]"
    }

    static _quote(str) {
        str := StrReplace(str, "\\", "\\\\")
        str := StrReplace(str, '"', '\\"')
        str := StrReplace(str, "`n", "\\n")
        str := StrReplace(str, "`r", "\\r")
        str := StrReplace(str, "`t", "\\t")
        return '"' . str . '"'
    }
}

StrJoin(arr, delim := ",") {
    out := ""
    for i, v in arr {
        if i > 1 {
            out .= delim
        }
        out .= v
    }
    return out
}
