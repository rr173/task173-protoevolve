// Package smoke 提供 --smoke-test 离线自检：真实创建数据、关闭重开数据库验证恢复。
package smoke

import (
	"fmt"
	"os"

	"task173-protoevolve/internal/model"
	"task173-protoevolve/internal/service"
	"task173-protoevolve/internal/store"
)

// Run 执行完整自检流程。
// dbPath 指向真实 SQLite 文件；结束后不删除，供重复验证。
func Run(dbPath string) error {
	s, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("打开数据库失败: %w", err)
	}
	svc := service.New(s)

	// 1. 创建协议与两个版本。
	proto, err := svc.CreateProtocol("chat-proto", "即时通信开放协议", "maintainer-a")
	if err != nil {
		return err
	}
	v1, err := svc.CreateVersion(proto.ID, 1, 0, 0)
	if err != nil {
		return err
	}
	v2, err := svc.CreateVersion(proto.ID, 1, 1, 0)
	if err != nil {
		return err
	}

	// 2. v1 消息与字段。
	msg1, err := svc.CreateMessage(v1.ID, "hello", "打招呼消息")
	if err != nil {
		return err
	}
	if _, err := svc.AddField(msg1.ID, 1, "greeting", "string", model.FieldRequired, false, "", "maintainer-a"); err != nil {
		return err
	}
	if _, err := svc.AddField(msg1.ID, 2, "nonce", "int64", model.FieldOptional, true, "0", "maintainer-a"); err != nil {
		return err
	}

	// 3. v2 新增必需字段（无默认值）-> 制造不兼容。
	msg2, err := svc.CreateMessage(v2.ID, "hello", "打招呼消息 v2")
	if err != nil {
		return err
	}
	if _, err := svc.AddField(msg2.ID, 1, "greeting", "string", model.FieldRequired, false, "", "maintainer-a"); err != nil {
		return err
	}
	if _, err := svc.AddField(msg2.ID, 3, "token", "string", model.FieldRequired, false, "", "maintainer-a"); err != nil {
		return err
	}

	// 4. 声明能力（发布前）。
	if _, err := svc.DeclareCapability(v2.ID, "compress", "消息压缩", ""); err != nil {
		return err
	}
	if _, err := svc.DeclareCapability(v1.ID, "compress", "消息压缩", ""); err != nil {
		return err
	}

	// 5. 校验并发布 v1；v2 校验并发布。
	if _, err := svc.ValidateVersion(v1.ID); err != nil {
		return err
	}
	if _, err := svc.PublishVersion(v1.ID); err != nil {
		return err
	}
	if _, err := svc.ValidateVersion(v2.ID); err != nil {
		return err
	}
	if _, err := svc.PublishVersion(v2.ID); err != nil {
		return err
	}

	// 6. 端点：旧客户端 vs 新服务端 -> 不兼容证明。
	clientOld, err := svc.CreateEndpoint(proto.ID, "client-1.0", model.RoleClient, 1, 0, 1, 0, false, []string{"compress"})
	if err != nil {
		return err
	}
	serverNew, err := svc.CreateEndpoint(proto.ID, "server-1.1", model.RoleServer, 1, 1, 1, 1, true, []string{"compress"})
	if err != nil {
		return err
	}
	proof1, err := svc.CreateProof(proto.ID, clientOld.ID, serverNew.ID)
	if err != nil {
		return err
	}
	if proof1.Status != model.ProofIncompatible {
		return fmt.Errorf("期望不兼容证明，实际 %s", proof1.Status)
	}

	// 7. 客户端升级到 1.1 -> 兼容证明并冻结契约。
	clientNew, err := svc.CreateEndpoint(proto.ID, "client-1.1", model.RoleClient, 1, 1, 1, 1, false, []string{"compress"})
	if err != nil {
		return err
	}
	proof2, err := svc.CreateProof(proto.ID, clientNew.ID, serverNew.ID)
	if err != nil {
		return err
	}
	if proof2.Status != model.ProofCompatible {
		return fmt.Errorf("期望兼容证明，实际 %s", proof2.Status)
	}
	contract, err := svc.CreateContract(proto.ID, "chat-1.1-matrix", proof2.ID)
	if err != nil {
		return err
	}
	frozen, err := svc.FreezeContract(contract.ID)
	if err != nil {
		return err
	}
	if frozen.Status != model.ContractFrozen {
		return fmt.Errorf("契约未冻结: %s", frozen.Status)
	}

	// 8. 已发布版本禁止修改字段语义（跨主版本直接覆盖拒绝）。
	if _, err := svc.ChangeFieldSemantics(2, model.FieldRequired, false, "", "maintainer-a", -1); err == nil {
		return fmt.Errorf("期望发布后字段语义修改被拒绝，实际成功")
	}

	// 9. 重启恢复验证：关闭并重新打开同一数据库。
	contractID := contract.ID
	proof2ID := proof2.ID
	protoID := proto.ID
	if err := s.Close(); err != nil {
		return err
	}
	s2, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("重开数据库失败: %w", err)
	}
	defer s2.Close()
	svc2 := service.New(s2)
	got, err := svc2.GetContract(contractID)
	if err != nil {
		return fmt.Errorf("重启后契约不可查: %w", err)
	}
	if got.Status != model.ContractFrozen {
		return fmt.Errorf("重启后契约状态丢失: %s", got.Status)
	}
	gotProof, err := svc2.GetProof(proof2ID)
	if err != nil {
		return fmt.Errorf("重启后证明不可查: %w", err)
	}
	if gotProof.Status != model.ProofCompatible {
		return fmt.Errorf("重启后证明结论丢失: %s", gotProof.Status)
	}
	steps, err := svc2.ListProofSteps(proof2ID)
	if err != nil {
		return err
	}
	if len(steps) < 4 {
		return fmt.Errorf("证明步骤不完整: %d 条", len(steps))
	}
	protocols, err := svc2.ListProtocols()
	if err != nil {
		return err
	}
	if len(protocols) != 1 || protocols[0].ID != protoID {
		return fmt.Errorf("重启后协议列表异常")
	}
	// 10. 契约哈希稳定性：再次读取矩阵条目并验证可解析。
	entries, err := svc2.ListContractEntries(contractID)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return fmt.Errorf("契约矩阵条目为空")
	}
	fmt.Printf("SMOKE-OK protocol=%s v1=%s v2=%s proof1=%s proof2=%s contract=%s entries=%d steps=%d db=%s\n",
		proto.Name, v1.VersionKey(), v2.VersionKey(),
		proof1.Status, gotProof.Status, frozen.Status, len(entries), len(steps), dbPath)
	return nil
}

// RunMain 由 main 调用；返回退出码。
func RunMain(dbPath string) int {
	if dbPath == "" {
		dbPath = "smoke.db"
	}
	if err := Run(dbPath); err != nil {
		fmt.Fprintln(os.Stderr, "SMOKE-FAIL:", err)
		return 1
	}
	return 0
}
