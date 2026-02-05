#Requires AutoHotkey v2.0
#Include .\lib\jsongo.v2.ahk
#Include .\lib\UIA.ahk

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
    Sleep(500)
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
        PasteText(message)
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

; SendText("文件传输助手", "asdad")
; SendFile("momo", "E:\\Temp\\weuibot_download_292578880.png")
