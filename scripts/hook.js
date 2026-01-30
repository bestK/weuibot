/**
 * WeUIBot 消息处理钩子
 *
 * 此脚本用于自定义消息处理逻辑。
 * 当收到新消息时，onMessage 函数会被调用。
 *
 * @example
 * // 返回字符串 - 直接作为回复发送
 * return "你好！";
 *
 * // 返回 null - 跳过此消息，不回复
 * return null;
 *
 * // 返回 {useAI: true} - 交给 AI 处理
 * return { useAI: true };
 *
 * // 返回 {skip: true} - 跳过此消息
 * return { skip: true };
 */

/**
 * 消息处理钩子函数
 * @param {Object} msg - 消息对象
 * @param {number} msg.seq - 消息序号
 * @param {string} msg.time - 消息时间
 * @param {string} msg.talker - 聊天对象 ID（群 ID 或私聊 ID）
 * @param {string} msg.talkerName - 聊天对象名称
 * @param {boolean} msg.isChatRoom - 是否群聊
 * @param {string} msg.sender - 发送者 ID
 * @param {string} msg.senderName - 发送者昵称
 * @param {boolean} msg.isSelf - 是否自己发送的消息
 * @param {number} msg.type - 消息类型 (1=文本)
 * @param {number} msg.subType - 消息子类型
 * @param {string} msg.content - 消息内容
 * @returns {string|null|Object} 回复内容、null（跳过）或配置对象
 */
function onMessage(msg) {
    // 记录收到的消息（可选）
    log('收到消息: ' + msg.senderName + ' -> ' + msg.content);

    // =========================================
    // 示例 1：关键词自动回复
    // =========================================
    if (msg.content.includes('你好')) {
        return '你好！有什么可以帮助你的？';
    }

    if (msg.content.includes('帮助') || msg.content === '?') {
        return '可用命令:\n- 你好: 打招呼\n- 帮助: 显示此帮助\n- 其他消息会由 AI 回复';
    }

    // =========================================
    // 示例 2：群聊中只响应 @机器人 的消息
    // =========================================
    // if (msg.isChatRoom && !msg.content.includes("@机器人")) {
    //     return null; // 跳过不回复
    // }

    // =========================================
    // 示例 3：屏蔽某些用户
    // =========================================
    // var blocklist = ["某某用户", "垃圾号"];
    // if (blocklist.indexOf(msg.senderName) !== -1) {
    //     return null; // 跳过不回复
    // }

    // =========================================
    // 示例 4：调用内置 API
    // =========================================
    // 发送文本消息: sendText(目标, 内容)
    // sendText("文件传输助手", "这是一条测试消息");

    // 发送文件: sendFile(目标, 文件路径)
    // sendFile("文件传输助手", "C:\\test.png");

    // =========================================
    // 示例 5：HTTP 调用组件
    // =========================================
    // GET 请求示例
    // if (msg.content === '天气') {
    //     var res = httpGet("https://api.wttr.in/?format=3");
    //     if (!res.error && res.status === 200) {
    //         return "当前天气: " + res.body;
    //     }
    // }

    // POST 请求示例
    // if (msg.content === '测试') {
    //     var res = httpPost("https://httpbin.org/post", { content: msg.content });
    //     return "接口状态: " + res.status;
    // }

    // =========================================
    // 默认：交给 AI 处理
    // =========================================
    return { useAI: true };
}
