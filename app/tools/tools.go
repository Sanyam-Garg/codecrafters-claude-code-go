package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/shared"
)

var ReadTool = openai.ChatCompletionToolUnionParam{
	OfFunction: &openai.ChatCompletionFunctionToolParam{
		Function: shared.FunctionDefinitionParam{
			Name:        "read_file",
			Description: openai.String("Read the contents of a file"),
			Parameters: openai.FunctionParameters{
				"type": "object",
				"properties": map[string]any{
					"file_path": map[string]any{
						"type":        "string",
						"description": "The path to the file to read",
					},
				},
				"required": []string{"file_path"},
			},
		},
	},
}

func ExecuteReadTool(toolCall openai.ChatCompletionMessageToolCallUnion) (openai.ChatCompletionMessageParamUnion, error) {
	parsedArgs, err := parseToolArgs(toolCall)
	if err != nil {
		return openai.ChatCompletionMessageParamUnion{}, err
	}
	content, err := os.ReadFile(parsedArgs["file_path"])
	if err != nil {
		return openai.ChatCompletionMessageParamUnion{
			OfTool: &openai.ChatCompletionToolMessageParam{
				Role:       "tool",
				ToolCallID: toolCall.ID,
				Content: openai.ChatCompletionToolMessageParamContentUnion{
					OfString: openai.String(fmt.Sprintf("error reading file: %v", err)),
				},
			},
		}, nil
	}
	return openai.ChatCompletionMessageParamUnion{
		OfTool: &openai.ChatCompletionToolMessageParam{
			Role:       "tool",
			ToolCallID: toolCall.ID,
			Content: openai.ChatCompletionToolMessageParamContentUnion{
				OfString: openai.String(string(content)),
			},
		},
	}, nil
}

var WriteTool = openai.ChatCompletionToolUnionParam{
	OfFunction: &openai.ChatCompletionFunctionToolParam{
		Function: shared.FunctionDefinitionParam{
			Name:        "write_file",
			Description: openai.String("Write content to a file"),
			Parameters: openai.FunctionParameters{
				"type": "object",
				"properties": map[string]any{
					"file_path": map[string]any{
						"type":        "string",
						"description": "The path to the file to write to",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "The content to write to the file",
					},
				},
				"required": []string{"file_path", "content"},
			},
		},
	},
}

func ExecuteWriteTool(toolCall openai.ChatCompletionMessageToolCallUnion) (openai.ChatCompletionMessageParamUnion, error) {
	parsedArgs, err := parseToolArgs(toolCall)
	if err != nil {
		return openai.ChatCompletionMessageParamUnion{}, err
	}
	err = os.WriteFile(parsedArgs["file_path"], []byte(parsedArgs["content"]), 0644)
	if err != nil {
		return openai.ChatCompletionMessageParamUnion{
			OfTool: &openai.ChatCompletionToolMessageParam{
				Role:       "tool",
				ToolCallID: toolCall.ID,
				Content: openai.ChatCompletionToolMessageParamContentUnion{
					OfString: openai.String(fmt.Sprintf("error writing to file: %v", err)),
				},
			},
		}, nil
	}
	return openai.ChatCompletionMessageParamUnion{
		OfTool: &openai.ChatCompletionToolMessageParam{
			Role:       "tool",
			ToolCallID: toolCall.ID,
			Content: openai.ChatCompletionToolMessageParamContentUnion{
				OfString: openai.String("Successfully wrote to file"),
			},
		},
	}, nil
}

var BashTool = openai.ChatCompletionToolUnionParam{
	OfFunction: &openai.ChatCompletionFunctionToolParam{
		Function: shared.FunctionDefinitionParam{
			Name:        "bash",
			Description: openai.String("Run a bash command"),
			Parameters: openai.FunctionParameters{
				"type": "object",
				"properties": map[string]any{
					"command": map[string]any{
						"type":        "string",
						"description": "The command to run",
					},
				},
				"required": []string{"command"},
			},
		},
	},
}

func ExecuteBashTool(toolCall openai.ChatCompletionMessageToolCallUnion) (openai.ChatCompletionMessageParamUnion, error) {
	parsedArgs, err := parseToolArgs(toolCall)
	if err != nil {
		return openai.ChatCompletionMessageParamUnion{}, err
	}

	cmd := exec.Command("sh", "-c", parsedArgs["command"])
	output, err := cmd.CombinedOutput()

	if err != nil {
		return openai.ChatCompletionMessageParamUnion{
			OfTool: &openai.ChatCompletionToolMessageParam{
				Role:       "tool",
				ToolCallID: toolCall.ID,
				Content: openai.ChatCompletionToolMessageParamContentUnion{
					OfString: openai.String(fmt.Sprintf("error executing command: %v", err)),
				},
			},
		}, nil
	}

	return openai.ChatCompletionMessageParamUnion{
		OfTool: &openai.ChatCompletionToolMessageParam{
			Role:       "tool",
			ToolCallID: toolCall.ID,
			Content: openai.ChatCompletionToolMessageParamContentUnion{
				OfString: openai.String(string(output)),
			},
		},
	}, nil
}

func parseToolArgs(toolCall openai.ChatCompletionMessageToolCallUnion) (map[string]string, error) {
	var parsedArgs map[string]string
	err := json.Unmarshal([]byte(toolCall.Function.Arguments), &parsedArgs)
	if err != nil {
		return nil, err
	}
	return parsedArgs, nil
}
