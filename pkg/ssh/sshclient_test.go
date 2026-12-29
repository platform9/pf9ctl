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
		{true, "", proxy, `env -i PATH="$PATH" https_proxy=` + proxy + " sudo -E -H id"},
		{true, "pw", proxy, `echo pw | sudo -S su ; env -i PATH="$PATH" https_proxy=` + proxy + " sudo -E -H id"},
	} {
		ProxyViaEnv, SudoPassword = tc.viaEnv, tc.sudoPass
		if got := sudoCommand("id", tc.url); got != tc.want {
			t.Errorf("viaEnv=%v sudoPass=%q:\n got %q\nwant %q", tc.viaEnv, tc.sudoPass, got, tc.want)
		}
	}
}

// The sudo check runs "sudo -l", which fails if -E or -H is added.
func TestSudoCommandOption(t *testing.T) {
	defer func() { ProxyViaEnv = false }()
	ProxyViaEnv = true
	if got, want := sudoCommand("-l", "http://p:3128"), `env -i PATH="$PATH" https_proxy=http://p:3128 sudo -l`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
