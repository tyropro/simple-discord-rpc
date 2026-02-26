package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/getlantern/systray"
	discordrpc "github.com/rikkuness/discord-rpc"
)

type StatusDisplayTypes int

const (
	StatusDisplayName    StatusDisplayTypes = 0
	StatusDisplayState   StatusDisplayTypes = 1
	StatusDisplayDetails StatusDisplayTypes = 2
)

type ActivityOptions struct {
	Type              int                `json:"type"`
	Name              string             `json:"name"`
	StatusDisplayType StatusDisplayTypes `json:"status_display_type"`
	Details           string             `json:"details"`
	State             string             `json:"state"`
	LargeImageURL     string             `json:"large_image_url"`
	TimestampsEnabled bool               `json:"timestamps_enabled"`
}

var (
	client *discordrpc.Client

	// activityType             int    = 2
	// activityName             string = "chaos.mp3"
	// activityDetails          string = "▬▬ι═════ﺤ"
	// activityState            string = "🬂 🬂🬂🬂🬂 🬂🬂🬂"
	// activityAssetsLargeImage string = "https://f004.backblazeb2.com/file/tyropro-studio/f85f9239daca2cd6af39c82640f292ac.jpg"
	activityTimestampStart discordrpc.Epoch
	activityTimestampEnd   discordrpc.Epoch

	// timestampsEnabled bool = true

	// activityOptions = ActivityOptions{
	// 	Type:              2,
	// 	Name:              "chaos.mp3",
	// 	Details:           "▬▬ι═════ﺤ",
	// 	State:             "🬂 🬂🬂🬂🬂 🬂🬂🬂",
	// 	LargeImageURL:     "https://f004.backblazeb2.com/file/tyropro-studio/f85f9239daca2cd6af39c82640f292ac.jpg",
	// 	TimestampsEnabled: true,
	// }
	activityOptions ActivityOptions
)

func defaultActivityOptions() ActivityOptions {
	return ActivityOptions{
		Type:              2,
		Name:              "chaos.mp3",
		StatusDisplayType: 0,
		Details:           "▬▬ι═════ﺤ",
		State:             "🬂 🬂🬂🬂🬂 🬂🬂🬂",
		LargeImageURL:     "https://f004.backblazeb2.com/file/tyropro-studio/f85f9239daca2cd6af39c82640f292ac.jpg",
		TimestampsEnabled: true,
	}
}

func main() {
	content, err := os.ReadFile("./config.json")
	if err != nil {
		activityOptions = defaultActivityOptions()
	}

	err = json.Unmarshal(content, &activityOptions)
	if err != nil {
		activityOptions = defaultActivityOptions()
	}

	for {
		// var err error
		err = connectRPC()

		if err == nil {
			break

		}

		time.Sleep(time.Second * 30)
	}

	getTimestamps()
	_ = setActivity()

	systray.Run(onReady, onExit)
}

func connectRPC() error {
	var err error
	client, err = discordrpc.New("1448076554532950137")
	if err != nil {
		return err
	}

	fmt.Println("OK!")

	return nil
}

func getTimestamps() {
	now := time.Now()
	currentMonth := now.Month()
	currentYear := now.Year()

	startOfMonthTimestamp := time.Date(currentYear, currentMonth, 1, 0, 0, 0, 0, time.UTC)
	startOfNextMonthTimestamp := time.Date(currentYear, currentMonth+1, 1, 0, 0, 0, 0, time.UTC)

	activityTimestampStart = discordrpc.Epoch{Time: startOfMonthTimestamp}
	activityTimestampEnd = discordrpc.Epoch{Time: startOfNextMonthTimestamp}
	//
}

func setActivity() error {
	// _ = client.Socket.Close()

	var timestamps *discordrpc.Timestamps = nil
	if activityOptions.TimestampsEnabled {
		timestamps = &discordrpc.Timestamps{
			Start: &activityTimestampStart,
			End:   &activityTimestampEnd,
		}
	}

	err := client.SetActivity(discordrpc.Activity{
		Type:       activityOptions.Type,
		Name:       activityOptions.Name,
		StatusType: int(activityOptions.StatusDisplayType),
		Details:    activityOptions.Details,
		State:      activityOptions.State,
		Assets: &discordrpc.Assets{
			LargeImage: activityOptions.LargeImageURL,
		},
		Timestamps: timestamps,
	})

	if err != nil {
		return err
	}

	return nil
}
