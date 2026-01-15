package clickdb

import (
	"strings"
	"testing"
)

func TestMakeGroupsStatisticQuery(t *testing.T) {
	tests := []struct {
		name      string
		groupIDs  []string
		startDate string
		endDate   string
		expected  string
		expectErr bool
	}{
		{
			name:      "Empty groupIDs",
			groupIDs:  []string{},
			expected:  "",
			expectErr: true,
		},
		{
			name:     "Valid groupIDs without dates",
			groupIDs: []string{"group1", "group2"},
			expected: "SELECT group_id, SUM(open) AS open, SUM(click) AS click, SUM(impression) AS impression, SUM(duration) AS duration FROM story_groups_summary WHERE group_id IN ('group1','group2') GROUP BY group_id",
		},
		{
			name:      "Valid groupIDs with valid dates",
			groupIDs:  []string{"group1"},
			startDate: "2023-01-01T00:00:00Z",
			endDate:   "2023-01-31T00:00:00Z",
			expected:  "SELECT group_id, SUM(open) AS open, SUM(click) AS click, SUM(impression) AS impression, SUM(duration) AS duration FROM story_groups_summary WHERE group_id IN ('group1') AND day >= '2023-01-01' AND day <= '2023-01-31' GROUP BY group_id",
		},
		{
			name:      "Invalid startDate",
			groupIDs:  []string{"group1"},
			startDate: "invalid-date",
			expectErr: true,
		},
		{
			name:      "Invalid endDate",
			groupIDs:  []string{"group1"},
			endDate:   "invalid-date",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := makeGroupsStatisticQuery(tt.groupIDs, tt.startDate, tt.endDate)

			if tt.expectErr {
				if err == nil {
					t.Fatalf("expected an error but got none")
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if strings.TrimSpace(result) != strings.TrimSpace(tt.expected) {
					t.Errorf("expected query:\n%q\nbut got:\n%q", tt.expected, result)
				}
			}
		})
	}
}

func TestMakeStoriesStatisticQuery(t *testing.T) {
	tests := []struct {
		name      string
		storyIDs  []string
		startDate string
		endDate   string
		expected  string
		expectErr bool
	}{
		{
			name:      "Empty storyIDs",
			storyIDs:  []string{},
			expected:  "",
			expectErr: true,
		},
		{
			name:     "Valid storyIDs without dates",
			storyIDs: []string{"story1", "story2"},
			expected: "SELECT story_id, SUM(action) AS action, SUM(open) AS open, SUM(close) AS close, SUM(next) AS next, SUM(back) AS back, SUM(duration) AS duration FROM story_stories_summary WHERE story_id IN ('story1','story2') GROUP BY story_id",
		},
		{
			name:      "Valid storyIDs with valid dates",
			storyIDs:  []string{"story1"},
			startDate: "2023-01-01T00:00:00Z",
			endDate:   "2023-01-31T00:00:00Z",
			expected:  "SELECT story_id, SUM(action) AS action, SUM(open) AS open, SUM(close) AS close, SUM(next) AS next, SUM(back) AS back, SUM(duration) AS duration FROM story_stories_summary WHERE story_id IN ('story1') AND day >= '2023-01-01' AND day <= '2023-01-31' GROUP BY story_id",
		},
		{
			name:      "Invalid startDate",
			storyIDs:  []string{"story1"},
			startDate: "invalid-date",
			expectErr: true,
		},
		{
			name:      "Invalid endDate",
			storyIDs:  []string{"story1"},
			endDate:   "invalid-date",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := makeStoriesStatisticQuery(tt.storyIDs, tt.startDate, tt.endDate)

			if tt.expectErr {
				if err == nil {
					t.Fatalf("expected an error but got none")
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if strings.TrimSpace(result) != strings.TrimSpace(tt.expected) {
					t.Errorf("expected query:\n%q\nbut got:\n%q", tt.expected, result)
				}
			}
		})
	}
}
