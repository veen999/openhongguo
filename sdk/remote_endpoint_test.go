package sdk

import "testing"

// 内置远程入口必须走主服务 HTTPS 转发，旧 taihe 直连端口已下线。
func TestRemoteSignerEndpoints(t *testing.T) {
	if unidbgSignerEndpoint != "https://hg.678120.cn:8888/api/v1/signers/unidbg" {
		t.Fatalf("unidbg endpoint = %s", unidbgSignerEndpoint)
	}
	if fridaSignerEndpoint != "https://hg.678120.cn:8888/api/v1/signers/frida" {
		t.Fatalf("frida endpoint = %s", fridaSignerEndpoint)
	}
}
