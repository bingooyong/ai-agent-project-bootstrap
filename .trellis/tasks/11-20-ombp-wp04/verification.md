# 当前验证状态

2026-11-21；交付状态 PARTIAL。

Codex 根、模块、作用域和大小预算有回归。实际生成指令在 macOS arm64、Codex CLI 0.169.0 通过根目录、嵌套、兄弟和 override 四种原生加载场景。其他平台和自定义字节预算未实测。

实际证据：[Codex 原生加载](../../../docs/05-testing/evidence/2026-11-21-codex-native-02/results.json)、[集成回归](../../../docs/05-testing/evidence/2026-11-21-wp06-integration-01/results.json)。

完整目标仍按主任务和全部WP保留；没有标记完成或归档。

2026-11-30。模板 1.1.0 的空工程根文件含 15 条完整规则及一次性手工区，58 行。使用 tiktoken 0.12.0 的 o200k_base 计数，从 3,303 降至 1,403 tokens。实际运行验证旧锁阻断、预览与应用字节一致，以及 Codex 在根、子目录、兄弟目录和 override 下的加载顺序。[实物样本](../../../docs/examples/empty-project/AGENTS.md) · [文件实测](../../../docs/05-testing/evidence/2026-11-30-compact-codex-01/empty-project-size.json) · [原生加载](../../../docs/05-testing/evidence/2026-11-30-compact-codex-native-01/results.json)

模板 1.1.1 已从空目录实际生成。CommonMark 解析得到 15 个带加粗标题的规则列表项，根页脚仅一次说明未标级别的通用规则均为 P1。计划预览与应用文件逐字节相同，应用后的 diff 为空。全树 make check 通过。
