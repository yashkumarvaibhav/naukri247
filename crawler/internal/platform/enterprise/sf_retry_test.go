package enterprise

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestSFListTransport(t *testing.T) {
	for _, persistent := range []bool{false, true} {
		attempts := 0
		res, err := list(platform.SuccessFactors, platform.Board{Token: "jobs.fable.test"}, func(u string, _ []byte) ([]byte, error) {
			i := 1
			if _, s, ok := strings.Cut(u, "&startrow="); ok {
				if _, e := fmt.Sscan(s, &i); e != nil {
					t.Fatal(e)
				}
				i++
			}
			if i == 3 {
				attempts++
				if persistent || attempts == 1 {
					return nil, io.ErrUnexpectedEOF
				}
			}
			return fmt.Appendf(nil, `Page %d of 7<table><tr><td><a href="/job/Engineer/%d/">Software Engineer</a></td></tr></table>`, i, i), nil
		})
		want := 7
		if persistent {
			want--
		}
		if err != nil || attempts != 2 || res.Truncated != persistent || len(res.Postings) != want {
			t.Errorf("persistent=%t err=%v attempts=%d truncated=%t rows=%d", persistent, err, attempts, res.Truncated, len(res.Postings))
		}
	}
}
