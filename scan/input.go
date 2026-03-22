package scan

import "fmt"

type Input struct {
	Prompt string
	Accept func(string) bool
	Answer string
}

func NewInputNonEmpty(prompt string) *Input {
	return &Input{
		Prompt: prompt, Accept: func(a string) bool {
			return len(a) > 0
		},
	}
}

func NewInput(prompt string) *Input {
	return &Input{
		Prompt: prompt, Accept: func(a string) bool {
			return true
		},
	}
}

func StdIn(input *Input, inputs ...*Input) error {
	readStdIn := func(in *Input) error {
		fmt.Print(fmt.Sprintf("%v: ", in.Prompt))
		_, err := fmt.Scanln(&in.Answer)
		if err != nil {
			if err.Error() == "unexpected newline" {
				return nil
			}
			return fmt.Errorf("scan: failed reading [%s]: %w", in.Prompt, err)
		}
		return nil
	}

	for _, inp := range append([]*Input{input}, inputs...) {
		for !inp.Accept(inp.Answer) {
			if err := readStdIn(inp); err != nil {
				return err
			}
		}
	}
	return nil
}
