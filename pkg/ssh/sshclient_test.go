package ssh

import "testing"

// PCD-9384: with ProxyViaEnv the proxy URL must come before sudo, never after
// it, because sudo logs its arguments. Without it nothing changes.
func TestSudoCommand(t *testing.T) {
	defer func() { ProxyViaEnv, SudoPassword = false, "" }()
	const proxy = "http://u:pass123@p:3128"
	for _, tc := range []struct {
		viaEnv              bool
		sudoPass, url, want string
	}{
		{false, "", "", "sudo id"},
		{false, "", proxy, "https_proxy=" + proxy + " sudo id"},
		{false, "pw", proxy, "https_proxy=" + proxy + " echo pw | sudo -S su ; sudo id"},
		{true, "", "", "sudo id"},
		{true, "", proxy, "https_proxy=" + proxy + " sudo -E -H id"},
		{true, "pw", proxy, "echo pw | sudo -S su ; https_proxy=" + proxy + " sudo -E -H id"},
	} {
		ProxyViaEnv, SudoPassword = tc.viaEnv, tc.sudoPass
		if got := sudoCommand("id", tc.url); got != tc.want {
			t.Errorf("viaEnv=%v sudoPass=%q:\n got %q\nwant %q", tc.viaEnv, tc.sudoPass, got, tc.want)
		}
	}
}
