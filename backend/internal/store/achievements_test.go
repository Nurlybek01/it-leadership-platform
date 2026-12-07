package store

import (
	"reflect"
	"testing"
)

func TestMetaAchievementsThresholds(t *testing.T) {
	tests := []struct {
		name      string
		earnedIDs []string
		want      []string
	}{
		{
			name: "collection stays locked below ten",
			earnedIDs: []string{
				"intro", "first-lecture", "team-builder", "cinema", "collector",
				"no-panic", "atomic", "theory-practice", "knowledge-keeper",
			},
		},
		{
			name: "collection unlocks at ten and its XP counts toward level",
			earnedIDs: []string{
				"sprinter-gold", "contributor-gold", "role-master", "intro",
				"first-lecture", "team-builder", "night-owl", "friday-evening",
				"cinema", "collector",
			},
			want: []string{"collection", "master"},
		},
		{
			name: "master unlocks at level five XP",
			earnedIDs: []string{
				"contributor-gold", "sprinter-gold", "numero-uno", "no-leaks",
				"theory-practice",
			},
			want: []string{"master"},
		},
		{
			name: "master stays locked below level five",
			earnedIDs: []string{
				"contributor-gold", "sprinter-gold", "numero-uno", "no-leaks",
			},
		},
		{
			name: "already earned meta achievements are not awarded again",
			earnedIDs: []string{
				"intro", "first-lecture", "team-builder", "cinema", "collector",
				"no-panic", "atomic", "theory-practice", "knowledge-keeper",
				"zero-warnings", "collection",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := metaAchievements(tt.earnedIDs); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("metaAchievements() = %v, want %v", got, tt.want)
			}
		})
	}
}
