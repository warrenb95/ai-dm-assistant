package mcpserver

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/warrenb95/ai-dm-assistant/tools"
)

type DiceRollInput struct {
	DiceValue int `json:"dice_value" jsonschema:"The max value of the dice for example a standard dice has a dice_value of 6"`
	RollCount int `json:"roll_count" jsonschema:"How many times the dice is rolled"`
}

type DiceRollResponse struct {
	Total int   `json:"total"`
	Rolls []int `json:"rolls"`
}

func getDiceRoll(_ context.Context, _ *mcp.CallToolRequest, _ DiceRollInput) (
	*mcp.CallToolResult, any, error,
) {
	dr := &tools.DiceRoller{}
	result := dr.Execute()

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: result,
			},
		},
	}, nil, nil
}

func getMonster(_ context.Context, _ *mcp.CallToolRequest, _ DiceRollInput) (
	*mcp.CallToolResult, any, error,
) {
	mTool := new(tools.Monsters)
	result := mTool.Execute()

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: result,
			},
		},
	}, nil, nil
}

func RunServer(ctx context.Context) error {
	// Create MCP server
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "dnd-assistant",
		Version: "1.0.0",
	}, nil)

	// Add get_forecast tool
	mcp.AddTool(server, &mcp.Tool{
		Name:        "dice-roller",
		Description: "Roll the dice",
	}, getDiceRoll)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "monsters",
		Description: "Monsters",
	}, getMonster)

	// Run server on stdio transport
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}

	return nil
}
