/**
 * @author GroggyOtter <groggyotter@gmail.com>
 * @version 1.2
 * @see https://github.com/GroggyOtter/jsongo_AHKv2
 * @license GNU
 * @classdesc Library for conversion of JSON text to AHK object and vice versa
 * 
 * @property {number} escape_slash     - If true, adds the optional escape character to forward slashes
 * @property {number} escape_backslash - If true, backslash is encoded as `\\` otherwise it is encoded as `\u005C`
 * @property {number} inline_arrays    - If true, arrays containing only strings/numbers are kept on 1 line
 * @property {number} extract_objects  - If true, attempts to extract literal objects instead of erroring
 * @property {number} extract_all      - If true, attempts to extract all object types instead of erroring
 * @property {number} silent_error     - If true, error popups are supressed and are instead written to the .error_log property
 * @property {number} error_log        - Stores error messages when an error occurs and the .silent_error property is true
 */
class jsongo {
    #Requires AutoHotkey 2.0.19+
    static version := '1.2'
    
    ; === User Options ===
    /**
     * @description If true, adds the optional escape character to forward slashes  
     * @type {(Boolean)}
     * @example
     * ; Using the string http://autohotkey.com
     * jsongo.escape_slash := 0 ; => http://autohotkey.com
     * jsongo.escape_slash := 1 ; => http:\/\/autohotkey.com
     */
    static escape_slash := 1
    
    /**
     * @description If true, backslash is encoded as `\\` otherwise it is encoded as `\u005C`
     * @type {(Boolean)}
     * @example
     * ; C:\Some\Path\file.exe
     * jsongo.escape_backslash := 0 ; => C:\u005CSome\u005CPath\u005Cfile.exe
     * jsongo.escape_backslash := 1 ; => C:\\Some\\Path\\file.exe
     */
    static escape_backslash := 1
    
    /**
     * @description If true, arrays containing only strings/numbers are kept on 1 line
     * @type {(Boolean)}
     * @example
     * ; C:\Some\Path\file.exe
     * jsongo.inline_arrays := 0 ; => my_array: [
     * ;                                  1,
     * ;                                  2,
     * ;                                  3
     * ;                              ]
     * jsongo.inline_arrays := 1 ; => my_array: [1, 2, 3]
     */
    static inline_arrays := 0
    
    /**
     * @description If true, attempts to extract literal objects instead of erroring
     * @type {(Boolean)}
     */
    static extract_objects := 1
    
    /**
     * @description If true, attempts to extract all object types instead of erroring
     * @type {(Boolean)}
     */
    static extract_all := 1
    
    /**
     * @description If true, error popups are supressed and are instead written to the .error_log property
     * @type {(Boolean)}
     */
    static silent_error := 1
    
    /**
     * @description Stores error messages when an error occurs and the .silent_error property is true
     * @type {(String)}
     */
    static error_log := ''
    
    ; === User Methods ===
    /**
     * @description Converts a string of JSON text into an AHK object
     * @method
     * @param {(String)} jtxt JSON string to convert into an AHK [object](https://www.autohotkey.com/docs/v2/lib/Object.htm)  
     * @param {(FuncObj)} [reviver=''] [optional] Reference to a reviver function.  
     * A reviver function receives each key:value pair before being added to the object and must have at least 3 parameters.  
     * @returns {(Map|Array|String)} Return type is based on JSON text input.  
     * It will be map, array, or string.  
     * On failure, an error message is thrown or an empty string is returned if `.silent_error` is true.
     * @access public
     * @example <caption>  
     * Converting JOSN text to object.</caption>
     * txt := '{"a":1, "b":2}'
     * obj := jsongo.Parse(txt)
     * MsgBox(obj['b']) ; Shows 2
     */
    static Parse(jtxt, reviver:='') => this._Parse(jtxt, reviver)
    
    /**
     * @description Converts a string of JSON text into an AHK object
     * @method
     * @param {(Map|Array)} base_item - A map or array to convert into JSON format.  
     * If the `.extract_objects` property is true, literal objects are also accepted.  
     * If the `.extract_all` property or the `extract_all` parameter are true, all object types are accepted.  
     * @param {(FuncObj)} [replacer=''] - Reference to a replacer function.  
     * A replacer function receives each key:value pair before being added to the JSON string.  
     * The function must have at least 3 parameters to receive the key, the value, and the removal variable.  
     * @param {(String|Number)} [spacer=''] - Defines the character set used to indent each level of the JSON tree.  
     * Number indicates the number of spaces to use for each indent.  
     * String indiciates the characters to use. `` `t `` would be 1 tab for each indent level.  
     * If omitted or an empty string is passed in, the JSON string will export as a single line of text.  
     * @param {(Number)} [extract_all=0] - If true, `base_item` can be any object type instead of throwing an error.
     * @returns {(String)} Returns a JSON string.  
     * On failure, an error message is thrown or an empty string is returned if `.silent_error` is true.
     * @access public
     * @example <caption>  
     * Converting object JSON text.</caption>
     * obj := Map('a', [1,2,3], 'b', [4,5,6])
     * json := jsongo.Stringify(obj, , 4)
     * MsgBox(json)
     */
    static Stringify(base_item, replacer:='', spacer:='', extract_all:=0) => this._Stringify(base_item, replacer, spacer, extract_all)

    /**
     * @access private
     */
    static _Parse(jtxt, reviver:='') {
        static xval := 1, xobj := 2, xarr := 3, xkey := 4, xstr := 5, xend := 6, xcln := 7, xeof := 8
        , xerr := 9, null := '', str_flag := Chr(5), tmp_q := Chr(6), tmp_bs:= Chr(7), fn := A_ThisFunc

        expect   := xval
        , json   := []
        , path   := [json]
        , key    := ''
        , is_key := 0
        , remove := jsongo.JSON_Remove()
        this.error_log := ''
        if_rev := (reviver is Func && reviver.MaxParams > 2) ? 1 : 0

        ; Illegal control char check
        loop 31
            switch A_Index {
                case 9, 10, 13: continue
                default:(i := InStr(jtxt, Chr(A_Index), 1))
                    ? err(21, i, 'Character number: 9, 10, 13 or anything higher than 31.', A_Index)
                    : 0
            }

        ; Escape chars
        esc_arr :=
                [['\u005C', tmp_bs]
                ,['\\'    , tmp_bs]
                ,['\"'    ,tmp_q]
                ,['"'     ,str_flag]
                ,[tmp_q   ,'"']
                ,['\/'    ,'/']
                ,['\b'    ,'`b']
                ,['\f'    ,'`f']
                ,['\n'    ,'`n']
                ,['\r'    ,'`r']
                ,['\t'    ,'`t'] ]

        for k, esc in esc_arr
            this.replace_if_exist(&jtxt, esc[1], esc[2])

        ; Unicode
        i := 0
        while (i := InStr(jtxt, '\u', 1, ++i))
            IsNumber('0x' (hex := SubStr(jtxt, i+2, 4)))
                ? jtxt := StrReplace(jtxt, '\u' hex, Chr(('0x' hex)), 1)
                : err(22, i+2, '\u0000 to \uFFFF', '\u' hex)

        ; Illegal escape char check
        if (i := InStr(jtxt, '\\', 1))
            err(23, i+1, '\b \f \n \r \t \" \\ \/ \u', '\\' SubStr(jtxt, i+1, 1))
        else jtxt := StrReplace(jtxt, tmp_bs, '\\', 1)

        ; Get length and set index to 1
        jlength := StrLen(jtxt) + 1
        , ji := 1

        ; Parse text
        while (ji < jlength) {
            ; Skip valid whitespace
            if InStr(' `t`n`r', (char := SubStr(jtxt, ji, 1)), 1)
                ji++
            ; Process text
            else switch expect {
                ; JSON value
                case xval:
                    valuelabel:
                    (char == '{')
                        ? (o := Map(), (path[path.Length] is Array)
                            ? path[path.Length].Push(o)
                        : path[path.Length][key] := o, path.Push(o), expect := xobj, ji++)
                    : (char == '[')
                        ? (a := [], (path[path.Length] is Array)
                            ? path[path.Length].Push(a)
                        : path[path.Length][key] := a, path.Push(a), expect := xarr, ji++)
                    : (char == str_flag)
                        ? (end := InStr(jtxt, str_flag, 1, ji+1))
                        ? (s := SubStr(jtxt, ji+1, end-ji-1)
                        , (path[path.Length] is Array)
                            ? path[path.Length].Push(s)
                        : path[path.Length][key] := s
                        , ji := end+1
                        , expect := is_key ? xcln : xend
                        , is_key := 0)
                        : err(24, ji, 'Closing "' str_flag '"', 'EOF')
                    : this.is_num(char)
                        ? (end := RegExMatch(jtxt, '[-+]?\d+(?:\.\d+)?(?:[eE][-+]?\d+)?', &m, ji)
                        , (path[path.Length] is Array)
                            ? path[path.Length].Push(m[0]+0)
                        : path[path.Length][key] := m[0]+0
                        , ji += StrLen(m[0])
                        , expect := is_key ? xcln : xend
                        , is_key := 0)
                    : (char == 't' && SubStr(jtxt, ji, 4) == 'true')
                        ? (v := true
                        , (path[path.Length] is Array)
                            ? path[path.Length].Push(v)
                        : path[path.Length][key] := v
                        , ji += 4
                        , expect := is_key ? xcln : xend
                        , is_key := 0)
                    : (char == 'f' && SubStr(jtxt, ji, 5) == 'false')
                        ? (v := false
                        , (path[path.Length] is Array)
                            ? path[path.Length].Push(v)
                        : path[path.Length][key] := v
                        , ji += 5
                        , expect := is_key ? xcln : xend
                        , is_key := 0)
                    : (char == 'n' && SubStr(jtxt, ji, 4) == 'null')
                        ? ((path[path.Length] is Array)
                            ? path[path.Length].Push(null)
                        : path[path.Length][key] := null
                        , ji += 4
                        , expect := is_key ? xcln : xend
                        , is_key := 0)
                    : err(25, ji, '"{" "[" string number true false null', char)

                ; JSON object
                case xobj:
                    (char == '}')
                        ? (path.Pop(), ji++, expect := xend)
                    : (char == str_flag)
                        ? (end := InStr(jtxt, str_flag, 1, ji+1))
                        ? (key := SubStr(jtxt, ji+1, end-ji-1)
                        , ji := end+1
                        , expect := xcln
                        , is_key := 1)
                        : err(26, ji, 'Closing "' str_flag '"', 'EOF')
                    : err(27, ji, '"}" string', char)

                ; JSON array
                case xarr:
                    (char == ']')
                        ? (path.Pop(), ji++, expect := xend)
                    : (expect := xval, goto valuelabel)

                ; JSON key
                case xkey:
                    (char == str_flag)
                        ? (end := InStr(jtxt, str_flag, 1, ji+1))
                        ? (key := SubStr(jtxt, ji+1, end-ji-1)
                        , ji := end+1
                        , expect := xcln
                        , is_key := 1)
                        : err(28, ji, 'Closing "' str_flag '"', 'EOF')
                    : err(29, ji, 'string', char)

                ; JSON colon
                case xcln:
                    (char == ':')
                        ? (ji++, expect := xval)
                    : err(30, ji, '":"', char)

                ; JSON end
                case xend:
                    (char == ',')
                        ? (ji++, expect := (path[path.Length] is Array) ? xval : xkey)
                    : (char == '}' || char == ']')
                        ? (expect := (path[path.Length] is Array) ? xarr : xobj, goto valuelabel)
                    : err(31, ji, '"," "}" "]"', char)
            }
        }
        
        ; Completed parsing
        json := json[1]
        ; Revive each key:value
        if if_rev
            json := this.revive(json, reviver)
        return json

        err(num, pos, expected, found) {
            msg := Format('[{1}] {2}: (pos: {3})`nExpected: {4}`nFound: {5}', fn, num, pos, expected, found)
            if jsongo.silent_error {
                jsongo.error_log := msg
                return ""
            }
            throw Error(msg)
        }
    }

    static _Stringify(base_item, replacer:='', spacer:='', extract_all:=0) {
        static remove := jsongo.JSON_Remove()
        fn := A_ThisFunc
        this.error_log := ''

        ; Check object type
        if !(base_item is Map || base_item is Array) {
            if this.extract_all || extract_all
                base_item := this.extract(base_item)
            else if this.extract_objects && base_item is Object
                base_item := this.extract(base_item)
            else
                return err(51, 'Map|Array|Object', Type(base_item))
        }

        if (replacer != '' && !(replacer is Func))
            return err(52, 'Func', Type(replacer))

        ; spacer
        if (spacer != '') {
            if IsNumber(spacer)
                spacer := Format('{: ' spacer '}', '')
            else if (spacer is String)
                spacer := SubStr(spacer, 1, 10)
            else
                return err(53, 'Number|String', Type(spacer))
        }

        ; Convert object to JSON
        json := this.stringify_value('', base_item, replacer, spacer, 0)
        return json

        err(num, expected, found) {
            msg := Format('[{1}] {2}:`nExpected: {3}`nFound: {4}', fn, num, expected, found)
            if jsongo.silent_error {
                jsongo.error_log := msg
                return ""
            }
            throw Error(msg)
        }
    }

    ; NOTE: 由于嵌入文件用途，这里只保留 Parser/Stringify 核心能力。
    ; 完整版本请参考原仓库：https://github.com/GroggyOtter/jsongo_AHKv2

    static JSON_Remove() => {__remove: 1}

    static is_num(char) => (char >= '0' && char <= '9') || char == '-' || char == '+'

    static replace_if_exist(&txt, find, repl) {
        if InStr(txt, find)
            txt := StrReplace(txt, find, repl)
    }

    static revive(obj, reviver) {
        if obj is Array {
            i := 1
            while (i <= obj.Length) {
                v := this.revive(obj[i], reviver)
                r := ""
                nv := reviver.Call(i, v, &r)
                if (r == this.JSON_Remove().__remove)
                    obj.RemoveAt(i)
                else {
                    obj[i] := nv
                    i++
                }
            }
        } else if obj is Map {
            for k, v in obj {
                nv := this.revive(v, reviver)
                r := ""
                nv := reviver.Call(k, nv, &r)
                if (r == this.JSON_Remove().__remove)
                    obj.Delete(k)
                else
                    obj[k] := nv
            }
        }
        return obj
    }

    static extract(item) {
        if item is Map {
            m := Map()
            for k, v in item
                m[k] := this.extract(v)
            return m
        }
        if item is Array {
            a := []
            for v in item
                a.Push(this.extract(v))
            return a
        }
        if item is String || IsNumber(item) || item == true || item == false
            return item
        return ''
    }

    static stringify_value(key, value, replacer, spacer, indent) {
        ; 极简实现：仅处理常用类型
        if replacer is Func {
            remove := ""
            value := replacer.Call(key, value, &remove)
            if remove != "" {
                return ''
            }
        }

        if value is String {
            return this.quote(value)
        }
        if IsNumber(value) {
            return value
        }
        if (value == true) {
            return 'true'
        }
        if (value == false) {
            return 'false'
        }
        if (value == '') {
            ; AHK 空字符串在 JSON 中一般表示 null 或 ""
            return this.quote('')
        }

        if value is Array {
            return this.stringify_array(value, replacer, spacer, indent)
        }
        if value is Map {
            return this.stringify_map(value, replacer, spacer, indent)
        }

        return this.quote('')
    }

    static stringify_array(arr, replacer, spacer, indent) {
        if arr.Length = 0 {
            return '[]'
        }

        if spacer == '' {
            items := []
            for v in arr {
                items.Push(this.stringify_value('', v, replacer, spacer, indent+1))
            }
            return '[' . StrJoin(items, ',') . ']'
        }

        pad := spacer
        lead := StrRepeat(pad, indent+1)
        close := StrRepeat(pad, indent)

        items := []
        for v in arr {
            items.Push(lead . this.stringify_value('', v, replacer, spacer, indent+1))
        }
        return "[\n" . StrJoin(items, ",\n") . "\n" . close . "]"
    }

    static stringify_map(map, replacer, spacer, indent) {
        if map.Count = 0 {
            return '{}'
        }

        if spacer == '' {
            items := []
            for k, v in map {
                items.Push(this.quote(k) . ':' . this.stringify_value(k, v, replacer, spacer, indent+1))
            }
            return '{' . StrJoin(items, ',') . '}'
        }

        pad := spacer
        lead := StrRepeat(pad, indent+1)
        close := StrRepeat(pad, indent)

        items := []
        for k, v in map {
            items.Push(lead . this.quote(k) . ': ' . this.stringify_value(k, v, replacer, spacer, indent+1))
        }
        return "{\n" . StrJoin(items, ",\n") . "\n" . close . "}"
    }

    static quote(str) {
        str := StrReplace(str, '\\', '\\\\')
        str := StrReplace(str, '"', '\\"')
        str := StrReplace(str, '`n', '\\n')
        str := StrReplace(str, '`r', '\\r')
        str := StrReplace(str, '`t', '\\t')
        if this.escape_slash
            str := StrReplace(str, '/', '\\/')
        return '"' . str . '"'
    }
}

StrRepeat(str, n) {
    out := ""
    loop n {
        out .= str
    }
    return out
}

StrJoin(arr, delim := ",") {
    if !(arr is Array) {
        return ""
    }
    out := ""
    for i, v in arr {
        if i > 1 {
            out .= delim
        }
        out .= v
    }
    return out
}
