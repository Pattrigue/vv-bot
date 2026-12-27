package commands

import (
	"fmt"
	"strings"

	"github.com/disgoorg/disgo/discord"

	"github.com/Pattrigue/VVBot/internal/bugtracker"
)

func authorName(user discord.User, member *discord.ResolvedMember) string {
	if member != nil {
		return member.EffectiveName()
	}

	return user.Username
}

func cleanReport(report string) string {
	return strings.Join(strings.Fields(report), " ")
}

func describe(item bugtracker.Item) string {
	return fmt.Sprintf("#%d %s", item.Number, item.Summary())
}

func truncate(s string, limit int) string {
	if runes := []rune(s); len(runes) > limit {
		return string(runes[:limit-1]) + "…"
	}

	return s
}
