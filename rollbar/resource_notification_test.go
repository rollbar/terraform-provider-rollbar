/*
 * Copyright (c) 2026 Rollbar, Inc.
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 */

package rollbar

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestResourceNotificationReplacedOnChannelChange checks that only a new
// channel replaces a rollbar_notification. Other changes update it in place.
func TestResourceNotificationReplacedOnChannelChange(t *testing.T) {
	config := func(channel, trigger string) map[string]interface{} {
		return map[string]interface{}{
			"channel": channel,
			"rule":    []interface{}{map[string]interface{}{"trigger": trigger}},
		}
	}
	tests := map[string]struct {
		config   map[string]interface{}
		replaced bool
	}{
		"channel": {config("pagerduty", "new_item"), true},
		"rule":    {config("webhook", "reactivated_item"), false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			r := resourceNotification()
			d := schema.TestResourceDataRaw(t, r.Schema, config("webhook", "new_item"))
			d.SetId("1")

			diff, err := r.Diff(context.Background(), d.State(), terraform.NewResourceConfigRaw(tc.config), nil)

			require.NoError(t, err)
			require.False(t, diff.Empty())
			assert.Equal(t, tc.replaced, diff.RequiresNew())
		})
	}
}
