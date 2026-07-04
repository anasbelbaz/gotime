// gotime converts between Unix timestamps and human-readable dates.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	format := flag.String("f", time.RFC3339, "output layout for date formatting")
	utc := flag.Bool("u", false, "render in UTC instead of local time")
	flag.Parse()

	loc := time.Local
	if *utc {
		loc = time.UTC
	}

	args := flag.Args()
	if len(args) == 0 {
		now := time.Now().In(loc)
		fmt.Printf("%d\t%s\n", now.Unix(), now.Format(*format))
		return
	}

	for _, a := range args {
		if sec, err := strconv.ParseInt(a, 10, 64); err == nil {
			t := time.Unix(sec, 0).In(loc)
			fmt.Println(t.Format(*format))
			continue
		}
		t, err := time.Parse(time.RFC3339, a)
		if err != nil {
			fmt.Fprintf(os.Stderr, "gotime: cannot parse %q (want a Unix timestamp or RFC3339 date)\n", a)
			os.Exit(1)
		}
		fmt.Println(t.In(loc).Unix())
	}
}
