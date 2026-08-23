package semantic

import "testing"

func TestBug01_Int32WideningCompatibility(t *testing.T) {
	if !TypeCompatible("int32", "int64") {
		t.Fatal("int32 发送方应允许写入 int64 接收方")
	}
}
