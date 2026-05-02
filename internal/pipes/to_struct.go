package pipes

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type State struct {
	Id         string `json:"id"`
	Properties struct {
		Name string `json:"name"`
	} `json:"properties"`
}

const defaultBufferSizeBytes = 1024 * 256 // 256kB

func ToStruct(readable io.Reader) ([]State, error) {
	reader := bufio.NewReader(readable)
	buf := make([]byte, defaultBufferSizeBytes)

	var depth int
	var arrayStarted bool
	var object strings.Builder

	states := []State{}

	for {
		bytesRead, err := io.ReadFull(reader, buf)

		if bytesRead == 0 && err != nil {
			if err == io.EOF {
				return states, nil
			}

			return states, fmt.Errorf("unable to read file: %s", err)
		}

		stringified := string(buf)

		for _, char := range strings.Split(stringified, "") {
			if !arrayStarted {
				if char != "[" {
					continue
				}
				arrayStarted = true
			}

			isNewRegisterStarting := char != "{" && object.Len() == 0
			if isNewRegisterStarting {
				continue
			}

			object.WriteString(char)

			if char == "{" {
				depth++
			}

			if char == "}" {
				depth--

				if depth == 0 {
					state, err := deserialize(object.String())
					if err != nil {
						return states, err
					}

					states = append(states, state)
					object.Reset()
				}
			}
		}
	}
}

func deserialize(object string) (State, error) {
	var state State

	err := json.NewDecoder(strings.NewReader(object)).Decode(&state)
	if err != nil {
		return state, fmt.Errorf("unable to deserialize json: %s", err)
	}

	return state, nil
}
