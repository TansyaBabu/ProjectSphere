// Command loadtest simulates people using the API at the same time and reports
// how fast it answers. It only reads data. Run it against a server with the demo data:
//
//	go run ./loadtest -users 100 -duration 30s
//
// It exits with an error when more than 1 % of requests fail or when the 95th
// percentile is above the -p95 limit, so it can also be used in a pipeline.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

// One person per role and organization. Simulated users share these sessions,
// because the API limits sign-in attempts.
var accounts = []string{"anita@meridian.test", "rohan@meridian.test", "priya@meridian.test", "karthik@meridian.test",
	"sneha@meridian.test", "daniel@lakeview.test", "maria@lakeview.test", "tom@lakeview.test"}

type session struct {
	token        string
	organization string
	tasks        []string
}

type sample struct {
	name string
	took time.Duration
	err  error
}

type tester struct {
	base   string
	client *http.Client
}

func main() {
	base := flag.String("url", "http://localhost:8080", "address of the API")
	users := flag.Int("users", 100, "people at the same time")
	duration := flag.Duration("duration", 30*time.Second, "how long to run")
	think := flag.Duration("think", time.Second, "average pause between two requests of one person")
	limit := flag.Duration("p95", 500*time.Millisecond, "highest acceptable 95th percentile")
	password := flag.String("password", "Demo@1234", "password of the demo accounts")
	flag.Parse()
	if *users < 1 || *duration <= 0 || *think <= 0 {
		fmt.Fprintln(os.Stderr, "users, duration and think must be positive")
		os.Exit(2)
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = *users
	t := tester{strings.TrimSuffix(*base, "/"), &http.Client{Timeout: 15 * time.Second, Transport: transport}}
	if err := t.run(*users, *duration, *think, *limit, *password); err != nil {
		fmt.Fprintln(os.Stderr, "\nFAILED:", err)
		os.Exit(1)
	}
	fmt.Println("\nPASSED")
}

func (t tester) run(users int, duration, think, limit time.Duration, password string) error {
	var sessions []session
	for _, email := range accounts {
		s, err := t.signIn(email, password)
		if err != nil {
			return fmt.Errorf("sign in as %s: %w", email, err)
		}
		sessions = append(sessions, s)
	}
	fmt.Printf("%d people for %s, about one request each per %s\n\n", users, duration, think)

	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()
	perUser := make([][]sample, users)
	var wg sync.WaitGroup
	start := time.Now()
	for i := range users {
		wg.Add(1)
		go func() {
			defer wg.Done()
			perUser[i] = t.person(ctx, sessions[i%len(sessions)], think)
		}()
	}
	wg.Wait()
	return report(slices.Concat(perUser...), time.Since(start), limit)
}

func (t tester) signIn(email, password string) (session, error) {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	res, err := t.client.Post(t.base+"/api/v1/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		return session{}, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return session{}, fmt.Errorf("status %d", res.StatusCode)
	}
	var out struct {
		Token string
		User  struct{ Organization struct{ ID string } }
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return session{}, err
	}
	s := session{token: out.Token, organization: out.User.Organization.ID}
	raw, err := t.get(context.Background(), s, "/tasks?page_size=20")
	if err != nil {
		return s, err
	}
	var tasks struct{ Items []struct{ ID string } }
	if err := json.Unmarshal(raw, &tasks); err != nil {
		return s, err
	}
	for _, item := range tasks.Items {
		s.tasks = append(s.tasks, item.ID)
	}
	if len(s.tasks) == 0 {
		return s, errors.New("this account has no tasks; is the demo data loaded?")
	}
	return s, nil
}

func (t tester) get(ctx context.Context, s session, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.base+"/api/v1"+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	res, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err == nil && res.StatusCode != http.StatusOK {
		err = fmt.Errorf("status %d", res.StatusCode)
	}
	return raw, err
}

// person clicks through the app: mostly lists and tasks, sometimes the dashboard.
func (t tester) person(ctx context.Context, s session, think time.Duration) []sample {
	var out []sample
	for {
		pause := time.Duration((0.5 + rand.Float64()) * float64(think))
		select {
		case <-ctx.Done():
			return out
		case <-time.After(pause):
		}
		task := s.tasks[rand.IntN(len(s.tasks))]
		name, path := "Open a task", "/tasks/"+task
		switch n := rand.IntN(100); {
		case n < 15:
			name, path = "Dashboard", "/dashboard"
		case n < 35:
			name, path = "Project list", "/projects?sort=end_date&order=asc"
		case n < 55:
			name, path = "Task list", "/tasks?sort=priority&order=desc"
		case n < 65:
			name, path = "Task search", "/tasks?search=plan"
		case n < 75:
			name, path = "Comments", "/tasks/"+task+"/comments"
		case n < 85:
			name, path = "Unread number", "/notifications/unread-count"
		case n < 90:
			name, path = "Organization", "/organization"
		}
		start := time.Now()
		raw, err := t.get(ctx, s, path)
		if ctx.Err() != nil {
			return out // cut off by the end of the test, not by the server
		}
		if err == nil && name == "Organization" && !bytes.Contains(raw, []byte(s.organization)) {
			err = errors.New("ANSWER BELONGS TO ANOTHER ORGANIZATION")
		}
		out = append(out, sample{name, time.Since(start), err})
	}
}

func percentile(sorted []time.Duration, p int) time.Duration {
	return sorted[min(len(sorted)-1, len(sorted)*p/100)].Round(100 * time.Microsecond)
}

func report(all []sample, took, limit time.Duration) error {
	if len(all) == 0 {
		return errors.New("no request was finished")
	}
	groups := map[string][]time.Duration{}
	problems := map[string]int{}
	failed := 0
	for _, s := range all {
		groups[s.name] = append(groups[s.name], s.took)
		groups["ALL"] = append(groups["ALL"], s.took)
		if s.err != nil {
			failed++
			problems[s.err.Error()]++
		}
	}
	names := []string{}
	for name := range groups {
		if name != "ALL" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	fmt.Printf("%-15s %9s %10s %10s %10s %10s\n", "Request", "Count", "Median", "95 %", "99 %", "Slowest")
	for _, name := range append(names, "ALL") {
		d := groups[name]
		slices.Sort(d)
		fmt.Printf("%-15s %9d %10s %10s %10s %10s\n", name, len(d), percentile(d, 50), percentile(d, 95), percentile(d, 99), percentile(d, 100))
	}
	fmt.Printf("\n%.0f requests per second, %d of %d failed\n", float64(len(all))/took.Seconds(), failed, len(all))
	for text, n := range problems {
		fmt.Printf("  %dx %s\n", n, text)
	}
	if failed*100 > len(all) {
		return fmt.Errorf("%d of %d requests failed, the limit is 1 %%", failed, len(all))
	}
	if p := percentile(groups["ALL"], 95); p > limit {
		return fmt.Errorf("the 95th percentile is %s, the limit is %s", p, limit)
	}
	return nil
}
