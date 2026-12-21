// Command remote-reader serves literature through a CLI, a generic HTTP
// integration, or a Twilio Messaging webhook.
package main

import (
	"bufio"
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/isomorphisms/sms-book-reader/internal/remote"
	"github.com/isomorphisms/sms-book-reader/internal/sms"
)

//go:embed books.json
var files embed.FS

func usage() {
	fmt.Fprintln(os.Stderr, "usage: remote-reader [chat [SENDER]] | books | cache-books [picks] | message SENDER 'hi' | serve [ADDR] | serve-twilio [ADDR]")
}

func reply(handler sms.Handler, sender, body string, out io.Writer) error {
	messages, err := handler.Handle(context.Background(), sms.Inbound{From: sender, Body: body})
	if err != nil {
		return err
	}
	for _, m := range messages {
		if _, err := fmt.Fprintln(out, m.Body); err != nil {
			return err
		}
	}
	return nil
}

// A local conversation exercises the very same turns as /inbound. On a
// terminal, Return is a convenient alias for the flip phone's zero key.
func chat(handler sms.Handler, sender string, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	// Reopen the passage in view, including a cited detour with pending choices.
	body := "00"
	for {
		if err := reply(handler, sender, body, out); err != nil {
			fmt.Fprintln(out, err)
		}
		if !scanner.Scan() {
			return scanner.Err()
		}
		body = strings.TrimSpace(scanner.Text())
		if strings.EqualFold(body, "quit") {
			return nil
		}
		if body == "" {
			body = "0"
		}
	}
}

func cacheBooks(ctx context.Context, catalog *remote.Catalog, texts *remote.Texts, out io.Writer, picksOnly bool) error {
	var failures []error
	for i := range catalog.Books {
		b := &catalog.Books[i]
		if picksOnly && b.OpeningLabel == "" {
			continue
		}
		if err := texts.CacheBook(ctx, b); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", b.ID, err))
			continue
		}
		if _, err := fmt.Fprintf(out, "cached %s %s\n", b.ID, b.SourceBlob); err != nil {
			return err
		}
	}
	return errors.Join(failures...)
}

func main() {
	data, err := files.ReadFile("books.json")
	if err != nil {
		log.Fatal(err)
	}
	catalog, err := remote.ParseCatalog(data)
	if err != nil {
		log.Fatal(err)
	}
	root := os.Getenv("SMS_READER_HOME")
	if root == "" {
		userDir, err := os.UserHomeDir()
		if err != nil {
			log.Fatal(err)
		}
		root = filepath.Join(userDir, ".local", "state", "sms-book-reader")
	}
	root = filepath.Join(root, "remote") // independent of existing mock bookmarks
	client := &http.Client{Timeout: 15 * time.Second}
	reader := &remote.Service{Catalog: catalog, Texts: &remote.Texts{CacheDir: root, Client: client}, Store: remote.Store{Dir: root}}
	if os.Getenv("SMS_JOURNAL") == "1" {
		reader.Journal, err = remote.OpenJournal(root)
		if err != nil {
			log.Fatal(err)
		}
		defer reader.Journal.Close()
	} else if _, e := os.Stat(filepath.Join(root, "turns.v1")); !os.IsNotExist(e) {
		log.Fatal("journal home requires SMS_JOURNAL=1")
	}
	dispatch := sms.Dispatch{Default: reader, Services: map[string]sms.Handler{"book": reader}}
	args := os.Args[1:]
	if len(args) == 0 {
		args = []string{"chat"}
	}
	switch args[0] {
	case "chat":
		sender := "local"
		if len(args) == 2 {
			sender = args[1]
		}
		if len(args) > 2 {
			usage()
			os.Exit(2)
		}
		if err := chat(dispatch, sender, os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
	case "books":
		for i, book := range catalog.Books {
			fmt.Printf("%d %s\n", i+1, book.Title)
		}
	case "cache-books":
		picksOnly := len(args) == 2 && args[1] == "picks"
		if len(args) != 1 && !picksOnly {
			usage()
			os.Exit(2)
		}
		if err := cacheBooks(context.Background(), catalog, reader.Texts, os.Stdout, picksOnly); err != nil {
			log.Fatal(err)
		}
	case "message":
		if len(args) < 3 {
			usage()
			os.Exit(2)
		}
		if err := reply(dispatch, args[1], strings.Join(args[2:], " "), os.Stdout); err != nil {
			log.Fatal(err)
		}
	case "serve", "serve-twilio":
		if reader.Journal != nil {
			go func() {
				ticker := time.NewTicker(time.Minute)
				defer ticker.Stop()
				for range ticker.C {
					info, e := os.Stat(filepath.Join(root, "turns.v1"))
					if e != nil {
						log.Fatal(e)
					}
					if info.Size() >= 4<<30 {
						if e := reader.Journal.Compact(); e != nil {
							log.Fatal(e)
						}
					}
				}
			}()
		}
		if len(args) > 2 {
			usage()
			os.Exit(2)
		}
		addr := "127.0.0.1:8788"
		if len(args) > 1 {
			addr = args[1]
		}
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			log.Fatal(err)
		}
		var handler http.Handler
		if args[0] == "serve-twilio" {
			handler, err = sms.TwilioHandler(dispatch, os.Getenv("SMS_BOOK_TWILIO_URL"), os.Getenv("TWILIO_AUTH_TOKEN"))
			if err != nil {
				log.Fatal(err)
			}
		} else {
			token := os.Getenv("SMS_BOOK_HTTP_TOKEN")
			if token == "" && host != "127.0.0.1" && host != "localhost" && host != "::1" {
				log.Fatal("nonloopback HTTP listener requires SMS_BOOK_HTTP_TOKEN")
			}
			handler = sms.HTTPHandler(dispatch, token)
		}
		server := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second}
		log.Printf("remote reader %s listening on %s", args[0], addr)
		log.Fatal(server.ListenAndServe())
	default:
		usage()
		os.Exit(2)
	}
}
