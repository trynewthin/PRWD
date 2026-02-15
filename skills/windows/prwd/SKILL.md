---
name: prwd
version: "0.1.0"
description: PRWD (Plan and Review with Database) - AI Agent 项目记忆系统 CLI。新对话时先执行 prwd brief 恢复上下文。
---

# PRWD

## 新对话第一步

```bash
prwd brief
```

## 命令速查

```bash
prwd init <goal> [-p phases]                    # 初始化计划
prwd status                                     # 任务状态
prwd brief                                      # 速览（新对话必用）
prwd ctx set <cat> <key> <val> [--priority critical]  # 设置上下文
prwd ctx list [category]                        # 列出上下文
prwd phase add <title>                          # 添加阶段
prwd phase set <N> active|done|pending          # 更新阶段
prwd phase list                                 # 列出阶段
prwd log <content>                              # 记录发现
prwd decide <what> <why>                        # 记录决策
prwd error <summary> [--severity high|med|low]  # 记录错误
prwd error attempt <id> <action> --result fail|resolved  # 错误尝试
prwd error resolve <id> <resolution> [--root-cause text] # 解决错误
prwd error list [--active]                      # 列出错误
prwd search <query>                             # 全文搜索
```

## 规则

1. **新对话第一步执行 `prwd brief`**，恢复项目上下文
2. 技术栈约束用 `--priority critical` 标记
3. 同一错误失败 3 次后升级给用户
4. 所有命令安全无副作用，可 `SafeToAutoRun: true`
