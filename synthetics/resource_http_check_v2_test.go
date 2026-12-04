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
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	sc2 "github.com/splunk/syntheticsclient/v3/syntheticsclientv2"
)

const newHttpCheckV2Config = `
resource "synthetics_create_http_check_v2" "http_v2_foo_check" {
	provider = synthetics.synthetics
  test {
    active = true 
    frequency = 5
    location_ids = ["aws-us-east-1","aws-us-west-2"]
    name = "01-acceptance-Terraform-HTTP-V2"
    type = "http"
    url = "https://www.splunk.com"
    port = 443
    automatic_retries = 1
    scheduling_strategy = "round_robin"
		custom_properties {
			key = "key"
			value = "value"
		}
    request_method = "POST"
    verify_certificates = true
    user_agent = "Another User of Agents"
    body = "Beepbeepbeep"
		headers {
			name = "Synthetic_transaction_1"
			value = "batmantis is a mantis not a man"
		}
		headers {
			name = "back_transaction_1"
			value = "peeko"
		}
    validations {
        name = "My validation step 01"
        actual = "{{response.code}}"
        comparator = "equals"
        expected = 200
        type = "assert_numeric"
    }
    validations {
        name = "02 My validation step"
        actual = "{{response.body}}"
        comparator = "does_not_equal"
        expected = "11"
        type = "assert_string"
    }
  }    
}
`

const updatedHttpCheckV2Config = `
resource "synthetics_create_http_check_v2" "http_v2_foo_check" {
	provider = synthetics.synthetics
  test {
    active = false 
    frequency = 15
    location_ids = ["aws-us-west-2"]
    name = "01-acceptance-updated-Terraform-HTTP-V2"
    type = "http"
    url = "https://www.duckduckgo.com"
    port = 8443
    automatic_retries = 0
    scheduling_strategy = "concurrent"
		custom_properties {
			key = "beepkey"
			value = "boopvalue"
		}
    request_method = "PUT"
    verify_certificates = false
    user_agent = "Another User of Agents and snake oil"
    body = "boopboopboop"
		headers {
			name = "Synthetic_transaction_01"
			value = "batmantis is a mantis not a man. Man."
		}
		headers {
			name = "back_transaction_01"
			value = "peekoboot"
		}
		validations {
				name = "002 My validation step"
				actual = "{{response.body}}"
				comparator = "matches"
				expected = "12221"
				type = "assert_string"
		}
		validations {
				name = "My validation step 001"
				actual = "{{response.code}}"
				comparator = "does_not_equal"
				expected = 400
				type = "assert_numeric"
		}
  }
}
`

const httpCheckV2OneHeaderRemovedConfig = `
resource "synthetics_create_http_check_v2" "http_v2_foo_check" {
	provider = synthetics.synthetics
  test {
    active = false
    frequency = 15
    location_ids = ["aws-us-west-2"]
    name = "01-acceptance-updated-Terraform-HTTP-V2"
    type = "http"
    url = "https://www.duckduckgo.com"
    port = 8443
    automatic_retries = 0
    scheduling_strategy = "concurrent"
		custom_properties {
			key = "beepkey"
			value = "boopvalue"
		}
    request_method = "PUT"
    verify_certificates = false
    user_agent = "Another User of Agents and snake oil"
    body = "boopboopboop"
		headers {
			name = "back_transaction_01"
			value = "peekoboot"
		}
		validations {
				name = "002 My validation step"
				actual = "{{response.body}}"
				comparator = "matches"
				expected = "12221"
				type = "assert_string"
		}
		validations {
				name = "My validation step 001"
				actual = "{{response.code}}"
				comparator = "does_not_equal"
				expected = 400
				type = "assert_numeric"
		}
  }
}
`

const httpCheckV2AllHeadersRemovedConfig = `
resource "synthetics_create_http_check_v2" "http_v2_foo_check" {
	provider = synthetics.synthetics
  test {
    active = false
    frequency = 15
    location_ids = ["aws-us-west-2"]
    name = "01-acceptance-updated-Terraform-HTTP-V2"
    type = "http"
    url = "https://www.duckduckgo.com"
    port = 8443
    automatic_retries = 0
    scheduling_strategy = "concurrent"
		custom_properties {
			key = "beepkey"
			value = "boopvalue"
		}
    request_method = "PUT"
    verify_certificates = false
    user_agent = "Another User of Agents and snake oil"
    body = "boopboopboop"
		validations {
				name = "002 My validation step"
				actual = "{{response.body}}"
				comparator = "matches"
				expected = "12221"
				type = "assert_string"
		}
		validations {
				name = "My validation step 001"
				actual = "{{response.code}}"
				comparator = "does_not_equal"
				expected = 400
				type = "assert_numeric"
		}
  }
}
`

func TestAccCreateUpdateHttpCheckV2(t *testing.T) {

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			// Create It
			{
				Config: providerConfig + newHttpCheckV2Config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.#", "1"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.active", "true"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.frequency", "5"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.automatic_retries", "1"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.location_ids.0", "aws-us-east-1"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.location_ids.1", "aws-us-west-2"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.name", "01-acceptance-Terraform-HTTP-V2"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.type", "http"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.url", "https://www.splunk.com"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.port", "443"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.scheduling_strategy", "round_robin"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.custom_properties.0.key", "key"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.custom_properties.0.value", "value"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.request_method", "POST"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.verify_certificates", "true"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.user_agent", "Another User of Agents"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.body", "Beepbeepbeep"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.headers.0.name", "Synthetic_transaction_1"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.headers.0.value", "batmantis is a mantis not a man"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.headers.1.name", "back_transaction_1"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.headers.1.value", "peeko"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.0.name", "My validation step 01"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.0.actual", "{{response.code}}"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.0.comparator", "equals"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.0.expected", "200"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.0.type", "assert_numeric"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.1.name", "02 My validation step"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.1.actual", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.1.comparator", "does_not_equal"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.1.expected", "11"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.1.type", "assert_string"),
				),
			},
			{
				ResourceName:      "synthetics_create_http_check_v2.http_v2_foo_check",
				ImportState:       true,
				ImportStateIdFunc: testAccStateIdFunc("synthetics_create_http_check_v2.http_v2_foo_check"),
				ImportStateVerify: true,
			},
			// Update It
			{
				Config: providerConfig + updatedHttpCheckV2Config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.#", "1"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.active", "false"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.frequency", "15"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.automatic_retries", "0"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.location_ids.0", "aws-us-west-2"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.name", "01-acceptance-updated-Terraform-HTTP-V2"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.type", "http"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.url", "https://www.duckduckgo.com"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.port", "8443"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.scheduling_strategy", "concurrent"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.custom_properties.0.key", "beepkey"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.custom_properties.0.value", "boopvalue"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.request_method", "PUT"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.verify_certificates", "false"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.user_agent", "Another User of Agents and snake oil"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.body", "boopboopboop"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.headers.0.name", "Synthetic_transaction_01"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.headers.0.value", "batmantis is a mantis not a man. Man."),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.headers.1.name", "back_transaction_01"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.headers.1.value", "peekoboot"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.0.name", "002 My validation step"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.0.actual", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.0.comparator", "matches"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.0.expected", "12221"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.0.type", "assert_string"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.1.name", "My validation step 001"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.1.actual", "{{response.code}}"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.1.comparator", "does_not_equal"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.1.expected", "400"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.validations.1.type", "assert_numeric"),
				),
			},
			{
				// SDKv2's flatmap state model cannot distinguish "port omitted"
				// from "port = 0" for a scalar TypeInt nested in a TypeSet block:
				// d.Set() backfills any missing key in a set element with the
				// schema's zero value. buildHttpV2Data still sends the API an
				// explicit null (see TestBuildHttpV2DataUsesNullPortWhenOmitted),
				// but the read-back state after removal is 0, not absent.
				Config: providerConfig + strings.Replace(updatedHttpCheckV2Config, "    port = 8443\n", "", 1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.port", "0"),
				),
			},
			// Remove one of the two headers (SYN-6879 / GitHub #73).
			{
				Config: providerConfig + httpCheckV2OneHeaderRemovedConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.headers.#", "1"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.headers.0.name", "back_transaction_01"),
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.headers.0.value", "peekoboot"),
				),
			},
			// Remove all remaining headers; the API must actually clear them,
			// not just accept a request that omits the field (SYN-6879 / GitHub #73).
			{
				Config: providerConfig + httpCheckV2AllHeadersRemovedConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("synthetics_create_http_check_v2.http_v2_foo_check", "test.0.headers.#", "0"),
				),
			},
		},
	})
}

func TestBuildHttpV2DataIncludesCertificateID(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceHttpCheckV2().Schema, map[string]interface{}{
		"test": []interface{}{map[string]interface{}{
			"name":                "api-example",
			"type":                "http",
			"url":                 "https://api.example.com/health",
			"active":              true,
			"frequency":           5,
			"automatic_retries":   0,
			"scheduling_strategy": "round_robin",
			"request_method":      "GET",
			"body":                "",
			"location_ids":        []interface{}{"aws-us-east-1"},
			"user_agent":          "",
			"verify_certificates": true,
			"headers":             []interface{}{},
			"validations":         []interface{}{},
			"custom_properties":   []interface{}{},
			"certificate_id":      123,
		}},
	})

	input := buildHttpV2Data(d)

	if input.Test.CertificateID == nil {
		t.Fatal("CertificateID is nil, want nullable int")
	}
	if input.Test.CertificateID.Value == nil {
		t.Fatal("CertificateID.Value is nil, want 123")
	}
	if *input.Test.CertificateID.Value != 123 {
		t.Fatalf("CertificateID.Value = %d, want 123", *input.Test.CertificateID.Value)
	}
}

func TestFlattenHttpV2ReadIncludesCertificateID(t *testing.T) {
	response := &sc2.HttpCheckV2ResponseWithNullablePort{}
	response.Test.CertificateID = sc2.NewNullableInt(123)

	flattened := flattenHttpV2Read(response)
	testBlock := flattened[0].(map[string]interface{})
	if got := testBlock["certificate_id"]; got != 123 {
		t.Fatalf("certificate_id = %#v, want 123", got)
	}
}

func TestFlattenHttpV2ReadResetsClearedCertificateIDInState(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceHttpCheckV2().Schema, map[string]interface{}{
		"test": []interface{}{map[string]interface{}{
			"name":                "api-example",
			"type":                "http",
			"url":                 "https://api.example.com/health",
			"active":              true,
			"frequency":           5,
			"automatic_retries":   0,
			"scheduling_strategy": "round_robin",
			"request_method":      "GET",
			"location_ids":        []interface{}{"aws-us-west-2"},
			"verify_certificates": true,
			"headers":             []interface{}{},
			"validations":         []interface{}{},
			"custom_properties":   []interface{}{},
			"certificate_id":      123,
		}},
	})

	response := &sc2.HttpCheckV2ResponseWithNullablePort{}
	response.Test.Name = "api-example"
	response.Test.Type = "http"
	response.Test.URL = "https://api.example.com/health"
	response.Test.Active = true
	response.Test.Frequency = 5
	response.Test.SchedulingStrategy = "round_robin"
	response.Test.RequestMethod = "GET"
	response.Test.LocationIds = []string{"aws-us-west-2"}
	response.Test.Verifycertificates = true

	if err := d.Set("test", flattenHttpV2Read(response)); err != nil {
		t.Fatalf("set flattened HTTP test: %s", err)
	}

	testBlock := d.Get("test").(*schema.Set).List()[0].(map[string]interface{})
	if got := testBlock["certificate_id"]; got != 0 {
		t.Fatalf("certificate_id = %#v, want 0", got)
	}
}

func TestBuildHttpV2UpdateClearsRemovedCertificateID(t *testing.T) {
	oldTest := map[string]interface{}{"certificate_id": 123}
	newTest := map[string]interface{}{}

	input := buildHttpV2CertificateIDForUpdate(oldTest, newTest)

	if input == nil {
		t.Fatal("certificate ID update is nil, want null value")
	}
	if input.Value != nil {
		t.Fatalf("certificate ID update value = %#v, want nil", *input.Value)
	}
}

func TestHTTPCheckV2CaptureLifecycle(t *testing.T) {
	if os.Getenv("SYNTHETICS_TEST_TERRAFORM_CLI") != "1" {
		t.Skip("set SYNTHETICS_TEST_TERRAFORM_CLI=1 to exercise Terraform CLI")
	}
	binary := os.Getenv("TF_ACC_TERRAFORM_PATH")
	if binary == "" {
		binary = "terraform"
	}
	path, err := exec.LookPath(binary)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TF_ACC_TERRAFORM_PATH", path)

	for _, test := range []struct {
		name, initialCapture, wireCapture, wantCapture string
		available, create                              bool
	}{
		{name: "import with capture unavailable", initialCapture: "true", wantCapture: "true"},
		{name: "rename imported visible Off", initialCapture: "false", wantCapture: "false", available: true},
		{name: "set visible capture Off", initialCapture: "true", wireCapture: "false", wantCapture: "false", available: true},
		{name: "set visible capture On", initialCapture: "false", wireCapture: "true", wantCapture: "true", available: true},
		{name: "omitted create uses API default", wantCapture: "true", available: true, create: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			const address = "synthetics_create_http_check_v2.check"
			const captureAttr = "test.0.capture_headers_and_bodies"
			var mu sync.Mutex
			name, capture, exists := "original", test.initialCapture == "true", !test.create
			writes := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()

				const collection = "/v2/synthetics/tests/http"
				if r.Method == http.MethodPost {
					if r.URL.Path != collection || exists || !test.create {
						http.Error(w, "unexpected create", http.StatusBadRequest)
						return
					}
				} else if r.URL.Path != collection+"/42" || !exists {
					http.NotFound(w, r)
					return
				}

				switch r.Method {
				case http.MethodGet:
				case http.MethodPost, http.MethodPut:
					var body struct {
						Test struct {
							Name    string          `json:"name"`
							Capture json.RawMessage `json:"captureHeadersAndBodies"`
						} `json:"test"`
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						http.Error(w, "invalid check", http.StatusBadRequest)
						return
					}
					if value := string(body.Test.Capture); value != test.wireCapture {
						t.Errorf("capture on %s = %q, want %q", r.Method, value, test.wireCapture)
						http.Error(w, "unexpected capture choice", http.StatusUnprocessableEntity)
						return
					}
					if r.Method == http.MethodPost {
						exists, capture = true, true
					}
					if body.Test.Capture != nil {
						capture = string(body.Test.Capture) == "true"
					}
					name = body.Test.Name
					writes++
					if r.Method == http.MethodPut {
						w.WriteHeader(http.StatusOK)
						return
					}
					w.WriteHeader(http.StatusCreated)
				case http.MethodDelete:
					exists = false
					w.WriteHeader(http.StatusNoContent)
					return
				default:
					http.Error(w, "unexpected method", http.StatusMethodNotAllowed)
					return
				}
				check := map[string]interface{}{
					"id": 42, "name": name, "type": "http", "url": "https://example.com",
					"requestMethod": "GET", "frequency": 5, "active": true,
					"locationIds": []string{"aws-us-east-1"}, "verifyCertificates": true,
					"schedulingStrategy": "round_robin", "createdAt": "2026-10-21T12:00:00Z",
				}
				if test.available {
					check["captureHeadersAndBodies"] = capture
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"test": check})
			}))
			defer server.Close()

			config := func(name, capture string) string {
				return fmt.Sprintf(`
provider "synthetics" {
  apikey = "fixture-token"
  realm  = "local"
  apiurl = %q
}

resource "synthetics_create_http_check_v2" "check" {
  test {
    name = %q
    %s
    active = true
    frequency = 5
    location_ids = ["aws-us-east-1"]
    request_method = "GET"
    url = "https://example.com"
    verify_certificates = true
  }
}
`, server.URL, name, capture)
			}

			var steps []resource.TestStep
			nextName, choice := "original", ""
			if !test.create {
				initial := config("original", "")
				steps = append(steps, resource.TestStep{
					Config: initial, ResourceName: address, ImportState: true, ImportStateId: "42", ImportStatePersist: true,
					ImportStateCheck: func(states []*terraform.InstanceState) error {
						if len(states) != 1 || states[0].ID != "42" || states[0].Attributes[captureAttr] != test.initialCapture {
							return fmt.Errorf("expected imported check 42 with capture %s, got %v", test.initialCapture, states)
						}
						return nil
					},
				}, resource.TestStep{Config: initial, PlanOnly: true})
				if test.wireCapture == "" {
					nextName = "renamed"
				} else {
					choice = "capture_headers_and_bodies = " + test.wireCapture
				}
			}
			steps = append(steps, resource.TestStep{
				Config: config(nextName, choice),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "id", "42"),
					resource.TestCheckResourceAttr(address, "test.0.name", nextName),
					resource.TestCheckResourceAttr(address, captureAttr, test.wantCapture),
				),
			})
			if test.wireCapture == "false" {
				steps = append(steps, resource.TestStep{ResourceName: address, ImportState: true, ImportStateVerify: true})
			}
			resource.UnitTest(t, resource.TestCase{
				ProviderFactories: map[string]func() (*schema.Provider, error){
					"synthetics": func() (*schema.Provider, error) { return Provider(), nil },
				},
				Steps: steps,
			})
			mu.Lock()
			defer mu.Unlock()
			if writes != 1 || fmt.Sprint(capture) != test.wantCapture {
				t.Errorf("got capture %t in %d writes, want %s in one write", capture, writes, test.wantCapture)
			}
		})
	}
}
