package provider

import (
	"context"
	"net/url"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// resourceCredential manages a LiteLLM credential (/credentials): a named set of provider secrets that models
// reference with litellm_params.litellm_credential_name instead of carrying their own api_key.
func resourceCredential() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceCredentialCreate,
		ReadContext:   resourceCredentialRead,
		UpdateContext: resourceCredentialUpdate,
		DeleteContext: resourceCredentialDelete,
		// The id is the credential name. The values are redacted on read, so they are not imported: the first apply
		// sends the configured ones.
		Importer: &schema.ResourceImporter{StateContext: schema.ImportStatePassthroughContext},
		Schema: map[string]*schema.Schema{
			"credential_name": {Type: schema.TypeString, Required: true, ForceNew: true, Description: "Name models use to refer to the credential."},
			"credential_values": {
				Type: schema.TypeMap, Required: true, Sensitive: true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "Secret values, e.g. api_key. LiteLLM redacts them on read, so state keeps the configured ones.",
			},
			"credential_info": {
				Type: schema.TypeMap, Optional: true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "Non-secret metadata, e.g. custom_llm_provider.",
			},
		},
	}
}

func credentialBody(d *schema.ResourceData) map[string]interface{} {
	body := map[string]interface{}{
		"credential_name":   d.Get("credential_name").(string),
		"credential_values": d.Get("credential_values").(map[string]interface{}),
	}
	// An empty object (not omitted) so removing every info key clears it on update.
	info := d.Get("credential_info").(map[string]interface{})
	if info == nil {
		info = map[string]interface{}{}
	}
	body["credential_info"] = info
	return body
}

func resourceCredentialCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	if err := m.(*LitellmClient).DoJSON(ctx, "POST", "/credentials", credentialBody(d), nil); err != nil {
		return diag.FromErr(err)
	}
	d.SetId(d.Get("credential_name").(string))
	return resourceCredentialRead(ctx, d, m)
}

func resourceCredentialRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	var out map[string]interface{}
	err := m.(*LitellmClient).DoJSON(ctx, "GET", "/credentials/by_name/"+url.PathEscape(d.Id()), nil, &out)
	if err != nil {
		if isGone(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}
	if err := d.Set("credential_name", d.Id()); err != nil {
		return diag.FromErr(err)
	}
	if v, ok := out["credential_info"].(map[string]interface{}); ok {
		strs := map[string]interface{}{}
		for k, val := range v {
			if s, ok := val.(string); ok {
				strs[k] = s
			}
		}
		if err := d.Set("credential_info", strs); err != nil {
			return diag.FromErr(err)
		}
	}
	return nil
}

func resourceCredentialUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	err := m.(*LitellmClient).DoJSON(ctx, "PATCH", "/credentials/"+url.PathEscape(d.Id()), credentialBody(d), nil)
	if err != nil {
		return diag.FromErr(err)
	}
	return resourceCredentialRead(ctx, d, m)
}

func resourceCredentialDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	err := m.(*LitellmClient).DoJSON(ctx, "DELETE", "/credentials/"+url.PathEscape(d.Id()), nil, nil)
	if err != nil && !isGone(err) {
		return diag.FromErr(err)
	}
	return nil
}
