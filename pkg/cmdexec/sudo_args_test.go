package cmdexec

import (
	"strings"
	"testing"

	"github.com/platform9/pf9ctl/pkg/ssh"
)

func TestSudoArgs(t *testing.T) {
	defer func() { ssh.ProxyViaEnv = false }()
	const proxy = "http://u:pass123@p:3128"
	for _, tc := range []struct {
		viaEnv    bool
		url, name string
		want      string
	}{
		{false, proxy, "id", "https_proxy=" + proxy + " id x"},
		{true, proxy, "id", "-E -H id x"},
		{true, proxy, "-l", "-l x"},
		{true, "", "id", "id x"},
	} {
		ssh.ProxyViaEnv = tc.viaEnv
		got := strings.Join(LocalExecutor{ProxyUrl: tc.url}.sudoArgs(tc.name, []string{"x"}), " ")
		if got != tc.want {
			t.Errorf("viaEnv=%v name=%q: got %q, want %q", tc.viaEnv, tc.name, got, tc.want)
		}
	}
}
