package main

import (
	"context"
	"fmt"
	"log"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/warrenb95/ai-dm-assistant/tools"
)

func main() {
	client := anthropic.NewClient()
	ctx := context.Background()

	toolParams := []anthropic.ToolUnionParam{
		{
			OfTool: &anthropic.ToolParam{
				Name:        "dice-roller",
				Description: anthropic.String("Roll a dice of different values. Can roll the deice multiple times"),
				InputSchema: anthropic.ToolInputSchemaParam{
					Properties: map[string]any{
						"dice_value": map[string]any{
							"type":        "integer",
							"description": "the max value of the dice for example a standard dice has a dice_value of 6",
						},
						"roll_count": map[string]any{
							"type":        "integer",
							"description": "how many times the dice is rolled",
						},
					},
					Required: []string{"dice_value"},
				},
				InputExamples: []map[string]any{
					{
						"dice_value": 12,
						"roll_count": 2,
					},
					{
						"dice_value": 6,
					},
				},
			},
		},
	}

	toolChoice := anthropic.ToolChoiceUnionParam{
		OfAuto: &anthropic.ToolChoiceAutoParam{DisableParallelToolUse: anthropic.Bool(true)},
	}

	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock("Roll me a d20 3 times")),
	}

	callClaude := func(messages []anthropic.MessageParam) {
		response, err := client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:      anthropic.ModelClaudeHaiku4_5,
			MaxTokens:  1000,
			Messages:   messages,
			ToolChoice: toolChoice,
			Tools:      toolParams,
		})
		if err != nil {
			log.Fatal(err)
		}

		for _, block := range response.Content {
			if textBlock, ok := block.AsAny().(anthropic.TextBlock); ok {
				fmt.Println(textBlock.Text)
			}
		}

		// When Claude calls a tool, the response has stop_reason "tool_use"
		// and the content array contains a tool_use block alongside any text.
		fmt.Printf("stop_reason: %s\n", response.StopReason)

		// Find the tool_use block. A response may contain text blocks before the
		// tool_use block, so scan the content array rather than assuming position.
		var toolUse anthropic.ContentBlockUnion
		for _, block := range response.Content {
			if block.Type == "tool_use" {
				toolUse = block
				break
			}
		}
		fmt.Printf("Tool: %s\n", toolUse.Name)
		fmt.Printf("Input: %s\n", string(toolUse.Input))

		// Execute the tool. In a real system this would call your calendar API.
		// Here the result is hardcoded to keep the example self-contained.
		// result := `{"total": 25, "rolls":[12,4,9]}`
		dr := tools.DiceRoller{}
		result := dr.Execute()

		// Send the result back. The tool_result block goes in a user message and
		// its tool_use_id must match the id from the tool_use block above. The
		// assistant's previous response is included so Claude has the full history.
		var assistantContent []anthropic.ContentBlockParamUnion
		for _, block := range response.Content {
			assistantContent = append(assistantContent, block.ToParam())
		}

		messages = append(messages, anthropic.NewAssistantMessage(assistantContent...))
		messages = append(messages, anthropic.NewUserMessage(anthropic.NewToolResultBlock(toolUse.ID, result, false)))

		followup, err := client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:      anthropic.ModelClaudeOpus4_8,
			MaxTokens:  1024,
			Tools:      toolParams,
			ToolChoice: toolChoice,
			Messages:   messages,
		})
		if err != nil {
			log.Fatal(err)
		}

		// With the tool result in hand, Claude produces a final natural-language
		// answer and stop_reason becomes "end_turn".
		fmt.Printf("stop_reason: %s\n", followup.StopReason)
		for _, block := range followup.Content {
			if block.Type == "text" {
				fmt.Println(block.Text)
			}
		}
	}

	callClaude(messages)
	messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock("can you roll again")))
	callClaude(messages)
	messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock("what's the total now?")))
	callClaude(messages)
}
