package scan

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type Input struct {
	Prompt string
	accept []func(string) bool
	Answer string
}

func (i *Input) forAll(a string) bool {
	for _, f := range i.accept {
		if !f(a) {
			return false
		}
	}
	return true
}

func (i *Input) AndCondition(f func(a string) bool) *Input {
	i.accept = append(i.accept, f)
	return i
}

func NewInputNonEmpty(prompt string) *Input {
	accept := func(a string) bool {
		return len(a) > 0
	}
	return &Input{
		Prompt: prompt, accept: []func(string) bool{accept},
	}
}

func NewInput(prompt string) *Input {
	return &Input{Prompt: prompt}
}

func StdIn(input *Input, inputs ...*Input) error {
	readStdIn := func(in *Input) error {
		fmt.Print(fmt.Sprintf("%v: ", in.Prompt))

		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		if err := scanner.Err(); err != nil {
			if !errors.Is(err, io.EOF) {
				return fmt.Errorf("scan: failed reading [%s]: %w", in.Prompt, err)
			}
			return nil
		}

		in.Answer = strings.TrimSpace(scanner.Text())
		return nil
	}

	for _, inp := range append([]*Input{input}, inputs...) {
		for !inp.forAll(inp.Answer) {
			if err := readStdIn(inp); err != nil {
				return err
			}
		}
	}
	return nil
}
