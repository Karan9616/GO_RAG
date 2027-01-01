package chat

// REPL stands for:
// - Read
// - Evaluate
// - Print
// - Loop

// Essentially:
// Read user input
//       |
//       v
// Send to LLM
//       |
//       v
// Receive response
//       |
//       v
// Print response
//       |
//       v
// Repeat

import (
	"Go_RAG/llm"
	"Go_RAG/rag"
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"sync"
	"time"
)

type Options struct {
	// this is a markown file that contains the system prompt for the llm chat
	SystemPromptFile string
}

func RunREPL(ctx context.Context, client *llm.Client, retriever *rag.Retriever, opts Options) error {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	history, err := seedHistory(opts.SystemPromptFile)
	if err != nil {
		return err
	}

	fmt.Println("Chat session started. Type Q to quit.")

	for {
		fmt.Print("\n> ")
		if !in.Scan() {
			if err := in.Err(); err != nil {
				return err
			}
			return nil
		}

		input := strings.TrimSpace(in.Text())
		if input == "" {
			continue
		}

		if strings.EqualFold(input, "q") || strings.EqualFold(input, "/exit") || strings.EqualFold(input, "exit") || strings.EqualFold(input, "quit") {
			fmt.Println("Goodbye.")
			return nil
		}

		history = append(history, llm.Message{Role: "user", Content: input})

		spin := startSpinner("thinking")
		var stopOnce sync.Once

		turn := history
		if retriever != nil {
			contextText, retErr := retriever.Retrieve(ctx, history)
			if retErr != nil {
				fmt.Fprintln(os.Stderr, "retrieval error: ", retErr)
			} else if contextText != "" {
				// build a turn with the inline context
				turn = withInlineContext(history, contextText)
			}
		}
		
		reply, err := client.ChatStream(ctx, turn, func(s string) {
			stopOnce.Do(spin.Stop)
			fmt.Print(s)
		})

		stopOnce.Do(spin.Stop)
		fmt.Println()

		if err != nil {
			fmt.Fprintln(os.Stderr, "error: ", err)
			// Roll back the user message so a retry doesn't
			// double-post it and so the failed turn doesn't pollute
			// future context.
			history = history[:len(history)-1]
			continue
		}

		history = append(history, reply)
	}
}

func withInlineContext(history []llm.Message, contextText string) []llm.Message {

	// If there is no conversation or no retrieved context, 
	// nothing needs to be changed.
	if len(history) == 0 || contextText == "" {
		return history
	}
	last := history[len(history) -1]
	if last.Role != "user" {
		return history
	}

	out := make([]llm.Message, len(history))
	copy(out, history)
	out[len(out) - 1] = llm.Message{
		Role: "user",
		Content: contextText + "\n\n--- Question ---\n\n" + last.Content,
	}

	return out
}

type spinner struct {
	stop chan struct{} // Sends a signal to tell the spinner to stop.
	done chan struct{} // Signals that the spinner goroutine has completely finished.
	once sync.Once     // Ensures the spinner is stopped only once.
}

// startSpinner starts the spinner
func startSpinner(label string) *spinner {
	s := &spinner{stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(s.done) // this is used to close the Done channel 
		// frames for spinner
		frames := []string{"|", "/", "-", "\\"}
		t := time.NewTicker(80 * time.Millisecond)
		defer t.Stop()
		i := 0
		for {
			select {
			case <-s.stop:
				fmt.Print("\r\033[K")
				return
			case <-t.C:
				fmt.Printf("\r%s %s", frames[i%len(frames)], label)
				i++
			}
		}
	}()
	return s
}

// Stop stops the spinner.
func (s *spinner) Stop() {
	s.once.Do(func() { close(s.stop) })
	<-s.done
}


func seedHistory(path string) ([]llm.Message, error) {
	if path == "" {
		return nil, nil
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read system prompt: %w", err)
	}

	content := strings.TrimSpace(string(data))
	if content == "" {
		return nil, nil
	}

	return []llm.Message{{Role: "system", Content: content}}, nil
}