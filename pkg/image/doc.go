// Package image 提供对所有图像生成端点的访问,涵盖 https://api.jiekou.ai/v3/{slug}
// (同步)与 https://api.jiekou.ai/v3/async/{slug}(异步,例如 Midjourney)。
//
// 该包提供两层接口:
//
//   - 通用分发器(Service.Sync、Service.Async),按 Slug 路由,接受任意请求体
//     并把响应反序列化到调用方提供的任意类型。覆盖平台全部端点,无需为每个
//     端点写样板代码。
//
//   - 强类型便捷方法(如 Seedream45、FluxKontextPro、MidjourneyText2Image),
//     为最常用的端点提供完整的请求/响应结构体,获得 IDE 智能补全。
//
// 所有以常量形式定义的 Slug 取值都与平台文档里的 curl 示例严格一致。
package image
