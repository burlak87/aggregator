package parser

import "testing"

const rss2Fixture = `<?xml version="1.0"?>
<rss version="2.0"><channel>
  <title>Remote Jobs</title>
  <item>
    <title>Senior Go Developer</title>
    <link>https://jobs.example/1</link>
    <pubDate>Mon, 02 Jun 2025 15:04:05 +0000</pubDate>
    <description>Remote Go position</description>
  </item>
  <item>
    <title>Backend Engineer</title>
    <link>https://jobs.example/2</link>
    <pubDate>Tue, 03 Jun 2025 10:00:00 +0000</pubDate>
    <description>Kafka, Go</description>
  </item>
  <item><title></title><link>https://jobs.example/3</link></item>
</channel></rss>`

func TestParseRSS2(t *testing.T) {
	jobs, err := ParseRSS([]byte(rss2Fixture), "remoteok")
	if err != nil {
		t.Fatalf("ParseRSS: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("ожидали 2 (пустой title пропущен), got %d", len(jobs))
	}
	j := jobs[0]
	if j.Title != "Senior Go Developer" || j.URL != "https://jobs.example/1" {
		t.Errorf("job0: %+v", j)
	}
	if j.Description != "Remote Go position" || j.Source != "remoteok" {
		t.Errorf("job0 meta: %+v", j)
	}
	if j.Published.IsZero() || j.Published.Year() != 2025 {
		t.Errorf("pubDate не распарсился: %v", j.Published)
	}
}

const atomFixture = `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Jobs Feed</title>
  <entry>
    <title>Go Developer (Atom)</title>
    <link href="https://jobs.example/atom/1" rel="alternate"/>
    <updated>2025-06-02T15:04:05Z</updated>
    <summary>Atom job entry</summary>
  </entry>
</feed>`

func TestParseAtom(t *testing.T) {
	jobs, err := ParseRSS([]byte(atomFixture), "atomfeed")
	if err != nil {
		t.Fatalf("ParseRSS (atom): %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("ожидали 1 запись, got %d", len(jobs))
	}
	if jobs[0].Title != "Go Developer (Atom)" || jobs[0].URL != "https://jobs.example/atom/1" {
		t.Errorf("atom job: %+v", jobs[0])
	}
	if jobs[0].Published.IsZero() {
		t.Errorf("updated не распарсился: %v", jobs[0].Published)
	}
}
