package search

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Match struct {
	File    string
	Line    int
	Content string
}

type Config struct {
	Pattern    string
	Dir        string
	Ext        string
	IgnoreCase bool
	Workers    int
}

func collectFiles(dir, ext string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}

		if d.IsDir() {
			return nil
		}

		if ext != "" && filepath.Ext(path) != ext {
			return nil
		}

		files = append(files, path)

		return nil
	})

	return files, err
}

func searchFile(path string, cfg Config, results chan<- Match) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	pattern := cfg.Pattern
	if cfg.IgnoreCase {
		pattern = strings.ToLower(pattern)
	}

	scanner := bufio.NewScanner(f)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		compare := line
		if cfg.IgnoreCase {
			compare = strings.ToLower(line)
		}

		if strings.Contains(compare, pattern) {
			results <- Match{
				File:    path,
				Line:    lineNum,
				Content: line,
			}
		}
	}
}

func Run(cfg Config) ([]Match, error) {
	files, err := collectFiles(cfg.Dir, cfg.Ext)
	if err != nil {
		return nil, err
	}

	jobs := make(chan string, len(files))
	results := make(chan Match, 100)
	var wg sync.WaitGroup

	for i := 0; i < cfg.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for file := range jobs {
				searchFile(file, cfg, results)
			}
		}()
	}

	for _, f := range files {
		jobs <- f
	}

	go func() {
		wg.Wait()
		close(results) // signals the collector below that all workers are done
	}()

	// collect all matches — blocks until results channel is closed
	var matches []Match
	for match := range results {
		matches = append(matches, match)
	}

	return matches, nil
}
