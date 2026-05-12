// Package tasks 查询异步任务结果端点,并提供 Wait helper 轮询任务直到进入
// 终态。
//
// JieKou 平台的异步端点返回 {"task_id": "..."} 包装。用 Service.Get 拉取当前
// 结果,或用 Service.Wait 阻塞直到任务成功、失败,或给定的截止时间到达。
//
// 详见 https://docs.jiekou.ai/docs/models/reference-get-async-task-result。
package tasks
