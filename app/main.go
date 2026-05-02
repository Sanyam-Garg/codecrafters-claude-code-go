package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/codecrafters-io/claude-code-starter-go/app/tools"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func main() {
	var prompt string
	flag.StringVar(&prompt, "p", "", "Prompt to send to LLM")
	flag.Parse()

	if prompt == "" {
		panic("Prompt must not be empty")
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	baseUrl := os.Getenv("OPENROUTER_BASE_URL")
	if baseUrl == "" {
		baseUrl = "https://openrouter.ai/api/v1"
	}

	if apiKey == "" {
		panic("Env variable OPENROUTER_API_KEY not found")
	}

	client := openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseUrl))
	messages := []openai.ChatCompletionMessageParamUnion{
		{
			OfUser: &openai.ChatCompletionUserMessageParam{
				Content: openai.ChatCompletionUserMessageParamContentUnion{
					OfString: openai.String(prompt),
				},
			},
		},
	}

	for {
		resp, err := client.Chat.Completions.New(context.Background(),
			openai.ChatCompletionNewParams{
				Model:    "anthropic/claude-haiku-4.5",
				Messages: messages,
				Tools: []openai.ChatCompletionToolUnionParam{
					tools.ReadTool,
					tools.WriteTool,
					tools.BashTool,
				},
			},
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error while making a call to the llm: %v\n", err)
			os.Exit(1)
		}
		if len(resp.Choices) == 0 {
			panic("No choices in response")
		}

		latestResponse := resp.Choices[len(resp.Choices)-1].Message
		messages = append(messages, latestResponse.ToParam())

		if latestResponse.ToolCalls == nil {
			// If no tool call, then output the response and break
			fmt.Fprintln(os.Stdout, latestResponse.Content)
			break
		} else {
			// If there are tool calls, execute them and append the response to the messages
			for _, toolCall := range latestResponse.ToolCalls {
				if toolCall.Type == "function" {
					functionName := toolCall.Function.Name
					if functionName == tools.ReadTool.GetFunction().Name {
						toolMessage, err := tools.ExecuteReadTool(toolCall)
						if err != nil {
							fmt.Fprintf(os.Stderr, "error while reading file: %v\n", err)
							os.Exit(1)
						}
						messages = append(messages, toolMessage)
					} else if functionName == tools.WriteTool.GetFunction().Name {
						toolMessage, err := tools.ExecuteWriteTool(toolCall)
						if err != nil {
							fmt.Fprintf(os.Stderr, "error while writing file: %v\n", err)
							os.Exit(1)
						}
						messages = append(messages, toolMessage)
					} else if functionName == tools.BashTool.GetFunction().Name {
						toolMessage, err := tools.ExecuteBashTool(toolCall)
						if err != nil {
							fmt.Fprintf(os.Stderr, "error while executing bash command: %v\n", err)
							os.Exit(1)
						}
						messages = append(messages, toolMessage)
					}
				}
			}
		}
	}

	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")
}
