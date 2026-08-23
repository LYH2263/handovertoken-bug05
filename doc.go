// Package handovertoken 提供一次性移交令牌能力。
//
// 令牌签发后可在租约窗口内续期，最终只能被消费一次；
// 撤销会立即失效并通知已注册的撤销监听器。支持审计与持久化。
//
// 能力概览：
//   - Issue：签发移交令牌
//   - Consume：一次性消费令牌
//   - RenewLease：续期租约
//   - Revoke：撤销并传播
//   - WatchRevocation：注册撤销监听
package handovertoken
