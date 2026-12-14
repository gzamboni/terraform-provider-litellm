package provider

import (
	"context"
	"net/url"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceTeam() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceTeamCreate,
		ReadContext:   resourceTeamRead,
		UpdateContext: resourceTeamUpdate,
		DeleteContext: resourceTeamDelete,
		Importer:      &schema.ResourceImporter{StateContext: schema.ImportStatePassthroughContext},
		Schema: withCommon(map[string]*schema.Schema{
			"team_alias": {Type: schema.TypeString, Required: true, Description: "Human-readable team name."},
		}),
	}
}

func teamBody(d *schema.ResourceData) map[string]interface{} {
	body := commonBody(d)
	body["team_alias"] = d.Get("team_alias").(string)
	return body
}

func resourceTeamCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	var out struct {
		TeamID string `json:"team_id"`
	}
	if err := m.(*LitellmClient).DoJSON(ctx, "POST", "/team/new", teamBody(d), &out); err != nil {
		return diag.FromErr(err)
	}
	d.SetId(out.TeamID)
	return resourceTeamRead(ctx, d, m)
}

func resourceTeamRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	var out map[string]interface{}
	err := m.(*LitellmClient).DoJSON(ctx, "GET", "/team/info?team_id="+url.QueryEscape(d.Id()), nil, &out)
	if err != nil {
		if isGone(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}
	info := unwrap(out, "team_info")
	if v, ok := info["team_alias"].(string); ok {
		if err := d.Set("team_alias", v); err != nil {
			return diag.FromErr(err)
		}
	}
	return diag.FromErr(commonRead(d, info))
}

func resourceTeamUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	body := teamBody(d)
	body["team_id"] = d.Id()
	clearRemoved(d, body)
	if err := m.(*LitellmClient).DoJSON(ctx, "POST", "/team/update", body, nil); err != nil {
		return diag.FromErr(err)
	}
	return resourceTeamRead(ctx, d, m)
}

func resourceTeamDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	err := m.(*LitellmClient).DoJSON(ctx, "POST", "/team/delete", map[string]interface{}{"team_ids": []string{d.Id()}}, nil)
	if err != nil && !isGone(err) {
		return diag.FromErr(err)
	}
	return nil
}
