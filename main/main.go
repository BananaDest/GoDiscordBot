package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println(err)
	}
	token := os.Getenv("DISCORD_TOKEN")
	fmt.Println(token)
	discord, err := discordgo.New("Bot " + token)
	if err != nil {
		fmt.Printf("Error creating discord session, err: \n %s", err)
	}
	discord.AddHandler(commandHandler)
	err = discord.Open()
	defer discord.Close()
	if err != nil {
		fmt.Printf("Error opening discord connection, err: \n %s", err)
		return
	} // keep bot running untill there is NO os interruption (ctrl + C)
	fmt.Println("Bot running....")
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
}

func commandHandler(discord *discordgo.Session, m *discordgo.MessageCreate) {
	user := m.Author
	if user.Bot || user.ID == discord.State.User.ID {
		return
	}
	content := m.Content
	if strings.Contains(content, "~thanos") {
		channel, err := discord.State.Channel(m.ChannelID)
		if err != nil {
			fmt.Printf("Error getting channel: %s", err)
		}
		guild, err := discord.State.Guild(channel.GuildID)
		if err != nil {
			fmt.Printf("Error getting guild: %s", err)
		}
		var voiceChannel *discordgo.Channel
		for _, state := range guild.VoiceStates {
			if state.UserID == user.ID {
				voiceChannel, err = discord.State.Channel(state.ChannelID)
				if err != nil {
					fmt.Printf("Error getting channel: %s", err)
				}
				if voiceChannel.Type != discordgo.ChannelTypeGuildVoice {
					fmt.Println("Channel is not voice chanel")
				}
			}
		}
		for _, state := range guild.VoiceStates {
			if state.ChannelID == voiceChannel.ID {
				user, err := discord.User(state.UserID)
				if err != nil {
					continue
				}
				number := rand.Intn(2) + 1
				fmt.Println(number)
				if number == 1 {
					fmt.Printf("%s has been spared.\n", user.Username)
					discord.ChannelMessageSend(m.ChannelID, fmt.Sprintf("%s has been spared.\n", user.Username))
				} else {
					discord.GuildMemberMove(guild.ID, user.ID, nil)
					discord.ChannelMessageSend(m.ChannelID, fmt.Sprintf("%s kys.\n", user.Username))
				}
			}
		}
	}
	if strings.Contains(content, "~forceConnect") {
		fields := strings.Fields(content)
		if len(fields) < 2 {
			fmt.Printf("not enough arguments")
		}
		userToConnect := ExtractUserIDFromMention(fields[1])
		channel, err := discord.State.Channel(m.ChannelID)
		if err != nil {
			fmt.Printf("Error getting channel: %s", err)
		}
		guild, err := discord.State.Guild(channel.GuildID)
		if err != nil {
			fmt.Printf("Error getting guild: %s", err)
		}
		var voiceChannel *discordgo.Channel
		member, err := discord.GuildMember(guild.ID, userToConnect)
		if err != nil {
			fmt.Printf("Error getting member: %v", err)
		}
		err = discord.GuildMemberNickname(guild.ID, "@me", member.Nick)
		if err != nil {
			fmt.Printf("Error changing nickname: %v", err)
		}
		image, err := GetAvatarData(discord, member.User.AvatarURL("1024"))
		if err != nil {
			fmt.Printf("Error getting avatar url: %v", err)
		}

		_, err = discord.UserUpdate(discord.State.User.Username, image, "")
		if err != nil {
			fmt.Printf("Error changing avatar: %v", err)
		}
		for _, state := range guild.VoiceStates {
			if state.UserID == user.ID {
				voiceChannel, err = discord.State.Channel(state.ChannelID)
				if err != nil {
					fmt.Printf("Error getting channel: %s", err)
				}
				if voiceChannel.Type != discordgo.ChannelTypeGuildVoice {
					fmt.Println("Channel is not voice chanel")
				}
				_, err = discord.ChannelVoiceJoin(guild.ID, state.ChannelID, true, true)
				if err != nil {
					fmt.Printf("Error joining voice: %v", err)
				}
			}
		}

	}
}
