package main

import (
	"time"

	"github.com/bwmarrin/discordgo"
)

func PlaySound(s *discordgo.Session, vc *discordgo.VoiceConnection, guildID string, buffer [][]byte) error {
	time.Sleep(250 * time.Millisecond)
	err := vc.Speaking(true)
	if err != nil {
		return err
	}
	for _, buff := range buffer {
		vc.OpusSend <- buff
	}
	err = vc.Speaking(false)
	if err != nil {
		return err
	}
	time.Sleep(250 * time.Millisecond)
	return nil
}
