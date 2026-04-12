package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gen2brain/beeep"
)

type Config struct {
	timerFlag int
	breakFlag int
}

type Pomodoro struct {
	studyDuration time.Duration
	breakDuration time.Duration
}

func (c Config) validateFlags() {
	if c.timerFlag < 0 || c.timerFlag > 59 {
		fmt.Println("Invalid range for timer. Expected 0 to 59")
		flag.Usage()
		os.Exit(1)
	}

	if c.breakFlag < 0 || c.breakFlag > 59 {
		fmt.Println("Invalid range for break. Expected 0 to 59")
		flag.Usage()
		os.Exit(1)
	}
}

func newConfig() *Config {
	config := &Config{}

	flag.IntVar(&config.timerFlag, "timer", 25, "study duration in minutes [0, 59]")
	flag.IntVar(&config.breakFlag, "break", 5, "break duration in minutes, [0, 59]")

	return config
}

func newPomodoro(timerDur, breakDur int) *Pomodoro {
	return &Pomodoro{
		studyDuration: time.Duration(timerDur) * time.Minute,
		breakDuration: time.Duration(breakDur) * time.Minute,
	}
}

func startTimer(timerDuration time.Duration, studyDone chan bool) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	doneTimer := time.NewTimer(timerDuration)
	defer doneTimer.Stop()

	startTime := time.Now()
	endTime := startTime.Add(timerDuration)

	localStartTime := startTime.Local().Format(time.RFC1123Z)
	localEndTime := endTime.Local().Format(time.RFC1123Z)
	fmt.Printf("Start at %s - End at %s\n", localStartTime, localEndTime)

	for {
		select {
		case <-doneTimer.C:
			studyDone <- true
			return
		case <-ticker.C:
			remainingTime := time.Until(endTime)
			minutes := int(remainingTime.Minutes())
			seconds := int(remainingTime.Seconds()) % 60
			fmt.Printf("\rTime Left %d:%02d", minutes, seconds)
		}
	}
}

func sendNotification(title, msg string) {
	err := beeep.Notify(title, msg, "")
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	config := newConfig()
	flag.Parse()
	config.validateFlags()

	beeep.AppName = "hourglass"
	pomodoro := newPomodoro(config.timerFlag, config.breakFlag)

	studyDone := make(chan bool)
	breakDone := make(chan bool)

	for {
		fmt.Printf("[Study Timer - %d minute(s)]\n", config.timerFlag)
		go startTimer(pomodoro.studyDuration, studyDone)
		<-studyDone
		sendNotification("Study Done", "Time to take a short break!")

		println()

		fmt.Printf("[Break Timer - %d minute(s)]\n", config.breakFlag)
		go startTimer(pomodoro.breakDuration, breakDone)
		<-breakDone
		sendNotification("Break Done", "Time to study!")
	}
}
