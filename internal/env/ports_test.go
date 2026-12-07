package env

import "testing"

// Compose 5.x writes Publishers as URL/TargetPort/PublishedPort, one entry per
// address family, so the same mapping appears twice.
func TestParsePsReadsCompose5Publishers(t *testing.T) {
	out := []byte(`[
	 {"Service":"webserver74","State":"running","Publishers":[
	   {"URL":"0.0.0.0","TargetPort":80,"PublishedPort":8074,"Protocol":"tcp"},
	   {"URL":"::","TargetPort":80,"PublishedPort":8074,"Protocol":"tcp"}]},
	 {"Service":"webserver","State":"running","Publishers":[
	   {"URL":"0.0.0.0","TargetPort":80,"PublishedPort":80,"Protocol":"tcp"},
	   {"URL":"0.0.0.0","TargetPort":443,"PublishedPort":4431,"Protocol":"tcp"}]},
	 {"Service":"database","State":"running","Publishers":[
	   {"URL":"127.0.0.1","TargetPort":3306,"PublishedPort":3306,"Protocol":"tcp"}]},
	 {"Service":"unpublished","State":"running","Publishers":[
	   {"URL":"","TargetPort":9000,"PublishedPort":0,"Protocol":"tcp"}]}
	]`)
	got := ParsePs(out)
	want := []string{"8074→80", "80→80, 4431→443", "3306→3306", ""}
	if len(got) != len(want) {
		t.Fatalf("services: %+v", got)
	}
	for i, w := range want {
		if got[i].Ports != w {
			t.Errorf("%s: ports %q, want %q", got[i].Name, got[i].Ports, w)
		}
	}
}
