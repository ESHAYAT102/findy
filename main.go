package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	maxWorkers  = 20
	bodyLimit   = 64 << 10
	requestTime = 6 * time.Second
	userAgent   = "findy/1.0"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true)
	statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
)

type Site struct {
	Name        string
	URLTemplate string
}

type Result struct {
	Site Site
	URL  string
}

type resultsMsg struct {
	results []Result
	err     error
}

type model struct {
	ctx       context.Context
	spinner   spinner.Model
	username  string
	siteCount int
	sites     []Site
	results   []Result
	err       error
}

func main() {
	flag.Usage = func() { printUsage(flag.CommandLine.Output()) }
	flag.Parse()
	if flag.NArg() != 1 {
		printUsage(os.Stderr)
		os.Exit(2)
	}

	username := normalizeUsername(flag.Arg(0))
	if username == "" {
		fmt.Fprintln(os.Stderr, "username is required")
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	results, err := run(ctx, username)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			os.Exit(130)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	printResults(results)
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "findy - search public profile URLs for a username")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  findy [username]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  -h, --help   show this help")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Example:")
	fmt.Fprintln(w, "  findy eshayat")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Output:")
	fmt.Fprintln(w, "  Instagram: https://www.instagram.com/eshayat")
}

func run(ctx context.Context, username string) ([]Result, error) {
	sites := defaultSites()
	if isTerminal(os.Stdin) && isTerminal(os.Stdout) {
		return runInteractive(ctx, username, sites)
	}
	return searchSites(ctx, username, sites)
}

func runInteractive(ctx context.Context, username string, sites []Site) ([]Result, error) {
	m := model{
		ctx:       ctx,
		spinner:   spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("205")))),
		username:  username,
		siteCount: len(sites),
		sites:     sites,
	}

	p := tea.NewProgram(m, tea.WithContext(ctx), tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		return nil, err
	}

	fm, ok := final.(model)
	if !ok {
		return nil, errors.New("unexpected terminal state")
	}
	if fm.err != nil {
		return fm.results, fm.err
	}

	return fm.results, nil
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, searchCmd(m.ctx, m.username, m.sites))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		}
	case resultsMsg:
		m.results = msg.results
		m.err = msg.err
		return m, tea.Quit
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m model) View() string {
	if m.err != nil {
		return titleStyle.Render("findy") + "\n" + errorStyle.Render(m.err.Error()) + "\n"
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		titleStyle.Render("findy"),
		statusStyle.Render(fmt.Sprintf("%s searching %q across %d sites", m.spinner.View(), m.username, m.siteCount)),
	)
}

func searchCmd(ctx context.Context, username string, sites []Site) tea.Cmd {
	return func() tea.Msg {
		results, err := searchSites(ctx, username, sites)
		return resultsMsg{results: results, err: err}
	}
}

func searchSites(ctx context.Context, username string, sites []Site) ([]Result, error) {
	if len(sites) == 0 {
		return nil, nil
	}

	client := &http.Client{Timeout: requestTime}
	jobs := make(chan Site)
	found := make(chan Result, len(sites))

	workers := maxWorkers
	if len(sites) < workers {
		workers = len(sites)
	}

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for site := range jobs {
				result, ok := checkSite(ctx, client, username, site)
				if !ok {
					continue
				}
				select {
				case found <- result:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	go func() {
		defer close(jobs)
		for _, site := range sites {
			select {
			case <-ctx.Done():
				return
			case jobs <- site:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(found)
	}()

	results := make([]Result, 0, len(sites))
	for result := range found {
		results = append(results, result)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Site.Name < results[j].Site.Name
	})

	if err := ctx.Err(); err != nil {
		return results, err
	}

	return results, nil
}

func checkSite(ctx context.Context, client *http.Client, username string, site Site) (Result, bool) {
	profileURL := buildProfileURL(site.URLTemplate, username)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, profileURL, nil)
	if err != nil {
		return Result{}, false
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return Result{}, false
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, bodyLimit))
	if err != nil {
		return Result{}, false
	}

	if looksLikeProfile(resp.StatusCode, resp.Request.URL.String(), body) {
		return Result{Site: site, URL: resp.Request.URL.String()}, true
	}

	return Result{}, false
}

func looksLikeProfile(status int, finalURL string, body []byte) bool {
	if status != http.StatusOK || len(body) == 0 {
		return false
	}

	parsed, err := url.Parse(finalURL)
	if err == nil {
		path := strings.ToLower(parsed.Path)
		if strings.Contains(path, "login") || strings.Contains(path, "signin") || strings.Contains(path, "signup") || strings.Contains(path, "auth") {
			return false
		}
	}

	text := strings.ToLower(string(body))
	for _, phrase := range notFoundPhrases {
		if strings.Contains(text, phrase) {
			return false
		}
	}

	return true
}

func buildProfileURL(template, username string) string {
	slug := normalizeUsername(username)
	return strings.ReplaceAll(template, "{username}", url.PathEscape(slug))
}

func normalizeUsername(username string) string {
	slug := strings.TrimSpace(username)
	slug = strings.TrimLeft(slug, "@")
	slug = strings.Trim(slug, "/")
	return slug
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func printResults(results []Result) {
	for _, result := range results {
		fmt.Printf("%s: %s\n", result.Site.Name, result.URL)
	}
}

var notFoundPhrases = []string{
	"page not found",
	"profile not found",
	"couldn't find",
	"does not exist",
	"doesn't exist",
	"not found",
	"no results found",
	"sorry, this page isn't available",
	"user not found",
	"user does not exist",
}
