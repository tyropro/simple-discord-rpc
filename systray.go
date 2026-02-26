package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/getlantern/systray"
	"github.com/getlantern/systray/example/icon"
)

func onReady() {
	systray.SetTitle("Simple Discord RPC")
	systray.SetTooltip("Simple Discord RPC")
	systray.SetIcon(icon.Data)

	mActivityModifyHeader := systray.AddMenuItem("Modify values...", "Modify values...")
	// mActivityModifyHeader.Disable()

	mActivityTypeModify := mActivityModifyHeader.AddSubMenuItem("Type", "Type")
	mActivityNameModify := mActivityModifyHeader.AddSubMenuItem("Name", "Name")
	mActivityStatusDisplayTypeModify := mActivityModifyHeader.AddSubMenuItem("Display", "Display")
	mActivityDetailsModify := mActivityModifyHeader.AddSubMenuItem("Details", "Details")
	mActivityStateModify := mActivityModifyHeader.AddSubMenuItem("State", "State")
	mActivityAssetsLargeImageModify := mActivityModifyHeader.AddSubMenuItem("Large Image URL", "Large Image URL")

	systray.AddSeparator()

	mRefreshTimestamps := systray.AddMenuItem("Refresh Timestamps", "Refresh Timestamps")
	mToggleTimestampsEnabled := systray.AddMenuItem("Disable Timestamps", "Disable Timestamps")

	systray.AddSeparator()

	mSaveConfig := systray.AddMenuItem("Save Config", "Save current config to file")
	mReloadConfig := systray.AddMenuItem("Reload Config", "Reload current config from file")
	mLoadDefaultConfig := systray.AddMenuItem("Load Default Config", "Load default config from file")

	systray.AddSeparator()

	mReconnectRPC := systray.AddMenuItem("Reconnect RPC", "Reconnect RPC client to discord")
	mDisconnectRPC := systray.AddMenuItem("Disconnect RPC", "Disconnect RPC socket connection from discord")

	systray.AddSeparator()

	mQuit := systray.AddMenuItem("Quit", "Quit the app")

	for {
		select {
		case <-mActivityTypeModify.ClickedCh:
			if val, ok := promptInput("Enter a value for Activity Type (int) [not 1 is broken]:", "Activity Type", strconv.Itoa(activityOptions.Type)); ok {
				int_val, err := strconv.Atoi(strings.TrimSpace(string(val)))
				if err != nil {
					int_val = 2
				}

				if int_val != 1 {
					activityOptions.Type = int_val
					_ = setActivity()
				}
			}

		case <-mActivityNameModify.ClickedCh:
			if val, ok := promptInput("Enter a value for Activity Name (string):", "Activity Type", activityOptions.Name); ok {
				activityOptions.Name = val
				_ = setActivity()
			}

		case <-mActivityStatusDisplayTypeModify.ClickedCh:
			if val, ok := promptInput("Enter a value for Status Activity Type (int) [0 for Name, 1 for State, 2 for Details]:", "Activity Type", strconv.Itoa(int(activityOptions.StatusDisplayType))); ok {
				int_val, err := strconv.Atoi(strings.TrimSpace(string(val)))
				if err != nil {
					int_val = 0
				}

				var display_type_val StatusDisplayTypes

				switch int_val {
				case 0:
					display_type_val = StatusDisplayName
				case 1:
					display_type_val = StatusDisplayState
				case 2:
					display_type_val = StatusDisplayDetails
				default:
					display_type_val = StatusDisplayName

				}

				activityOptions.StatusDisplayType = display_type_val
				_ = setActivity()

			}

		case <-mActivityDetailsModify.ClickedCh:
			if val, ok := promptInput("Enter a value for Activity Details (string):", "Activity Type", activityOptions.Details); ok {
				activityOptions.Details = val
				_ = setActivity()
			}

		case <-mActivityStateModify.ClickedCh:
			if val, ok := promptInput("Enter a value for Activity State (string):", "Activity Type", activityOptions.State); ok {
				activityOptions.State = val
				_ = setActivity()
			}

		case <-mActivityAssetsLargeImageModify.ClickedCh:
			if val, ok := promptInput("Enter a value for Large Image URL (string):", "Activity Type", activityOptions.LargeImageURL); ok {
				activityOptions.LargeImageURL = val
				_ = setActivity()
			}

		case <-mRefreshTimestamps.ClickedCh:
			getTimestamps()
			_ = setActivity()

		case <-mToggleTimestampsEnabled.ClickedCh:
			activityOptions.TimestampsEnabled = !activityOptions.TimestampsEnabled

			if activityOptions.TimestampsEnabled {
				mToggleTimestampsEnabled.SetTitle("Disable Timestamps")
				mToggleTimestampsEnabled.SetTooltip("Disable Timestamps")
			} else {
				mToggleTimestampsEnabled.SetTitle("Enable Timestamps")
				mToggleTimestampsEnabled.SetTooltip("Enable Timestamps")
			}

			_ = setActivity()

		case <-mSaveConfig.ClickedCh:
			content, err := json.Marshal(&activityOptions)
			if err == nil {
				os.WriteFile("./config.json", content, 0644)
			}

		case <-mReloadConfig.ClickedCh:
			content, err := os.ReadFile("./config.json")
			if err == nil {
				_ = json.Unmarshal(content, &activityOptions)
			}
			_ = setActivity()

		case <-mLoadDefaultConfig.ClickedCh:
			activityOptions = defaultActivityOptions()
			_ = setActivity()

		case <-mReconnectRPC.ClickedCh:
			connectRPC()
			_ = setActivity()

		case <-mDisconnectRPC.ClickedCh:
			client.Socket.Close()

		case <-mQuit.ClickedCh:
			systray.Quit()
		}
	}
}

func onExit() {}

// just loads up powershell with a inputbox
func promptInput(prompt, title, defaultValue string) (string, bool) {
	script := fmt.Sprintf(`
        Add-Type -AssemblyName Microsoft.VisualBasic
        $result = [Microsoft.VisualBasic.Interaction]::InputBox('%s', '%s', '%s')
        Write-Output $result
    `, prompt, title, defaultValue)

	out, err := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", script).Output()
	if err != nil {
		return "", false
	}

	val := strings.TrimSpace(string(out))
	if val == "" {
		return "", false // user cancelled or left blank
	}
	return val, true
}
