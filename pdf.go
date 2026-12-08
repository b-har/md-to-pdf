package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

const readyJS = `(async () => {
  if (document.fonts && document.fonts.ready) {
    await document.fonts.ready;
  }
  const imgs = Array.from(document.images);
  await Promise.all(imgs.map((img) => {
    if (img.complete) return;
    return new Promise((resolve) => { img.onload = img.onerror = () => resolve(); });
  }));
  return true;
})()`

// pagePolicy forbids scripts, plugins and frames in the page, and stops it
// sending a form anywhere.
const pagePolicy = "script-src 'none'; object-src 'none'; frame-src 'none'; form-action 'none'; base-uri 'none'"

// jobTimeout covers starting the browser and making the PDF.
const jobTimeout = 2 * time.Minute

func writePDF(html, assetDir, dest string) error {
	browser, err := findBrowser()
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	fileServer := http.FileServer(http.Dir(assetDir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path == "/" {
			// The markdown may hold raw HTML. Nothing in it is allowed to
			// run: this server also hands out the files beside the
			// markdown, and a script could read them and send them away.
			w.Header().Set("Content-Security-Policy", pagePolicy)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(html))
			return
		}
		// Files only. A folder would be answered with a list of its files.
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		fileServer.ServeHTTP(w, r)
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(browser),
	)
	// One limit for the whole job, starting the browser included, so a
	// browser that never comes up cannot hold the program forever.
	jobCtx, jobCancel := context.WithTimeout(context.Background(), jobTimeout)
	defer jobCancel()
	allocCtx, allocCancel := chromedp.NewExecAllocator(jobCtx, opts...)
	defer allocCancel()

	// The first Run owns the browser for the life of its context, so that
	// context stays open until the PDF bytes are in hand. The shorter limit
	// below covers only the page work after the browser is up.
	browserCtx, browserCancel := chromedp.NewContext(allocCtx, chromedp.WithLogf(func(string, ...any) {}))
	defer browserCancel()
	if err := chromedp.Do(browserCtx, chromedp.Navigate("about:blank")); err != nil {
		if jobCtx.Err() != nil {
			return fmt.Errorf("start %s: no answer after %s", browser, jobTimeout)
		}
		return fmt.Errorf("start %s: %w", browser, err)
	}

	runCtx, runCancel := context.WithTimeout(browserCtx, 60*time.Second)
	defer runCancel()

	pageURL := "http://" + ln.Addr().String() + "/"
	if err := chromedp.Do(runCtx,
		chromedp.Navigate(pageURL),
		chromedp.WaitReady(chromedp.CSS("article.markdown-body")),
	); err != nil {
		return fmt.Errorf("open preview: %w", err)
	}
	if _, err := chromedp.Run(runCtx, chromedp.Evaluate[bool](readyJS, chromedp.EvalAwaitPromise)); err != nil {
		return fmt.Errorf("wait for preview: %w", err)
	}

	pdf, err := chromedp.Run(runCtx, chromedp.PrintToPDF(
		chromedp.PDFPrintBackground(),
		chromedp.PDFPreferCSSPageSize(),
		chromedp.PDFMargin(0),
		chromedp.PDFOutlineAndTagged(),
	))
	if err != nil {
		return fmt.Errorf("render pdf with %s: %w", browser, err)
	}
	if len(pdf) < 5 || string(pdf[:5]) != "%PDF-" {
		return fmt.Errorf("browser returned an empty pdf")
	}
	return replaceFile(dest, pdf)
}

func replaceFile(dest string, data []byte) error {
	dir := filepath.Dir(dest)
	f, err := os.CreateTemp(dir, ".md-to-pdf-*.pdf")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, werr := f.Write(data)
	cerr := f.Close()
	if werr != nil {
		_ = os.Remove(tmp)
		return werr
	}
	if cerr != nil {
		_ = os.Remove(tmp)
		return cerr
	}
	// Rename replaces an existing file, on Windows too.
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func findBrowser() (string, error) {
	candidates := browserCandidates()
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	for _, name := range []string{"chrome", "msedge", "chromium", "google-chrome", "microsoft-edge"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("md-to-pdf needs Chrome or Edge installed to render the preview")
}

func browserCandidates() []string {
	var paths []string
	add := func(p string) {
		if strings.TrimSpace(p) != "" {
			paths = append(paths, p)
		}
	}
	switch runtime.GOOS {
	case "windows":
		pf := os.Getenv("ProgramFiles")
		pf86 := os.Getenv("ProgramFiles(x86)")
		local := os.Getenv("LocalAppData")
		add(filepath.Join(pf, `Google\Chrome\Application\chrome.exe`))
		add(filepath.Join(local, `Google\Chrome\Application\chrome.exe`))
		add(filepath.Join(pf86, `Google\Chrome\Application\chrome.exe`))
		add(filepath.Join(pf86, `Microsoft\Edge\Application\msedge.exe`))
		add(filepath.Join(pf, `Microsoft\Edge\Application\msedge.exe`))
		add(filepath.Join(local, `Microsoft\Edge\Application\msedge.exe`))
	case "darwin":
		add("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")
		add("/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge")
		add("/Applications/Chromium.app/Contents/MacOS/Chromium")
	default:
		add("/usr/bin/google-chrome")
		add("/usr/bin/google-chrome-stable")
		add("/usr/bin/chromium")
		add("/usr/bin/chromium-browser")
		add("/usr/bin/microsoft-edge")
	}
	return paths
}
