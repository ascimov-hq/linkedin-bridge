package connector

import (
	"context"

	"maunium.net/go/mautrix/bridgev2/status"
)

func (l *LinkedInClient) readyEvent() status.BridgeStateEvent {
	if l.catchingUp.Load() || l.userLogin.Metadata.(*UserLoginMetadata).ConversationsSyncedUpTo.IsZero() {
		return status.StateBackfilling
	}
	return status.StateConnected
}

func (l *LinkedInClient) sendReadyState() {
	l.userLogin.BridgeState.Send(status.BridgeState{StateEvent: l.readyEvent()})
}

func (l *LinkedInClient) beginCatchUp(ctx context.Context) {
	l.catchingUp.Store(true)
	l.sendReadyState()
}

func (l *LinkedInClient) endCatchUp(ctx context.Context) {
	l.catchingUp.Store(false)
	if ctx.Err() == nil {
		l.sendReadyState()
	}
}
