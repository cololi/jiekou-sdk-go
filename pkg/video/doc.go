// Package video 提供对所有视频生成端点的访问。
//
// 平台暴露两套入口:
//
//   - 统一入口 POST /v3/video/create,接受 {model, ...params},内部路由到
//     底层 provider。
//
//   - 每个模型独立的异步端点 POST /v3/async/{slug},便于精细控制 provider 专
//     有参数。
//
// 所有视频端点均为异步:它们返回 {task_id} 包装,通过 tasks 子包轮询直至
// 完成。
package video
