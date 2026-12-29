package discord //nolint:testpackage // Verify the internal compiler and dispatch together.

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/bwmarrin/discordgo"

	"github.com/charmingruby/erebor/discord/api"
)

func TestCompileCommandDispatch(t *testing.T) {
	t.Parallel()

	command, err := compileCommand(api.Command{
		Name: "tools", OnlyVisibleToCaller: true,
		Subcommands: []api.Command{{
			Name: "admin",
			Subcommands: []api.Command{{
				Name:       "ban",
				Parameters: []api.Parameter{{Name: "user", Type: api.ParameterUser, Required: true}},
				Handler: func(_ context.Context, input api.Interaction) (api.Response, error) {
					if !slices.Equal(input.Path, []string{"tools", "admin", "ban"}) || input.Name != "tools" {
						t.Errorf("unexpected command path: %v", input.Path)
					}
					return api.Response{Content: input.String("user")}, nil
				},
			}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	group := command.definition.Options[0]
	action := group.Options[0]
	if !command.onlyVisibleToCaller ||
		group.Type != discordgo.ApplicationCommandOptionSubCommandGroup ||
		action.Type != discordgo.ApplicationCommandOptionSubCommand ||
		action.Options[0].Type != discordgo.ApplicationCommandOptionUser ||
		!action.Options[0].Required {
		t.Fatalf("unexpected command definition: %+v", command.definition)
	}

	reply, err := command.handler(t.Context(), api.Interaction{
		Name: "tools", Path: []string{"tools"},
		Options: []*api.Argument{{
			Name: "admin",
			Options: []*api.Argument{{
				Name:    "ban",
				Options: []*api.Argument{{Name: "user", Value: "123"}},
			}},
		}},
	})
	if err != nil || reply.Content != "123" {
		t.Fatalf("reply = %+v, err = %v", reply, err)
	}

	_, err = command.handler(t.Context(), api.Interaction{Options: []*api.Argument{{Name: "unknown"}}})
	if !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("unknown subcommand error = %v", err)
	}
}

func TestCompileCommandInvalidDefinitions(t *testing.T) {
	t.Parallel()

	leaf := api.Command{Name: "action", Handler: func(context.Context, api.Interaction) (api.Response, error) {
		return api.Response{}, nil
	}}
	cases := map[string]api.Command{
		"missing handler": {Name: "root"},
		"duplicate":       {Name: "root", Subcommands: []api.Command{leaf, leaf}},
		"mixed":           {Name: "root", Handler: leaf.Handler, Subcommands: []api.Command{leaf}},
		"too deep": {Name: "root", Subcommands: []api.Command{{
			Name: "group", Subcommands: []api.Command{{Name: "nested", Subcommands: []api.Command{leaf}}},
		}}},
	}
	for name, definition := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := compileCommand(definition); !errors.Is(err, ErrInvalidCommand) {
				t.Fatalf("compile error = %v", err)
			}
		})
	}
}
