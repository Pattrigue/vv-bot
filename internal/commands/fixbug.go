package commands

import (
	"fmt"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"

	"github.com/Pattrigue/VVBot/internal/bugtracker"
)

var fixBugCommand = discord.SlashCommandCreate{
	Name:        "fixbug",
	Description: "Mark a bug as fixed (or reopen it)",
	Options: []discord.ApplicationCommandOption{
		bugOption,
		discord.ApplicationCommandOptionBool{
			Name:        "fixed",
			Description: "False to reopen instead; set this first to see fixed bugs (default: true)",
		},
	},
}

// autocompleteFixBug suggests only bugs the command would change: open bugs,
// or fixed ones if the user has already set "fixed" to false.
func (h *handlers) autocompleteFixBug(e *handler.AutocompleteEvent) error {
	fixed, set := e.Data.OptBool("fixed")
	reopening := set && !fixed

	return h.suggestBugs(e, func(item bugtracker.Item) bool { return item.Complete == reopening })
}

func (h *handlers) fixBug(data discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
	if err := e.DeferCreateMessage(false); err != nil {
		return fmt.Errorf("deferring response: %w", err)
	}

	ref := data.String(bugOption.Name)

	fixed, set := data.OptBool("fixed")
	if !set {
		fixed = true
	}

	item, err := h.bugs.SetComplete(ref, fixed)
	if err != nil {
		return fmt.Errorf("updating bug %q: %w", ref, err)
	}

	verb := "reopened"
	if fixed {
		verb = "fixed"
	}

	return editResponse(e, fmt.Sprintf("%s %s bug %s", authorName(e.User(), e.Member()), verb, describe(item)))
}
