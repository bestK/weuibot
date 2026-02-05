#Requires AutoHotkey v2.0
#Include .\lib\jsongo.v2.ahk
#Include .\lib\UIA.ahk
#Include .\lib\pingyin.ahk

_RETURN_PTR := 0

_Return(value) {

    jsonStr := jsongo.Stringify(value)

    if _RETURN_PTR != 0 {
        WriteStringToPtr(_RETURN_PTR, jsonStr)
    }

    return jsonStr
}

; 定义统一返回结构
_SuccessStruct(value := "", message := "success") {
    data := Map()
    data["code"] := 200
    data["data"] := value
    data["message"] := message
    return data
}

_FailStruct(value := "", message := "fail") {
    data := Map()
    data["code"] := 400
    data["data"] := value
    data["message"] := message
    return data
}

WriteStringToPtr(ptr, text) {
    StrPut(text, ptr, "UTF-16") ; 自动写入终止符
}

/**
 * 封装 OutputDebug，自动添加换行符
 * @param msg 要输出的消息
 */
Print(msg) {
    OutputDebug(msg . "`n")
}

/**
 * 激活微信窗口
 * @return 是否成功激活
 */
ActivateWeChat() {
    ; 检查微信窗口是否存在
    if !WinExist("ahk_exe Weixin.exe") {
        return false
    }

    ; 激活微信窗口
    WinActivate("ahk_exe Weixin.exe")
    if !WinWaitActive("ahk_exe Weixin.exe", , 2) {
        return false
    }

    return true
}

/**
 * 设置剪贴板文本（仅设置，不粘贴）
 * @param text 要设置的文本内容
 * @return 是否成功
 */
SetClipboardText(text) {
    A_Clipboard := ""
    A_Clipboard := text
    return ClipWait(2)
}

/**
 * 通过剪贴板粘贴文本到当前输入框
 * @param text 要粘贴的文本内容
 * @param waitTime 粘贴后的等待时间（毫秒），默认 500
 * @return 是否成功
 */
PasteText(text, waitTime := 500) {
    if !SetClipboardText(text) {
        return false
    }
    Send("^v")
    Sleep(waitTime)
    return true
}

/**
 * 切换到目标联系人聊天窗口
 * @param contactName 联系人名称
 * @return 是否成功切换
 */
SwitchToContact(contactName) {
    ; 第一步：先搜索并点击文件传输助手，确保聊天输入框获得焦点
    Send("^f")
    Sleep(200) ; 等待搜索框出现

    if !PasteText("文件") {
        return false
    }

    Sleep(500) ; 等待搜索结果列表更新

    Send("{Enter}") ; 打开文件传输助手
    Sleep(800) ; 等待聊天窗口完全加载

    ; 第二步：搜索目标联系人
    Send("^f")
    Sleep(200) ; 等待搜索框出现

    if !PasteText(contactName) {
        return false
    }

    Send("{Enter}")
    Sleep(300) ; 等待聊天窗口打开

    return true
}

/**
 * 切换到目标联系人聊天窗口
 * @param contactName 联系人名称
 * @return 是否成功切换
 */
SwitchToContactV2(contactName) {
    ; 第一步：先搜索并点击文件传输助手，确保聊天输入框获得焦点
    Send("^f")
    Sleep(200) ; 等待搜索框出现

    if !PasteText(contactName) {
        return false
    }

    Sleep(500)

    Send("{Enter}")
    Sleep(800)
    ; 取消聚焦微信窗口
    WinMinimize("ahk_exe Weixin.exe")
    Sleep(300)
    ; 激活微信窗口
    WinActivate("ahk_exe Weixin.exe")

    return true
}

/**
 * 发送内容到目标联系人
 * @param targetContact 目标联系人名称
 * @param message 可选，要发送的文本消息
 * @param filePath 可选，要发送的文件路径
 * @return 是否成功发送
 */
SendToContact(targetContact, message := "", filePath := "") {

    ; 激活微信
    if !ActivateWeChat() {
        return _FailStruct(, "激活微信窗口失败")
    }

    ; 切换到目标联系人
    if !SwitchToContactV2(targetContact) {
        return _FailStruct(, "切换到目标联系人失败")
    }

    ; 设置剪贴板并粘贴
    if filePath != "" {
        if !SetClipboardFile(filePath) {
            return _FailStruct(, "文件发送失败")
        }
        Send("^v")
    } else if message != "" {
        SendTextWithAt(message)
    } else {
        Send("^v")
    }
    Sleep(500) ; 等待微信响应粘贴操作

    Send("{Enter}") ; 发送回车
    Sleep(200)

    ; 发送后清空剪贴板
    A_Clipboard := ""
    return _SuccessStruct()
}

/**
 * 将指定文件复制到剪贴板 (原生实现，替代 PowerShell)
 * @param filePath 文件绝对路径
 * @return 是否成功
 */
SetClipboardFile(filePath) {
    if !FileExist(filePath)
        return false

    ; 获取文件的绝对路径
    fullPath := ""
    loop files, filePath
        fullPath := A_LoopFileFullPath

    ; 构造 DROPFILES 结构
    ; struct DROPFILES { DWORD pFiles; POINT pt; BOOL fNC; BOOL fWide; }
    ; pFiles 是路径字符串相对于结构开始的偏移 (通常是 20 字节)
    ; fWide 为 1 表示使用 Unicode (UTF-16)

    pathLen := (StrLen(fullPath) + 2) * 2 ; 路径长度 + 两个空字符 (结尾)
    size := 20 + pathLen
    hMem := DllCall("GlobalAlloc", "uint", 0x42, "ptr", size, "ptr") ; 0x42 = GHND (GMEM_MOVEABLE | GMEM_ZEROINIT)
    if !hMem
        return false

    pMem := DllCall("GlobalLock", "ptr", hMem, "ptr")
    NumPut("uint", 20, pMem, 0)      ; pFiles = 20
    NumPut("uint", 1, pMem, 16)     ; fWide = 1

    StrPut(fullPath, pMem + 20, "UTF-16") ; 写入路径

    DllCall("GlobalUnlock", "ptr", hMem)

    if DllCall("OpenClipboard", "ptr", A_ScriptHwnd) {
        DllCall("EmptyClipboard")
        res := DllCall("SetClipboardData", "uint", 15, "ptr", hMem) ; 15 = CF_HDROP
        DllCall("CloseClipboard")
        if res
            return true
    }

    DllCall("GlobalFree", "ptr", hMem)
    return false
}

/**
 * 发送指定路径的文件
 * @param targetContact 目标联系人名称
 * @param filePath 文件绝对路径
 * @return 是否成功发送
 */
SendFile(targetContact, filePath) {
    ; 验证文件是否存在
    if !FileExist(filePath) {
        return _Return(_FailStruct({}, "文件不存在: " . filePath))
    }

    return _Return(SendToContact(targetContact, "", filePath))
}

/**
 * 发送文本消息
 * @param targetContact 目标联系人名称
 * @param message 要发送的文本消息
 * @return 执行结果
 */
SendText(targetContact, message) {

    ret := SendToContact(targetContact, message)
    if !ret {
        return _Return(_FailStruct(ret))
    }
    return _Return(_SuccessStruct(ret))
}

; ==================== @ 列表功能 ====================

/**
 * 获取微信主窗口的 UIA 元素
 * @return UIA 元素对象，失败返回 0
 */
GetWeChatElement() {
    hwnd := WinExist("ahk_exe Weixin.exe")
    if !hwnd
        return 0
    try {
        return UIA.ElementFromHandle(hwnd)
    } catch {
        return 0
    }
}

/**
 * 获取 @联系人菜单的 UIA 元素
 * ChatContactMenu 是微信 @人时弹出的候选菜单窗口类名
 * @param timeout 等待菜单出现的超时时间（毫秒），默认 2000
 * @return @菜单的 UIA 元素，未找到返回 0
 */
GetAtContactMenu(timeout := 2000) {
    startTime := A_TickCount
    Print("[GetAtContactMenu] 开始查找, timeout=" . timeout)

    ; 获取微信主窗口
    mainHwnd := WinExist("ahk_exe Weixin.exe")
    if !mainHwnd {
        Print("[GetAtContactMenu] 微信主窗口不存在")
        return 0
    }

    while (A_TickCount - startTime < timeout) {
        ; 方法1：按窗口类名查找弹出菜单
        menuHwnd := WinExist("ahk_class Qt51514QWindowToolSaveBits")
        if !menuHwnd
            menuHwnd := WinExist("ahk_class ChatContactMenu")

        if menuHwnd {
            Print("[GetAtContactMenu] 通过窗口类名找到, hwnd=" . menuHwnd)
            try {
                menuEl := UIA.ElementFromHandle(menuHwnd)
                if menuEl {
                    Print("[GetAtContactMenu] 成功获取 UIA 元素, Type=" . menuEl.Type)
                    return menuEl
                } else {
                    Print("[GetAtContactMenu] UIA.ElementFromHandle 返回空")
                }
            } catch as err {
                Print("[GetAtContactMenu] UIA 异常: " . err.Message)
            }
        }

        ; 方法2：在主窗口中按 AutomationId 查找
        try {
            mainEl := UIA.ElementFromHandle(mainHwnd)
            if mainEl {
                menuEl := mainEl.FindElement({ AutomationId: "MentionPopover" }, 2)
                if menuEl {
                    Print("[GetAtContactMenu] 通过 AutomationId 找到 MentionPopover")
                    return menuEl
                }
            }
        } catch as e {
            ; FindElement 未找到时会抛异常，忽略
        }

        Sleep(50)
    }

    Print("[GetAtContactMenu] 超时未找到菜单, 耗时=" . (A_TickCount - startTime) . "ms")
    return 0
}

/**
 * 调试函数：递归遍历 UIA 元素树（使用 TreeWalker）
 * @param el UIA 元素
 * @param depth 当前深度
 * @param maxDepth 最大深度
 */
DumpUIAElement(el, depth := 0, maxDepth := 5) {
    if depth > maxDepth
        return

    try {
        indent := ""
        loop depth
            indent .= "  "

        ; 获取元素信息
        typeName := ""
        name := ""
        className := ""
        automationId := ""

        try typeName := el.Type
        try name := el.Name
        try className := el.ClassName
        try automationId := el.AutomationId

        Print(indent . "Type=" . typeName . ", Name=" . name . ", Class=" . className . ", AutomationId=" .
            automationId)

        ; 方法1：尝试 GetChildren
        try {
            children := el.GetChildren()
            if children.Length > 0 {
                Print(indent . "  (GetChildren 返回 " . children.Length . " 个子元素)")
                for child in children {
                    DumpUIAElement(child, depth + 1, maxDepth)
                }
                return
            }
        }

        ; 方法2：使用 TreeWalker
        try {
            walker := UIA.CreateTreeWalker(UIA.TrueCondition)
            child := walker.GetFirstChildElement(el)
            childCount := 0
            while child {
                childCount++
                DumpUIAElement(child, depth + 1, maxDepth)
                child := walker.GetNextSiblingElement(child)
            }
            if childCount > 0
                Print(indent . "  (TreeWalker 返回 " . childCount . " 个子元素)")
        } catch as e {
            Print(indent . "  (TreeWalker 异常: " . e.Message . ")")
        }
    } catch as err {
        Print("[DumpUIAElement] 异常: " . err.Message)
    }
}

/**
 * 从 @菜单中选择成员（使用键盘操作）
 * @param timeout 等待菜单的超时时间（毫秒）
 * @return 是否成功选中
 */
SelectAtMember(timeout := 2000) {
    startTime := A_TickCount

    while (A_TickCount - startTime < timeout) {
        ; 直接检测 @菜单窗口
        if WinExist("ahk_class Qt51514QWindowToolSaveBits") {
            Sleep(100) ; 等待菜单稳定
            Send("{Enter}")
            return true
        }
        Sleep(50)
    }
    Print("[SelectAtMember] 菜单未出现")
    return false
}

/**
 * @指定的联系人（使用键盘操作）
 * 输入 @+名字 筛选后按 Enter 选择第一个匹配项
 * @param atList 要 @ 的联系人名称或名称数组
 * @return 操作结果
 */
InputAt(atList) {
    if !ActivateWeChat()
        return _Return(_FailStruct(, "激活微信窗口失败"))

    ; 转换为数组
    if Type(atList) = "String"
        atList := [atList]

    successCount := 0

    for friend in atList {
        ; 去除名字中的空格（与 pywechat 保持一致）
        friendNoSpace := StrReplace(friend, " ", "")

        ; 将中文转换为拼音首字母用于搜索
        searchKey := zh2py(friendNoSpace)

        Print("[InputAt] 正在 @ " . friend . " (搜索: " . searchKey . ")")

        ; 输入 @ + 拼音首字母作为筛选关键字
        Send("@" . searchKey)
        Sleep(300)

        ; 尝试选择成员（检测菜单出现后按 Enter）
        if SelectAtMember() {
            successCount++
            Print("[InputAt] 成功 @ " . friend)
            Sleep(200)
        } else {
            ; 选择失败，清理输入并关闭菜单
            Print("[InputAt] 未能 @ " . friend . "，清理输入")
            Send("{Esc}")
            Sleep(100)
            Send("{Backspace " . (1 + StrLen(friendNoSpace)) . "}")
        }
    }

    if successCount = atList.Length
        return _Return(_SuccessStruct(successCount, "成功@" . successCount . "人"))
    else if successCount > 0
        return _Return(_SuccessStruct(successCount, "部分成功，@了" . successCount . "人"))
    else
        return _Return(_FailStruct(, "未能@任何人"))
}

/**
 * @所有人
 * @param msg 可选的附加消息
 * @return 操作结果
 */
AtAll(msg := "") {
    if !ActivateWeChat()
        return _Return(_FailStruct(, "激活微信窗口失败"))

    ; 输入 @
    Send("@")
    Sleep(300)

    ; 选择"所有人"
    if !SelectAtMember("所有人") {
        Send("{Esc}")
        Sleep(100)
        Send("{Backspace}")
        return _Return(_FailStruct(, "当前无法@所有人"))
    }

    ; 如果有附加消息，发送消息
    if msg != "" {
        if !RegExMatch(msg, "^\n")
            msg := "`n" . msg
        PasteText(msg)
        Send("{Enter}")
    }

    return _Return(_SuccessStruct())
}

/**
 * 解析文本中的 @提及
 * 支持两种格式：
 * @张三         - 普通格式（名字到空格结束）
 * @"Jelly Bean" - 引号格式（名字可包含空格）
 * @param text 包含 @xxx 的文本
 * @return 提取出的名字数组
 */
ParseAtMentions(text) {
    mentions := []
    pos := 1

    ; 先匹配引号格式 @"xxx" 或 @'xxx'
    while (pos := RegExMatch(text, "@[`"']([^`"']+)[`"']", &match, pos)) {
        mentions.Push(match[1])
        pos += StrLen(match[0])
    }

    ; 再匹配普通格式 @xxx（排除已匹配的引号格式）
    pos := 1
    while (pos := RegExMatch(text, "@([^\s@`"']+)", &match, pos)) {
        mentions.Push(match[1])
        pos += StrLen(match[0])
    }

    return mentions
}

/**
 * 发送带 @提及的消息
 * 解析文本中的 @xxx，自动转换为微信的 @ 格式
 * @param text 包含 @xxx 的消息文本，如 "今天你去值班 @momo 明天是@Jelly Bean"
 * @return 操作结果
 */
SendTextWithAt(text) {
    if !ActivateWeChat()
        return _Return(_FailStruct(, "激活微信窗口失败"))

    Print("[SendTextWithAt] 原文: " . text)

    ; 解析出所有 @提及
    mentions := ParseAtMentions(text)
    Print("[SendTextWithAt] 解析到 " . mentions.Length . " 个@提及")

    if mentions.Length = 0 {
        ; 没有 @提及，直接发送
        PasteText(text)
        Send("{Enter}")
        return _Return(_SuccessStruct(0, "消息已发送（无@提及）"))
    }

    ; 按 @分割文本，逐段处理
    ; 例如 "今天值班 @momo 明天是 @Jelly Bean 完毕"
    ; 分割为 ["今天值班 ", "@momo", " 明天是 ", "@Jelly Bean", " 完毕"]

    parts := StrSplit(text, "@")
    successCount := 0

    ; 第一部分是 @ 之前的文本
    if parts.Length > 0 && parts[1] != "" {
        PasteText(parts[1])
        Sleep(100)
    }

    ; 从第二部分开始，每部分以被@的名字开头
    loop parts.Length - 1 {
        part := parts[A_Index + 1]

        ; 提取名字：支持引号格式 "xxx" 或 'xxx'，或普通格式（到空格结束）
        if RegExMatch(part, "^[`"']([^`"']+)[`"'](.*)", &m) {
            ; 引号格式：@"Jelly Bean" -> 名字是 Jelly Bean
            name := m[1]
            rest := m[2]
        } else if RegExMatch(part, "^([^\s]+)(.*)", &m) {
            ; 普通格式：@momo -> 名字是 momo
            name := m[1]
            rest := m[2]
        } else {
            continue
        }

        Print("[SendTextWithAt] 正在 @ " . name)

        ; 将中文转换为拼音首字母，并去除空格用于搜索
        searchKey := StrReplace(zh2py(name), " ", "")

        Print("[SendTextWithAt] 搜索关键字: " . searchKey)

        ; 发送 @ 和搜索关键字
        Send("@")
        Sleep(50)
        PasteText(searchKey)  ; 使用粘贴以支持任意字符
        Sleep(300)

        ; 等待菜单并选择
        if SelectAtMember() {
            successCount++
            Print("[SendTextWithAt] 成功 @ " . name)
        } else {
            ; 失败时清理并直接粘贴原文
            Print("[SendTextWithAt] 未能 @ " . name . "，粘贴原文")
            Send("{Esc}")
            Sleep(100)
            Send("{Backspace " . (1 + StrLen(searchKey)) . "}")
            PasteText("@" . name)
        }

        ; 发送剩余文本
        if rest != "" {
            Sleep(100)
            PasteText(rest)
        }
        Sleep(100)
    }

    ; 发送消息
    Send("{Enter}")

    if successCount = mentions.Length
        return _Return(_SuccessStruct(successCount, "成功发送，@了" . successCount . "人"))
    else if successCount > 0
        return _Return(_SuccessStruct(successCount, "部分成功，@了" . successCount . "/" . mentions.Length . "人"))
    else
        return _Return(_FailStruct(, "消息已发送，但未能@任何人"))
}

; result := SendText("测试群", "今天你去值班 @momo 明天是@`"Jelly Bean`"")
; Print("结果: " . jsongo.Stringify(result))
