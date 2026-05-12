// Package audio 提供对 JieKou AI 音频端点的访问,涵盖文本转语音、语音转文本、
// 声音克隆与音乐生成。
//
// 音频端点分两类:同步类挂在 /v3/{slug} 下,直接返回音频数据;异步类挂在
// /v3/async/{slug} 下,返回 task_id,需要通过 tasks 包轮询。
package audio
