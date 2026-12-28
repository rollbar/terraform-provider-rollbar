`rollbar_notification` Resource
=========================

Rollbar projects can be configured with different notification integrations (aka "channels") and rules for when to send notifications to those integration platforms.  This resource manages the rules for the project configured for the Rollbar provider.  The notification channels are enabled and disabled through the Rollbar UI.

This resource can manage notification rules for different integration channels.  See the following api documentation for more details about the arguments with respect to each channel:

* [Rollbar API Slack Notification Rules](https://docs.rollbar.com/reference/slack-notification-rules)
* [Rollbar API Pagerduty Notification Rules](https://docs.rollbar.com/reference/pagerduty-notification-rules)
* [Rollbar API Email Notification Rules](https://docs.rollbar.com/reference/email-notification-rules)
* [Rollbar API Webhook Notification Rules](https://docs.rollbar.com/reference/webhook-notification-rules)


Example Usage
-------------

**Option 1: Using a project access token**

```hcl
provider "rollbar" {
    api_key         = "my-account-access-token"  # optional for this resource
    project_api_key = "my-project-access-token"
}

resource "rollbar_notification" "email" {
  channel = "email"
  rule {
    enabled = true
    trigger = "occurrence_rate"
    filters {
      type   = "rate"
      period = 300
      count  = 10
    }
  }
  config {
    users = ["user@rollbar.com"]
    teams = ["test-team-example"]
  }
}
```

**Option 2: Using an account access token with `project_id`**

If you prefer not to configure a separate project access token, you can use the account access token and specify `project_id` on each resource:

```hcl
provider "rollbar" {
    api_key = "my-account-access-token"
}

resource "rollbar_notification" "email" {
  project_id = 123456
  channel    = "email"
  rule {
    enabled = true
    trigger = "occurrence_rate"
    filters {
      type   = "rate"
      period = 300
      count  = 10
    }
  }
  config {
    users = ["user@rollbar.com"]
    teams = ["test-team-example"]
  }
}
```

Argument Reference
------------------

The following arguments are supported:

* `project_id` - (Optional) The Rollbar project ID. When set, the account access token (`api_key`) is used with this project ID instead of requiring a separate project access token (`project_api_key`).
* `channel` - (Required) The notification channel (eg. `slack`, `pagerduty`, `email`, `webhook`) to configure a notification rule(s) for. Changing this replaces the rule. To keep the old rule if Rollbar refuses the new one, set `create_before_destroy = true` in the resource's `lifecycle` block.
* `rule` - (Required) An array of expression configurations for notification rules.  Structure is [documented below](#nested_rule)
* `config` - (Required) An array of configurations for notification rules.  Structure is [documented below](#nested_config)

<a name="nested_rule"></a>The `rule` block supports:
* `enabled` - (Optional) Boolean that enables the rule notification. The default value is `true`.
* `trigger` - (Required) The category of trigger evaluations using the expressions defined in filters block(s).
* `filters` - (Required) One or more nested configuration blocks that define filter expressions.  Structure is [documented below](#nested_filters)

<a name="nested_filters"></a>The `filters` block supports:
* `path` - json path (body.field1.field2)
* `type` - (Required) The type of filter expression.
* `operation` - The comparator used in the expression evalution for the filter.
* `value` - The value to compare the triggering metric against.
* `period` - The period of time in seconds.  Allowed values `300`, `1800`, `3600`, `86400`, `60`.
* `count` - The number of distinct items or occurrences used as a threshold for the filter evaluation.


<a name="nested_config"></a>The `config` block supports:

* `users` - (Required only for Email)  A list of users to notify.
* `teams` - (Required only for Email)  A list of teams to notify.
* `message_template` - (Required only for Slack)  A template for posting messages to a Slack channel.
* `channel` - (Required only for Slack)  The Slack channel to post messages to.
* `show_message_buttons` - (Required only for Slack)  Boolean value to toggle message buttons on/off in Slack.
* `service_key` - (Required only for PagerDuty)  The Pagerduty service API key.
* `url` - (Required only for Webhook)  The Webhook URL.
* `format` - (Required only for Webhook)  The Webhook format (json or xml).

Attribute Reference
-------------------

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the notification rule


Import
------

Projects can be imported using the notification channel and ID separated by a comma, e.g.

```
$ terraform import rollbar_notification.foo email,857623
```
