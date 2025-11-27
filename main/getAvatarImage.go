package main

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"

	"github.com/bwmarrin/discordgo"
)

func GetAvatarData(s *discordgo.Session, avatarURL string) (string, error) {
	if avatarURL == "" {
		return "", fmt.Errorf("bot has no avatar set or URL is empty")
	}

	resp, err := http.Get(avatarURL)
	if err != nil {
		return "", fmt.Errorf("failed to download avatar: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	imageData, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}
	contentType := http.DetectContentType(imageData)
	base64img := base64.StdEncoding.EncodeToString(imageData)
	avatar := fmt.Sprintf("data:%s;base64,%s", contentType, base64img)
	return avatar, nil
}
