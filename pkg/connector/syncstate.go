package connector

import (
	"maunium.net/go/mautrix/bridgev2/status"
)

func (l *LinkedInClient) readyEvent() status.BridgeStateEvent {
	if l.userLogin.Metadata.(*UserLoginMetadata).ConversationsSyncedUpTo.IsZero() {
		return status.StateBackfilling
	}
	return status.StateConnected
}

func (l *LinkedInClient) sendReadyState() {
	l.userLogin.BridgeState.Send(status.BridgeState{StateEvent: l.readyEvent()})
}
