package provider

import (
	"context"
	"net/url"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceUser() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceUserCreate,
		ReadContext:   resourceUserRead,
		UpdateContext: resourceUserUpdate,
		DeleteContext: resourceUserDelete,
		Importer:      &schema.ResourceImporter{StateContext: schema.ImportStatePassthroughContext},
		Schema: withCommon(map[string]*schema.Schema{
			"user_id":    {Type: schema.TypeString, Required: true, ForceNew: true, Description: "Unique user id."},
			"user_email": {Type: schema.TypeString, Optional: true, Description: "User email."},
			"user_role": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  "internal_user",
				ValidateDiagFunc: validation.ToDiagFunc(validation.StringInSlice(
					[]string{"proxy_admin", "proxy_admin_viewer", "internal_user", "internal_user_viewer"}, false)),
				Description: "One of proxy_admin, proxy_admin_viewer, internal_user, internal_user_viewer.",
			},
			"teams": {Type: schema.TypeSet, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}, Description: "Team ids the user belongs to."},
		}),
	}
}

func userBody(d *schema.ResourceData) map[string]interface{} {
	body := commonBody(d)
	body["user_id"] = d.Get("user_id").(string)
	body["user_role"] = d.Get("user_role").(string)
	if v, ok := d.GetOk("user_email"); ok {
		body["user_email"] = v.(string)
	}
	if v, ok := d.GetOk("teams"); ok {
		body["teams"] = v.(*schema.Set).List()
	}
	return body
}

func resourceUserCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	body := userBody(d)
	// LiteLLM mints a key for every new user by default; keys are litellm_key resources here.
	body["auto_create_key"] = false
	if err := m.(*LitellmClient).DoJSON(ctx, "POST", "/user/new", body, nil); err != nil {
		return diag.FromErr(err)
	}
	d.SetId(d.Get("user_id").(string))
	return resourceUserRead(ctx, d, m)
}

func resourceUserRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	var out map[string]interface{}
	err := m.(*LitellmClient).DoJSON(ctx, "GET", "/user/info?user_id="+url.QueryEscape(d.Id()), nil, &out)
	if err != nil {
		if isGone(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}
	info := unwrap(out, "user_info")
	for _, k := range []string{"user_email", "user_role"} {
		if v, ok := info[k].(string); ok {
			if err := d.Set(k, v); err != nil {
				return diag.FromErr(err)
			}
		}
	}
	if v, ok := info["teams"].([]interface{}); ok {
		if err := d.Set("teams", v); err != nil {
			return diag.FromErr(err)
		}
	}
	return diag.FromErr(commonRead(d, info))
}

func resourceUserUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	c := m.(*LitellmClient)
	body := userBody(d)
	// /user/update ignores teams (only /user/new takes them): membership moves through the team endpoints.
	delete(body, "teams")
	clearRemoved(d, body)
	if err := c.DoJSON(ctx, "POST", "/user/update", body, nil); err != nil {
		return diag.FromErr(err)
	}
	if d.HasChange("teams") {
		o, n := d.GetChange("teams")
		oldSet, newSet := o.(*schema.Set), n.(*schema.Set)
		for _, t := range oldSet.Difference(newSet).List() {
			err := c.DoJSON(ctx, "POST", "/team/member_delete", map[string]interface{}{"team_id": t.(string), "user_id": d.Id()}, nil)
			if err != nil && !isGone(err) {
				return diag.FromErr(err)
			}
		}
		for _, t := range newSet.Difference(oldSet).List() {
			member := map[string]interface{}{"user_id": d.Id(), "role": "user"}
			if err := c.DoJSON(ctx, "POST", "/team/member_add", map[string]interface{}{"team_id": t.(string), "member": member}, nil); err != nil {
				return diag.FromErr(err)
			}
		}
	}
	return resourceUserRead(ctx, d, m)
}

func resourceUserDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	err := m.(*LitellmClient).DoJSON(ctx, "POST", "/user/delete", map[string]interface{}{"user_ids": []string{d.Id()}}, nil)
	if err != nil && !isGone(err) {
		return diag.FromErr(err)
	}
	return nil
}
