package token

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func ExtractFromEnv() (string, bool) {
	if tok := os.Getenv("DISCORD_TOKEN"); tok != "" {
		return tok, true
	}
	return "", false
}

func FindDiscordDataPaths() []string {
	localAppData := os.Getenv("LOCALAPPDATA")
	appData := os.Getenv("APPDATA")

	paths := []string{}

	bases := []string{
		filepath.Join(appData, "discord"),
		filepath.Join(appData, "discordptb"),
		filepath.Join(appData, "discordcanary"),
		filepath.Join(localAppData, "Discord"),
	}

	levelSuffixes := []string{
		filepath.Join("Local Storage", "leveldb"),
		filepath.Join("session-storage", "leveldb"),
	}

	for _, base := range bases {
		for _, suffix := range levelSuffixes {
			fullPath := filepath.Join(base, suffix)
			if info, err := os.Stat(fullPath); err == nil && info.IsDir() {
				paths = append(paths, fullPath)
			}
		}
	}

	return paths
}

func ScanRawFiles(dirPath string) (string, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return "", fmt.Errorf("read dir: %w", err)
	}

	tokenCandidates := make(map[string]bool)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".ldb") && !strings.HasSuffix(name, ".log") {
			continue
		}

		data, err := os.ReadFile(filepath.Join(dirPath, name))
		if err != nil {
			continue
		}

		for i := 0; i < len(data); i += 10 {
			if len(data)-i < 50 {
				break
			}

			chunkEnd := i + 200
			if chunkEnd > len(data) {
				chunkEnd = len(data)
			}
			chunk := data[i:chunkEnd]

			for j := 0; j < len(chunk)-30; j++ {
				candidate := chunk[j : j+30]
				if isPotentialToken(candidate) {
					str := strings.TrimRight(string(candidate), "\x00\x01\x02\x03\x04")
					str = strings.Map(func(r rune) rune {
						if r >= 32 && r <= 126 {
							return r
						}
						return -1
					}, str)
					if len(str) >= 50 {
						tokenCandidates[str] = true
					}
				}
			}
		}
	}

	var foundTokens []string
	for tok := range tokenCandidates {
		foundTokens = append(foundTokens, tok)
	}

	if len(foundTokens) == 1 {
		return foundTokens[0], nil
	}
	if len(foundTokens) > 1 {
		return foundTokens[0], nil
	}

	return "", fmt.Errorf("no token found in %d scanned files", len(entries))
}

func isPotentialToken(data []byte) bool {
	if len(data) < 25 {
		return false
	}

	validChars := 0
	for _, b := range data {
		if (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') ||
			(b >= '0' && b <= '9') || b == '.' || b == '_' || b == '-' {
			validChars++
		} else {
			break
		}
	}

	if validChars < 24 {
		return false
	}

	firstChars := string(data[:min(24, len(data))])
	for _, prefix := range []string{"MjA", "MjE", "MjI", "MjM", "MjQ", "MjU", "MjY", "Mjc", "Mjg", "Mjk", "MzA", "MzE", "MzI", "MzM", "MzQ", "MzU", "MzY", "Mzc", "Mzg", "Mzk", "NDA", "NDE", "NDI", "NDM", "NDQ", "NDU", "NDY", "NDc", "NDg", "NDk", "NTA", "NTE", "NTI", "NTM", "NTQ", "NTU", "NTY", "NTc", "NTg", "NTk", "OTA", "OTE", "OTI", "OTM", "OTQ", "OTU", "OTY", "OTc", "OTg", "OTk", "MTA", "MTE", "MTI", "MTM", "MTQ", "MTU", "MTY", "MTc", "MTg", "MTk"} {
		if strings.HasPrefix(firstChars, prefix) {
			return true
		}
	}

	return strings.Contains(firstChars, ".")
}

func TryExtractToken() (string, error) {
	if tok, found := ExtractFromEnv(); found {
		return tok, nil
	}

	paths := FindDiscordDataPaths()

	if len(paths) == 0 {
		return "", fmt.Errorf("no discord data directories found")
	}

	var lastErr error
	for _, path := range paths {
		token, err := ScanRawFiles(path)
		if err == nil && token != "" {
			return token, nil
		}
		lastErr = err
	}

	return "", fmt.Errorf("could not extract token automatically: %w", lastErr)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
