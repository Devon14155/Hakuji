package cli

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/cline/cli/pkg/memory"
	"github.com/spf13/cobra"
)

func NewMemoryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "memory",
		Short: "Manage agent memory",
		Long:  `Provides tools for inspecting and managing the agent's memory.`,
	}

	cmd.AddCommand(newMemoryListCommand())

	return cmd
}

func newMemoryListCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List memory episodes",
		Long:  `Displays a list of the agent's most recent memory episodes.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			episodes, err := memory.ListEpisodes()
			if err != nil {
				return fmt.Errorf("failed to list episodes: %w", err)
			}

			if len(episodes) == 0 {
				fmt.Println("No memory episodes found.")
				return nil
			}

			// Define styles
			titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63"))
			timestampStyle := lipgloss.NewStyle().Faint(true)
			promptStyle := lipgloss.NewStyle()
			outcomeStyle := lipgloss.NewStyle().Bold(true)
			learningsStyle := lipgloss.NewStyle().Italic(true)

			fmt.Println(titleStyle.Render("Agent Memory"))
			fmt.Println()

			for _, episode := range episodes {
				// Timestamp and ID
				fmt.Println(timestampStyle.Render(fmt.Sprintf("ID: %d | %s", episode.ID, episode.Timestamp.Format(time.RFC1123))))

				// Prompt
				fmt.Println(promptStyle.Render("Prompt: " + episode.Prompt))

				// Outcome
				outcomeStr := "Outcome: "
				if episode.Outcome == "SUCCESS" {
					outcomeStr += lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Render(episode.Outcome)
				} else {
					outcomeStr += lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render(episode.Outcome)
				}
				fmt.Println(outcomeStyle.Render(outcomeStr))

				// Learnings
				if episode.Learnings != "" {
					fmt.Println(learningsStyle.Render("Learnings: " + episode.Learnings))
				}

				fmt.Println() // Spacer
			}

			return nil
		},
	}
	return cmd
}
