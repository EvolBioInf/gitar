package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/evolbioinf/clio"
	"github.com/evolbioinf/gitar/util"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"time"
)

type Results struct {
	Count   int    `json:"count"`
	Uniques int    `json:"uniques"`
	Views   []*Day `json:"views"`
	Clones  []*Day `json:"clones"`
}
type Day struct {
	Timestamp string `json:"timestamp"`
	Count     int    `json:"count"`
	Uniques   int    `json:uniques"`
}

func main() {
	util.PrepLog("gitar")
	u := "gitar -t <token> [option]..."
	p := "Obtain traffic information for GitHub repositories."
	e := "gitar -t mySecretToken -c"
	clio.Usage(u, p, e)
	optV := flag.Bool("v", false, "version")
	optT := flag.String("t", "", "token")
	optO := flag.String("o", "evolbioinf", "owner")
	optR := flag.String("r", "gitar", "repo")
	optC := flag.Bool("c", false, "clones (default views)")
	flag.Parse()
	if *optV {
		util.Version()
	}
	if *optT == "" {
		m := "please provide an access token " +
			"for your repo"
		log.Fatal(m)
	}
	var url string
	c := "https://api.github.com/repos/"
	v := "%s/%s/traffic/%s"
	url = c + v
	count := "views"
	if *optC {
		count = "clones"
	}
	url = fmt.Sprintf(url, *optO, *optR, count)
	req, err := http.NewRequest("GET", url, nil)
	util.Check(err)
	token := fmt.Sprintf("Bearer %s", *optT)
	req.Header.Set("Authorization", token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	util.Check(err)
	defer resp.Body.Close()
	d, err := io.ReadAll(resp.Body)
	util.Check(err)
	var results Results
	err = json.Unmarshal(d, &results)
	util.Check(err)
	w := tabwriter.NewWriter(os.Stdout, 0, 1, 2, ' ', 0)
	fmt.Fprintf(w, "# Date\tTotal\tUnique\n")
	for _, view := range results.Views {
		date := strings.Split(view.Timestamp, "T")[0]
		fmt.Fprintf(w, "%s\t%d\t%d\n",
			date,
			view.Count,
			view.Uniques)
	}
	for _, clone := range results.Clones {
		date := strings.Split(clone.Timestamp, "T")[0]
		fmt.Fprintf(w, "%s\t%d\t%d\n",
			date,
			clone.Count,
			clone.Uniques)
	}
	w.Flush()
}
