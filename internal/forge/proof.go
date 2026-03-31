package forge

import (
	"crypto/sha256"
	"encoding/binary"
)

// ————————————————————————————————————————
// AnchorRecord
// ————————————————————————————————————————

// AnchorRecord 是写入链上的完整证据记录。
// 五个字段缺一不可 —— 少一个就有篡改空间。
type AnchorRecord struct {
	SpecHash      [32]byte
	EvaluatorHash [32]byte
	EvidenceHash  [32]byte
	Verdict       Verdict
	SettleAmount  int64
}

// Hash 计算用于链上锚定的组合哈希。
// 字段按固定顺序写入，不依赖 json.Marshal，没有不确定性。
func (r AnchorRecord) Hash() [32]byte {
	h := sha256.New()

	h.Write(r.SpecHash[:])
	h.Write(r.EvaluatorHash[:])
	h.Write(r.EvidenceHash[:])
	h.Write([]byte(r.Verdict))
	_ = binary.Write(h, binary.BigEndian, r.SettleAmount) // hash.Write never fails

	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}
