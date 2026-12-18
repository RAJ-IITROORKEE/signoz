package implrulestatehistory

import (
	"testing"

	"github.com/SigNoz/signoz/pkg/types/rulestatehistorytypes"
	"github.com/SigNoz/signoz/pkg/types/ruletypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReconcileRuleStateHistory(t *testing.T) {
	testCases := []struct {
		name        string
		otherState  ruletypes.AlertState
		missing     bool
		wantOverall ruletypes.AlertState
	}{
		{"OneResolves_OtherStillFiring", ruletypes.StateFiring, false, ruletypes.StateFiring},
		{"OneDisappears_OtherStillFiring", ruletypes.StateFiring, true, ruletypes.StateFiring},
		{"OneResolves_OtherStillNoData", ruletypes.StateNoData, false, ruletypes.StateFiring},
		{"LastFiringSeriesResolves", ruletypes.StateInactive, false, ruletypes.StateInactive},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			saved := []rulestatehistorytypes.RuleStateHistory{
				{Fingerprint: 1, State: ruletypes.StateFiring, OverallState: ruletypes.StateFiring, OverallStateChanged: true},
				{Fingerprint: 2, State: testCase.otherState, OverallState: ruletypes.StateFiring},
			}
			current := []rulestatehistorytypes.RuleStateHistory{
				{Fingerprint: 2, State: testCase.otherState},
			}
			if !testCase.missing {
				current = append(current, rulestatehistorytypes.RuleStateHistory{Fingerprint: 1, State: ruletypes.StateInactive})
			}

			entries := reconcileRuleStateHistory(saved, current)
			require.Len(t, entries, 1)
			assert.Equal(t, uint64(1), entries[0].Fingerprint)
			assert.Equal(t, ruletypes.StateInactive, entries[0].State)
			assert.True(t, entries[0].StateChanged)
			assert.Equal(t, testCase.wantOverall, entries[0].OverallState)
			assert.Equal(t, testCase.wantOverall != ruletypes.StateFiring, entries[0].OverallStateChanged)
		})
	}
}
