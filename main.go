package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os/exec"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/warrenb95/ai-dm-assistant/tools"
)

func diceRollerTool() anthropic.ToolUnionParam {
	return anthropic.ToolUnionParam{
		OfTool: &anthropic.ToolParam{
			Name:        "dice-roller",
			Description: anthropic.String("Roll a dice of different values. Can roll the dice multiple times"),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: map[string]any{
					"dice_value": map[string]any{
						"type":        "integer",
						"description": "the max value of the dice; a standard dice has a dice_value of 6",
					},
					"roll_count": map[string]any{
						"type":        "integer",
						"description": "how many times the dice is rolled",
					},
				},
				Required: []string{"dice_value"},
			},
			InputExamples: []map[string]any{
				{"dice_value": 12, "roll_count": 2},
				{"dice_value": 6},
			},
		},
	}
}

func mcpToolsToAnthropicTools(mcpTools []*mcp.Tool) []anthropic.ToolUnionParam {
	claudeTools := make([]anthropic.ToolUnionParam, 0, len(mcpTools))
	for _, t := range mcpTools {
		schemaBytes, _ := json.Marshal(t.InputSchema)
		var inputSchema anthropic.ToolInputSchemaParam
		if err := json.Unmarshal(schemaBytes, &inputSchema); err != nil {
			log.Fatalf("schema conversion failed for tool %s: %v", t.Name, err)
		}
		claudeTools = append(claudeTools, anthropic.ToolUnionParam{
			OfTool: &anthropic.ToolParam{
				Name:        t.Name,
				Description: anthropic.String(t.Description),
				InputSchema: inputSchema,
			},
		})
	}
	return claudeTools
}

// runToolLoop drives a multi-turn Claude conversation, handling tool calls until the model returns a text response.
func runToolLoop(ctx context.Context, client anthropic.Client, messages []anthropic.MessageParam, toolParams []anthropic.ToolUnionParam, runner *tools.Runner, toolChoice anthropic.ToolChoiceUnionParam) {
	resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:      anthropic.ModelClaudeHaiku4_5,
		MaxTokens:  1024,
		Messages:   messages,
		ToolChoice: toolChoice,
		Tools:      toolParams,
	})
	if err != nil {
		log.Fatal(err)
	}

	for resp.StopReason == "tool_use" {
		var toolUse anthropic.ContentBlockUnion
		for _, block := range resp.Content {
			if block.Type == "tool_use" {
				toolUse = block
				break
			}
		}

		result, _ := runner.RunTool(toolUse.Name)

		var assistantContent []anthropic.ContentBlockParamUnion
		for _, block := range resp.Content {
			assistantContent = append(assistantContent, block.ToParam())
		}
		messages = append(messages, anthropic.NewAssistantMessage(assistantContent...))
		messages = append(messages, anthropic.NewUserMessage(
			anthropic.NewToolResultBlock(toolUse.ID, result, false),
		))

		resp, err = client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:      anthropic.ModelClaudeHaiku4_5,
			MaxTokens:  1024,
			Tools:      toolParams,
			ToolChoice: toolChoice,
			Messages:   messages,
		})
		if err != nil {
			log.Fatal(err)
		}
	}

	for _, block := range resp.Content {
		if textBlock, ok := block.AsAny().(anthropic.TextBlock); ok {
			fmt.Println(textBlock.Text)
		}
	}
}

func toolExample(ctx context.Context, client anthropic.Client) {
	toolParams := []anthropic.ToolUnionParam{diceRollerTool()}
	runner := tools.NewRunner(tools.DiceRoller{})
	toolChoice := anthropic.ToolChoiceUnionParam{
		OfAuto: &anthropic.ToolChoiceAutoParam{DisableParallelToolUse: anthropic.Bool(true)},
	}

	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock("Roll me a d20 3 times")),
	}
	runToolLoop(ctx, client, messages, toolParams, runner, toolChoice)

	messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock("can you roll again")))
	runToolLoop(ctx, client, messages, toolParams, runner, toolChoice)

	messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock("what's the total now?")))
	runToolLoop(ctx, client, messages, toolParams, runner, toolChoice)
}

func mcpExample(ctx context.Context, claudeClient anthropic.Client) {
	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "dm-assistant-client", Version: "v1.0.0"}, nil)

	session, err := mcpClient.Connect(ctx, &mcp.CommandTransport{Command: exec.Command("./build/mcpserver")}, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	toolsResp, err := session.ListTools(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	claudeTools := mcpToolsToAnthropicTools(toolsResp.Tools)

	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock("get me a monster and then roll the dice")),
	}

	for {
		resp, err := claudeClient.Messages.New(ctx, anthropic.MessageNewParams{
			Model:     anthropic.ModelClaudeHaiku4_5,
			MaxTokens: 1024,
			Messages:  messages,
			Tools:     claudeTools,
		})
		if err != nil {
			log.Fatal(err)
		}

		messages = append(messages, resp.ToParam())

		var toolResults []anthropic.ContentBlockParamUnion
		for _, block := range resp.Content {
			switch b := block.AsAny().(type) {
			case anthropic.TextBlock:
				log.Println("[assistant]:", b.Text)

			case anthropic.ToolUseBlock:
				inputJSON, _ := json.Marshal(b.Input)
				var args map[string]any
				_ = json.Unmarshal(inputJSON, &args)

				result, callErr := session.CallTool(ctx, &mcp.CallToolParams{
					Name:      b.Name,
					Arguments: args,
				})

				resultText := "tool call failed"
				isError := true
				if callErr == nil && len(result.Content) > 0 {
					if tc, ok := result.Content[0].(*mcp.TextContent); ok {
						resultText = tc.Text
						isError = result.IsError
					}
				}

				toolResults = append(toolResults, anthropic.NewToolResultBlock(b.ID, resultText, isError))
			}
		}

		if len(toolResults) == 0 {
			break
		}
		messages = append(messages, anthropic.NewUserMessage(toolResults...))
	}
}

func main() {
	client := anthropic.NewClient()
	ctx := context.Background()

	// toolExample(ctx, client)
	mcpExample(ctx, client)
}
