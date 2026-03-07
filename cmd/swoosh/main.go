package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/govind/swoosh/internal/aws"
	"github.com/govind/swoosh/internal/tui"
)

func main() {
	profiles, err := aws.LoadProfiles()
	if err != nil {
		fmt.Printf("Error loading profiles: %v\n", err)
		os.Exit(1)
	}

	if len(profiles) == 0 {
		fmt.Println("No AWS profiles found in ~/.aws/credentials or ~/.aws/config")
		os.Exit(0)
	}

	m := tui.NewModel(profiles)
	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}

	if finalModel.(tui.Model).Selected != nil {
		selected := finalModel.(tui.Model).Selected
		fmt.Printf("Selected profile: %s\n", selected.Name)

		var sessionCreds *aws.SessionCredentials
		if selected.MFASerial != "" {
			fmt.Printf("MFA required for profile %s with serial %s\n", selected.Name, selected.MFASerial)
			fmt.Print("Enter MFA code: ")
			var code string
			fmt.Scanln(&code)

			var err error
			sessionCreds, err = aws.GetSessionToken(selected.Name, selected.MFASerial, code)
			if err != nil {
				fmt.Printf("Failed to get session token: %v\n", err)
				os.Exit(1)
			}
		}

		if err := aws.SpawnShellWithProfile(selected, sessionCreds); err != nil {
			fmt.Printf("Failed to spawn shell: %v\n", err)
			os.Exit(1)
		}
	}
}
