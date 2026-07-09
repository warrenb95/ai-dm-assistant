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

	dr := tools.DiceRoller{}
	toolRunner := tools.NewRunner(dr)

	toolChoice := anthropic.ToolChoiceUnionParam{
		OfAuto: &anthropic.ToolChoiceAutoParam{DisableParallelToolUse: anthropic.Bool(true)},
	}

	callClaude := func(messages []anthropic.MessageParam) {
		response, err := client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:      anthropic.ModelClaudeHaiku4_5,
			MaxTokens:  1024,
			Messages:   messages,
			ToolChoice: toolChoice,
			Tools:      toolParams,
		})
		if err != nil {
			log.Fatal(err)
		}

		for response.StopReason == "tool_use" {
			var toolUse anthropic.ContentBlockUnion
			for _, block := range response.Content {
				if block.Type == "tool_use" {
					toolUse = block
					break
				}
			}

			result, _ := toolRunner.RunTool(toolUse.Name)

			var assistantContent []anthropic.ContentBlockParamUnion
			for _, block := range response.Content {
				assistantContent = append(assistantContent, block.ToParam())
			}
			messages = append(messages, anthropic.NewAssistantMessage(assistantContent...))
			messages = append(messages, anthropic.NewUserMessage(
				anthropic.NewToolResultBlock(toolUse.ID, result, false),
			))

			response, err = client.Messages.New(ctx, anthropic.MessageNewParams{
				Model:      anthropic.BetaManagedAgentsModelClaudeHaiku4_5,
				MaxTokens:  1024,
				Tools:      toolParams,
				ToolChoice: toolChoice,
				Messages:   messages,
			})
			if err != nil {
				log.Fatal(err)
			}
		}

		for _, block := range response.Content {
			if textBlock, ok := block.AsAny().(anthropic.TextBlock); ok {
				fmt.Println(textBlock.Text)
			}
		}
	}

	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock("Roll me a d20 3 times")),
	}
	callClaude(messages)
	messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock("can you roll again")))
	callClaude(messages)
	messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock("what's the total now?")))
	callClaude(messages)
}
