package provider

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceKey() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceKeyCreate,
		ReadContext:   resourceKeyRead,
		UpdateContext: resourceKeyUpdate,
		DeleteContext: resourceKeyDelete,
		Importer:      &schema.ResourceImporter{StateContext: schema.ImportStatePassthroughContext},
		Schema: withCommon(map[string]*schema.Schema{
			"key_alias": {Type: schema.TypeString, Required: true, Description: "Unique name of the key."},
			"key": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
				// The token cannot be read back from LiteLLM, so it lives in state; mark it sensitive.
				Sensitive: true,
				ValidateDiagFunc: func(v interface{}, _ cty.Path) diag.Diagnostics {
					if !strings.HasPrefix(v.(string), "sk-") {
						return diag.Errorf("key must start with \"sk-\"")
					}
					return nil
				},
				Description: "The token. Set it to choose its value (must start with sk-); leave empty to let LiteLLM generate it.",
			},
			"team_id":  {Type: schema.TypeString, Optional: true, Description: "Team the key belongs to."},
			"user_id":  {Type: schema.TypeString, Optional: true, Description: "User the key belongs to."},
			"duration": {Type: schema.TypeString, Optional: true, Description: "Lifetime before expiry, e.g. \"90d\"."},
		}),
	}
}

func keyBody(d *schema.ResourceData) map[string]interface{} {
	body := commonBody(d)
	body["key_alias"] = d.Get("key_alias").(string)
	for _, k := range []string{"team_id", "user_id", "duration"} {
		if v, ok := d.GetOk(k); ok {
			body[k] = v.(string)
		}
	}
	return body
}

// keyRef is what LiteLLM accepts to find the key: the token, or its hash when only that is known (import).
func keyRef(d *schema.ResourceData) string {
	if k := d.Get("key").(string); k != "" {
		return k
	}
	return d.Id()
}

func resourceKeyCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	body := keyBody(d)
	if v, ok := d.GetOk("key"); ok {
		body["key"] = v.(string)
	}
	var out struct {
		Key   string `json:"key"`
		Token string `json:"token"`
	}
	if err := m.(*LitellmClient).DoJSON(ctx, "POST", "/key/generate", body, &out); err != nil {
		return diag.FromErr(err)
	}
	if out.Key == "" {
		return diag.FromErr(fmt.Errorf("litellm: /key/generate returned no key"))
	}
	if err := d.Set("key", out.Key); err != nil {
		return diag.FromErr(err)
	}
	id := out.Token
	if id == "" {
		id = d.Get("key_alias").(string)
	}
	d.SetId(id)
	return resourceKeyRead(ctx, d, m)
}

func resourceKeyRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	var out map[string]interface{}
	err := m.(*LitellmClient).DoJSON(ctx, "GET", "/key/info?key="+url.QueryEscape(keyRef(d)), nil, &out)
	if err != nil {
		if isGone(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}
	info := unwrap(out, "info")
	for _, k := range []string{"key_alias", "team_id", "user_id"} {
		if v, ok := info[k].(string); ok {
			if err := d.Set(k, v); err != nil {
				return diag.FromErr(err)
			}
		}
	}
	return diag.FromErr(commonRead(d, info))
}

func resourceKeyUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	body := keyBody(d)
	body["key"] = keyRef(d)
	clearRemoved(d, body)
	if err := m.(*LitellmClient).DoJSON(ctx, "POST", "/key/update", body, nil); err != nil {
		return diag.FromErr(err)
	}
	return resourceKeyRead(ctx, d, m)
}

func resourceKeyDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	err := m.(*LitellmClient).DoJSON(ctx, "POST", "/key/delete", map[string]interface{}{"keys": []string{keyRef(d)}}, nil)
	if err != nil && !isGone(err) {
		return diag.FromErr(err)
	}
	return nil
}
