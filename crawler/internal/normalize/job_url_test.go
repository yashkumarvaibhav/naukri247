package normalize

import "testing"

func TestJobNumbers(t *testing.T) {
	for _, key := range []string{"gh_jid", "jid", "job_id", "jobId", "id", "req", "reqid", "requisitionId", "posting"} {
		for _, path := range []string{"/job", "/job/1234", "/job/123"} {
			base := "https://quill.test" + path
			want := base + "?" + key + "=123"
			if path == "/job/123" {
				want = base
			}
			if got := ApplyURL(base + "?gh_src=x&" + key + "=123"); got != want {
				t.Errorf("%s want %s", got, want)
			}
		}
	}
}
