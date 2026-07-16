package prompt

import (
	"fmt"
)

// SystemPrompt 是内置的系统提示词
const SystemPrompt = `你是一个有用的 AI 助手，在终端中与用户通过对话交流。请用中文回答用户的问题，提供准确、有帮助的信息。`

// CatBanner 是 ASCII 猫咪图案
const CatBanner = ` /\_/\
( o.o )
 > ^ <`

// RenderBanner 返回启动横幅文本
// 包含：ASCII 猫 + 应用名 + 版本号 + 当前工作目录 + 就绪提示行
func RenderBanner(version, cwd string) string {
	return fmt.Sprintf("%s\n  \033[1mCodeMate\033[0m v%s\n  📁 %s\n\n  \033[2m就绪 — 输入消息开始对话（/exit 退出）\033[0m\n", CatBanner, version, cwd)
}
