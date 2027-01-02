//go:build darwin && !ios && !purego

package notifications

import "testing"

func TestMarshalCategoryActions(t *testing.T) {
	tests := []struct {
		name    string
		actions []NotificationAction
		want    string
	}{
		{name: "nil", actions: nil, want: `[]`},
		{name: "empty", actions: []NotificationAction{}, want: `[]`},
		{
			name:    "one",
			actions: []NotificationAction{{ID: "reply", Title: "Reply", Destructive: true}},
			want:    `[{"id":"reply","title":"Reply","destructive":true}]`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := marshalCategoryActions(tt.actions)
			if err != nil {
				t.Fatalf("marshalCategoryActions() error = %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("marshalCategoryActions() = %s, want %s", got, tt.want)
			}
		})
	}
}
