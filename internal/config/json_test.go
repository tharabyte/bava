package config_test

import (
	"testing"

	"github.com/tharabyte/bava/internal/config"
	"github.com/tharabyte/bava/internal/testutil"
)

// The frontend reads and saves settings by these names, and the settings file
// holds them: a renamed key would lose the user's preference.
func TestSettingsKeepTheirJSONKeys(t *testing.T) {
	testutil.AssertJSONKeys(t, config.Settings{},
		"activeModel", "agentIdleMinutes", "agentPort", "aiConsent", "aiConsentAt", "allowAIEdits", "allowAgents",
		"arrowBinding", "autosave", "autosaveDelayMs", "debounceMs", "layoutEngine",
		"localAddress", "localApp", "localModel", "localRoom", "localRoomSet", "localSees",
		"midpointSnap", "modelWaitSeconds", "objectSnap", "onlineModels", "pageWidth", "verboseLogging")
	testutil.AssertJSONKeys(t, config.OnlineModel{}, "address", "id", "model", "name", "room", "roomSet", "service")
}
