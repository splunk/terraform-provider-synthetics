// Copyright 2021 Splunk, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package synthetics

import (
	"context"
	"log"
	"maps"
	"net/http"
	"regexp"
	"strconv"

	sc2 "github.com/splunk/syntheticsclient/v3/syntheticsclientv2"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceHttpCheckV2() *schema.Resource {
	return &schema.Resource{
		Description:   "Manages a Splunk Synthetics HTTP check.",
		CreateContext: resourceHttpCheckV2Create,
		ReadContext:   resourceHttpCheckV2Read,
		UpdateContext: resourceHttpCheckV2Update,
		DeleteContext: resourceHttpCheckV2Delete,

		Schema: map[string]*schema.Schema{
			"test": {
				Type:             schema.TypeSet,
				Required:         true,
				MaxItems:         1,
				DiffSuppressFunc: suppressHTTPCaptureOmissionDiff,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"created_at": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"updated_at": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"type": {
							Type:     schema.TypeString,
							Optional: true,
							Default:  "http",
						},
						"url": {
							Type:     schema.TypeString,
							Required: true,
						},
						"capture_headers_and_bodies": {
							Type:        schema.TypeBool,
							Optional:    true,
							Computed:    true,
							Description: "Whether the HTTP check captures request and response headers and bodies. Omitting this field on creation uses the API default (true). Omitting it on update preserves the saved choice. If the API omits the value on read, Terraform shows true.",
						},
						"port": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validation.IntBetween(0, 65535),
							Description:  "HTTP port override for the check. Valid range is 0 through 65535, matching Synthetics API validation. Omit this field to leave the port unset.",
						},
						"active": {
							Type:     schema.TypeBool,
							Required: true,
						},
						"frequency": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"scheduling_strategy": {
							Type:         schema.TypeString,
							Optional:     true,
							Default:      "round_robin",
							ValidateFunc: validation.StringMatch(regexp.MustCompile(`(^concurrent$|^round_robin$)`), "Setting must match concurrent or round_robin"),
						},
						"request_method": {
							Type:     schema.TypeString,
							Required: true,
						},
						"body": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"location_ids": {
							Type:     schema.TypeList,
							Required: true,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
						},
						"user_agent": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"verify_certificates": {
							Type:     schema.TypeBool,
							Required: true,
						},
						"certificate_id": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validation.IntAtLeast(1),
						},
						"headers": {
							Type:     schema.TypeSet,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"name": {
										Type:         schema.TypeString,
										Optional:     true,
										ValidateFunc: validation.StringDoesNotContainAny(" "),
									},
									"value": {
										Type:     schema.TypeString,
										Optional: true,
									},
								},
							},
						},
						"validations": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"actual": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"comparator": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"expected": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"name": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"type": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"extractor": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"source": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"variable": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"value": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"code": {
										Type:     schema.TypeString,
										Optional: true,
									},
								},
							},
						},
						"custom_properties": {
							Type:     schema.TypeSet,
							Computed: true,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:         schema.TypeString,
										Optional:     true,
										ValidateFunc: validation.StringMatch(regexp.MustCompile(`^[a-zA-Z][\w.-]{0,127}$`), "custom_properties key must start with a letter and may contain letters, numbers, underscore, dot, and hyphen, up to 128 characters total with no whitespace"),
									},
									"value": {
										Type:         schema.TypeString,
										Optional:     true,
										ValidateFunc: validation.StringMatch(regexp.MustCompile(`^.{0,256}$`), "custom_properties value must be at most 256 characters"),
									},
								},
							},
						},
						"automatic_retries": {
							Type:     schema.TypeInt,
							Computed: true,
							Optional: true,
						},
					},
				},
			},
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

// The SDK hashes omitted optional Booleans as false in a set. Compare
// using the saved choice to avoid a spurious diff when capture is omitted.
func suppressHTTPCaptureOmissionDiff(_, _, _ string, d *schema.ResourceData) bool {
	rawConfig := d.GetRawConfig()
	if d.Id() == "" || !rawConfig.IsWhollyKnown() || !httpV2CaptureHeadersAndBodiesRawValue(rawConfig).IsNull() {
		return false
	}

	before, after := d.GetChange("test")
	oldSet, oldOK := before.(*schema.Set)
	newSet, newOK := after.(*schema.Set)
	if !oldOK || !newOK || oldSet == nil || newSet == nil || oldSet.Len() != 1 || newSet.Len() != 1 {
		return false
	}
	oldBlock, oldOK := oldSet.List()[0].(map[string]interface{})
	newBlock, newOK := newSet.List()[0].(map[string]interface{})
	if !oldOK || !newOK {
		return false
	}
	normalized := maps.Clone(newBlock)
	normalized["capture_headers_and_bodies"] = oldBlock["capture_headers_and_bodies"]
	return oldSet.Contains(normalized)
}

func resourceHttpCheckV2Create(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics { // coverage-ignore: calls the live Splunk Observability Synthetics API; covered by TestAcc* acceptance tests, not unit tests
	c := meta.(*sc2.Client)

	var diags diag.Diagnostics

	checkData := processHttpCheckV2Items(d)
	if httpV2CaptureHeadersAndBodiesRawValue(d.GetRawConfig()).IsNull() {
		checkData.Test.CaptureHeadersAndBodies = nil
	}

	o, _, err := c.CreateHttpCheckV2WithNullablePort(&checkData)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(strconv.Itoa(o.Test.ID))

	resourceHttpCheckV2Read(ctx, d, meta)

	return diags
	// return nil
}

func resourceHttpCheckV2Read(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics { // coverage-ignore: calls the live Splunk Observability Synthetics API; covered by TestAcc* acceptance tests, not unit tests
	c := meta.(*sc2.Client)

	// Warning or errors can be collected in a slice type
	var diags diag.Diagnostics

	checkID, err := strconv.Atoi(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	o, r, err := c.GetHttpCheckV2WithNullablePort(checkID)

	if r.StatusCode == http.StatusNotFound {
		d.SetId("")
		log.Println("[WARN] Resource exists in state but not in API. Removing resource from state.")
		return diags
	}

	if err != nil {
		log.Println("[WARN] Synthetics API error.", checkID, err.Error(), r.StatusCode)
		return diag.FromErr(err)
	}
	if err := d.Set("test", flattenHttpV2Read(o)); err != nil {
		return diag.FromErr(err)
	}

	return diags
}

func resourceHttpCheckV2Delete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics { // coverage-ignore: calls the live Splunk Observability Synthetics API; covered by TestAcc* acceptance tests, not unit tests
	c := meta.(*sc2.Client)

	var diags diag.Diagnostics

	checkID := d.Id()

	checkIdString, err := strconv.Atoi(checkID)
	if err != nil {
		return diag.FromErr(err)
	}

	_, err = c.DeleteHttpCheckV2(checkIdString)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId("")

	return diags
}

func resourceHttpCheckV2Update(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics { // coverage-ignore: calls the live Splunk Observability Synthetics API; covered by TestAcc* acceptance tests, not unit tests
	c := meta.(*sc2.Client)

	checkID := d.Id()

	checkData := processHttpCheckV2Items(d)
	oldRaw, newRaw := d.GetChange("test")
	checkData.Test.CertificateID = buildHttpV2CertificateIDForUpdate(firstMapFromList(oldRaw), firstMapFromList(newRaw))
	if httpV2OmitCaptureUpdate(d.GetRawConfig(), d.GetRawState(), checkData.Test.CaptureHeadersAndBodies) {
		checkData.Test.CaptureHeadersAndBodies = nil
	}

	checkIdString, err := strconv.Atoi(checkID)
	if err != nil {
		return diag.FromErr(err)
	}

	_, _, err = c.UpdateHttpCheckV2WithNullablePort(checkIdString, &checkData)
	if err != nil {
		return diag.FromErr(err)
	}

	return resourceHttpCheckV2Read(ctx, d, meta)
}

func processHttpCheckV2Items(d *schema.ResourceData) sc2.HttpCheckV2InputWithNullablePort {

	var check = buildHttpV2Data(d)
	return check
}
