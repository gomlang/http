// Run with Go 1.26 from the repository root.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"
)

func main() {
	f, e := os.Create("tests/range_reference_test.goml")
	if e != nil {
		panic(e)
	}
	defer f.Close()
	fmt.Fprintln(f, "package tests;\nuse ecosystem::http;\nuse std::testing;\n#[test]\nfn go_serve_content_ranges() -> () {")
	for _, h := range []string{"bytes=0-1", "bytes=2-", "bytes=-3", "bytes=-99", "bytes=3-99", "bytes=10-", "bytes=99-100"} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Range", h)
		w := httptest.NewRecorder()
		http.ServeContent(w, r, "data", time.Time{}, strings.NewReader("0123456789"))
		fmt.Fprintf(f, "match testing::expect_ok(http::parse_byte_ranges(Some(%q), 10, http::RangeLimits::standard()), \"Go ServeContent\") {\n", h)
		if w.Code == 206 {
			fmt.Fprintf(f, "http::RangeSelection::Satisfiable(ranges) => testing::assert_eq(testing::expect_ok(http::format_content_range(Some(ranges[0]), 10), \"format\"), %q),\n", w.Header().Get("Content-Range"))
		} else if w.Code == 416 {
			fmt.Fprintln(f, "http::RangeSelection::Unsatisfiable => (),")
		} else {
			panic(w.Code)
		}
		fmt.Fprintln(f, "_ => testing::fail(\"Go differential mismatch\"),\n}")
	}
	fmt.Fprintln(f, "}")
}
