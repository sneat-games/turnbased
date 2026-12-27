package turnbased

import (
	"context"
	"github.com/prizarena/prizarena-public/prizarena-client-go"
	"github.com/strongo/bots-framework/botsfw"
	"github.com/strongo/dalgo/dal"
)

const LeaveTournamentCommandCode = "leave-tournament"

func LeaveTournamentAction(whc botsfw.WebhookContext, prizarenaGameID, prizarenaToken string, database dal.Database, board Board) (err error) {
	c := whc.Context()
	httpClient := whc.BotContext().BotHost.GetHTTPClient(c)
	apiClient := prizarena.NewHttpApiClient(httpClient, "", prizarenaGameID, prizarenaToken)
	return leaveTournament(c, apiClient.LeaveTournament, database, board)
}

func leaveTournament(c context.Context, leave func(context.Context, string) error, database dal.Database, board Board) error {
	if err := leave(c, board.ID); err != nil {
		return err
	}
	if board.Data == nil {
		if _, err := GetBoardByID(c, database, board.ID); err != nil {
			return err
		}
	}
	panic("not implemented")
}
