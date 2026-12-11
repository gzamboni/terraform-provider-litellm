package provider

import (
	"errors"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// commonSchema holds the attributes team, user and key share.
func commonSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"models":          {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}, Description: "Models allowed."},
		"max_budget":      {Type: schema.TypeFloat, Optional: true, Description: "Maximum spend."},
		"budget_duration": {Type: schema.TypeString, Optional: true, Description: "Budget reset period, e.g. \"30d\"."},
		"tpm_limit":       {Type: schema.TypeInt, Optional: true, Description: "Tokens per minute limit."},
		"rpm_limit":       {Type: schema.TypeInt, Optional: true, Description: "Requests per minute limit."},
		"metadata":        {Type: schema.TypeMap, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}, Description: "Free-form metadata."},
	}
}

// withCommon returns own plus the common attributes.
func withCommon(own map[string]*schema.Schema) map[string]*schema.Schema {
	out := commonSchema()
	for k, v := range own {
		out[k] = v
	}
	return out
}

// commonBody builds the request fields for the common attributes that are set.
func commonBody(d *schema.ResourceData) map[string]interface{} {
	body := map[string]interface{}{}
	if v, ok := d.GetOk("models"); ok {
		body["models"] = v.([]interface{})
	}
	if v, ok := d.GetOk("max_budget"); ok {
		body["max_budget"] = v.(float64)
	}
	if v, ok := d.GetOk("budget_duration"); ok {
		body["budget_duration"] = v.(string)
	}
	if v, ok := d.GetOk("tpm_limit"); ok {
		body["tpm_limit"] = v.(int)
	}
	if v, ok := d.GetOk("rpm_limit"); ok {
		body["rpm_limit"] = v.(int)
	}
	if v, ok := d.GetOk("metadata"); ok {
		body["metadata"] = v.(map[string]interface{})
	}
	return body
}

// clearRemoved adds to an update body the common attributes that were dropped from the configuration, so LiteLLM
// clears them instead of keeping the old value: null for numbers, strings and metadata, [] for models. (0 would
// mean a zero limit, not "unlimited".) commonBody skips unset values, which is right on create but not on update.
func clearRemoved(d *schema.ResourceData, body map[string]interface{}) {
	for k := range commonSchema() {
		if _, set := body[k]; set || !d.HasChange(k) {
			continue
		}
		if k == "models" {
			body[k] = []interface{}{}
		} else {
			body[k] = nil
		}
	}
}

// commonRead stores the common attributes found in info.
func commonRead(d *schema.ResourceData, info map[string]interface{}) error {
	if v, ok := info["models"].([]interface{}); ok {
		if err := d.Set("models", v); err != nil {
			return err
		}
	}
	if v, ok := info["max_budget"].(float64); ok {
		if err := d.Set("max_budget", v); err != nil {
			return err
		}
	}
	if v, ok := info["budget_duration"].(string); ok {
		if err := d.Set("budget_duration", v); err != nil {
			return err
		}
	}
	for _, k := range []string{"tpm_limit", "rpm_limit"} {
		if v, ok := info[k].(float64); ok {
			if err := d.Set(k, int(v)); err != nil {
				return err
			}
		}
	}
	if v, ok := info["metadata"].(map[string]interface{}); ok {
		strs := map[string]interface{}{}
		for mk, mv := range v {
			if s, ok := mv.(string); ok {
				strs[mk] = s
			}
		}
		if err := d.Set("metadata", strs); err != nil {
			return err
		}
	}
	return nil
}

// unwrap returns m[key] when it is an object (LiteLLM nests info under team_info, user_info, ...), else m.
func unwrap(m map[string]interface{}, key string) map[string]interface{} {
	if inner, ok := m[key].(map[string]interface{}); ok {
		return inner
	}
	return m
}

// isGone reports whether err means the object no longer exists: a 404, or the 400/500 bodies LiteLLM
// returns for unknown ids on some versions.
func isGone(err error) bool {
	if errors.Is(err, ErrNotFound) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "doesn't exist") || strings.Contains(msg, "does not exist") || strings.Contains(msg, "not found")
}
