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
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	sc2 "github.com/splunk/syntheticsclient/v3/syntheticsclientv2"
)

const newApiCheckV2Config = `
resource "synthetics_create_api_check_v2" "api_v2_foo_check" {
	provider = synthetics.synthetics
	test {
		active = true
		device_id = 1  
		frequency = 5
		location_ids = ["aws-us-east-1"]
		name = "2 Terraform-Api V2 Acceptance Checkaroo"
		scheduling_strategy = "round_robin"
		automatic_retries = 1
		custom_properties {
			key = "key"
			value = "value"
		}
		requests {
			configuration {
				name = "Get products"
				body = "\\'{\"alert_name\":\"the service is down\",\"url\":\"https://foo.com/bar\"}\\'\n"
				headers = {
					"Accept": "application/json"
					"x-foo": "bar-foo"
				}
				request_method = "GET"
				url = "https://dummyjson.com/products"
			}
			setup {
				name = "Extract from response body 01"
				type = "extract_json"
				source = "{{response.body}}"
				extractor = "extractosd"
				variable = "extractsetupvar"
			}
			setup {
				name = "Save Response Body 02"
				type = "save"
				value = "{{response.body}}"
				variable = "savesetupvar"
			}
			validations {
				name = "My assert validation step 01"
				actual = "{{response.code}}"
				comparator = "equals"
				expected = 200
				type = "assert_numeric"
			}
			validations {
				name = "Save response body 02"
				type = "save"
				value = "{{response.body}}"
				variable = "saverespvar"
			}
		}
		requests {
			configuration {
				name = "What about 2nd Get products?"
				body = "\\'{\"bad_alert\":\"the service is over\",\"url\":\"https://foo2.com/bar\"}\\'\n"
				headers = {
					"x-foo": "bar2-foo1"
				}
				request_method = "GET"
				url = "https://dummyjson.com/products1"
			}
			setup {
				name = "Extract from response body 01-02"
				type = "extract_json"
				source = "{{response.body}}"
				extractor = "extractosd"
				variable = "extractsetupvar"
			}
			setup {
				name = "Save Response Body 02-02"
				type = "save"
				value = "{{response.body}}"
				variable = "savesetupvar"
			}
			validations {
				name = "My Assert validation step 01-02"
				actual = "{{response.code}}"
				comparator = "equals"
				expected = 200
				type = "assert_numeric"
			}
			validations {
				name = "Save response body 02-02"
				type = "save"
				value = "{{response.body}}"
				variable = "saverespvar"
			}
		}
	}
}
`

const updatedApiCheckV2Config = `
resource "synthetics_create_api_check_v2" "api_v2_foo_check" {
	provider = synthetics.synthetics
	test {
		active = false
		device_id = 2  
		frequency = 15
		location_ids = ["aws-us-west-2"]
		name = "2 Terraform-Api V2 Acceptance Checkaroo Updated"
		scheduling_strategy = "concurrent"
		automatic_retries = 0
		custom_properties {
			key = "beepkey"
			value = "boopvalue"
		}
		requests {
			configuration {
				name = "Get productz"
				body = "\\'{\"alert_name\":\"the service is down\",\"url\":\"https://foo.com/bar\"}\\'\n"
				headers = {
					"Accept": "application/xml"
					"x-foo": "bar-food"
				}
				request_method = "POST"
				url = "https://dummyjson.com/products2"
			}
			setup {
				name = "Save Response Body 02"
				type = "save"
				value = "{{response.body}}"
				variable = "savesetupvar"
			}
			setup {
				name = "Extract from response body updated 01"
				type = "extract_json"
				source = "{{response.body}}"
				extractor = "extractosd-updated"
				variable = "extractsetupvar-updated"
			}
			validations {
				name = "Save response body 02"
				type = "save"
				value = "{{response.body}}"
				variable = "saverespvar"
			}
			validations {
				name = "My assert validation step 01"
				actual = "{{response.code}}"
				comparator = "equals"
				expected = 200
				type = "assert_numeric"
			}
		}
		requests {
			configuration {
				body = "\\'{\"super_alert\":\"the service is over\",\"url\":\"https://foo2.com/bar\"}\\'\n"
				headers = {
					"x-foo": "bar2-foo1"
				}
				name = "What about 2nd Get elevensies?"
				request_method = "GET"
				url = "https://dummyjson.com/products4"
			}
			setup {
				name = "Save Response Body 02"
				type = "save"
				value = "{{response.body}}"
				variable = "savesetupvar"
			}
			setup {
				name = "Extract from response body 01"
				type = "extract_json"
				source = "{{response.body}}"
				extractor = "extractosd"
				variable = "extractsetupvar"
			}
			validations {
				name = "Save response body 02"
				type = "save"
				value = "{{response.body}}"
				variable = "saverespvar"
			}
			validations {
				name = "My Assert validation step 01"
				actual = "{{response.code}}"
				comparator = "equals"
				expected = 200
				type = "assert_numeric"
			}
		}
	}
}
`

func TestAccCreateUpdateApiCheckV2(t *testing.T) {

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			// Create It
			{
				Config: providerConfig + newApiCheckV2Config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.#", "1"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.active", "true"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.device_id", "1"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.frequency", "5"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.automatic_retries", "1"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.location_ids.0", "aws-us-east-1"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.name", "2 Terraform-Api V2 Acceptance Checkaroo"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.scheduling_strategy", "round_robin"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.custom_properties.0.key", "key"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.custom_properties.0.value", "value"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.name", "Get products"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.body", "\\'{\"alert_name\":\"the service is down\",\"url\":\"https://foo.com/bar\"}\\'\n"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.headers.Accept", "application/json"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.headers.x-foo", "bar-foo"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.headers.%", "2"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.request_method", "GET"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.url", "https://dummyjson.com/products"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.0.name", "Extract from response body 01"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.0.type", "extract_json"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.0.source", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.0.extractor", "extractosd"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.0.variable", "extractsetupvar"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.1.name", "Save Response Body 02"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.1.type", "save"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.1.value", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.1.variable", "savesetupvar"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.0.name", "My assert validation step 01"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.0.actual", "{{response.code}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.0.comparator", "equals"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.0.expected", "200"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.0.type", "assert_numeric"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.1.name", "Save response body 02"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.1.type", "save"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.1.value", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.1.variable", "saverespvar"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.configuration.0.name", "What about 2nd Get products?"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.configuration.0.body", "\\'{\"bad_alert\":\"the service is over\",\"url\":\"https://foo2.com/bar\"}\\'\n"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.configuration.0.headers.x-foo", "bar2-foo1"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.configuration.0.headers.%", "1"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.configuration.0.request_method", "GET"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.configuration.0.url", "https://dummyjson.com/products1"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.0.name", "Extract from response body 01-02"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.0.type", "extract_json"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.0.source", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.0.extractor", "extractosd"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.0.variable", "extractsetupvar"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.1.name", "Save Response Body 02-02"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.1.type", "save"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.1.value", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.1.variable", "savesetupvar"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.0.name", "My Assert validation step 01-02"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.0.actual", "{{response.code}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.0.comparator", "equals"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.0.expected", "200"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.0.type", "assert_numeric"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.1.name", "Save response body 02-02"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.1.type", "save"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.1.value", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.1.variable", "saverespvar"),
				),
			},
			// grab state
			{
				ResourceName:      "synthetics_create_api_check_v2.api_v2_foo_check",
				ImportState:       true,
				ImportStateIdFunc: testAccStateIdFunc("synthetics_create_api_check_v2.api_v2_foo_check"),
				ImportStateVerify: true,
			},
			// Update It
			{
				Config: providerConfig + updatedApiCheckV2Config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.#", "1"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.active", "false"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.device_id", "2"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.frequency", "15"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.automatic_retries", "0"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.location_ids.0", "aws-us-west-2"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.name", "2 Terraform-Api V2 Acceptance Checkaroo Updated"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.scheduling_strategy", "concurrent"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.custom_properties.0.key", "beepkey"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.custom_properties.0.value", "boopvalue"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.name", "Get productz"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.body", "\\'{\"alert_name\":\"the service is down\",\"url\":\"https://foo.com/bar\"}\\'\n"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.headers.Accept", "application/xml"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.headers.x-foo", "bar-food"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.headers.%", "2"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.request_method", "POST"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.configuration.0.url", "https://dummyjson.com/products2"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.0.name", "Save Response Body 02"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.0.type", "save"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.0.value", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.0.variable", "savesetupvar"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.1.name", "Extract from response body updated 01"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.1.type", "extract_json"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.1.source", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.1.extractor", "extractosd-updated"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.setup.1.variable", "extractsetupvar-updated"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.0.name", "Save response body 02"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.0.type", "save"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.0.value", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.0.variable", "saverespvar"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.1.name", "My assert validation step 01"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.1.actual", "{{response.code}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.1.comparator", "equals"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.1.expected", "200"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.0.validations.1.type", "assert_numeric"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.configuration.0.name", "What about 2nd Get elevensies?"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.configuration.0.body", "\\'{\"super_alert\":\"the service is over\",\"url\":\"https://foo2.com/bar\"}\\'\n"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.configuration.0.headers.x-foo", "bar2-foo1"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.configuration.0.headers.%", "1"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.configuration.0.request_method", "GET"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.configuration.0.url", "https://dummyjson.com/products4"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.0.name", "Save Response Body 02"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.0.type", "save"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.0.value", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.0.variable", "savesetupvar"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.1.name", "Extract from response body 01"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.1.type", "extract_json"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.1.source", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.1.extractor", "extractosd"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.setup.1.variable", "extractsetupvar"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.0.name", "Save response body 02"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.0.type", "save"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.0.value", "{{response.body}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.0.variable", "saverespvar"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.1.name", "My Assert validation step 01"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.1.actual", "{{response.code}}"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.1.comparator", "equals"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.1.expected", "200"),
					resource.TestCheckResourceAttr("synthetics_create_api_check_v2.api_v2_foo_check", "test.0.requests.1.validations.1.type", "assert_numeric"),
				),
			},
		},
	})
}

func TestBuildAPIRequestConfigurationIncludesCertificateID(t *testing.T) {
	configuration := []interface{}{map[string]interface{}{
		"body":           "",
		"headers":        map[string]interface{}{},
		"name":           "Health",
		"request_method": "GET",
		"url":            "https://api.example.com/health",
		"certificate_id": 123,
	}}

	result := buildConfigurationData(configuration)

	if result.CertificateID == nil {
		t.Fatal("CertificateID is nil, want nullable int")
	}
	if result.CertificateID.Value == nil {
		t.Fatal("CertificateID.Value is nil, want 123")
	}
	if *result.CertificateID.Value != 123 {
		t.Fatalf("CertificateID.Value = %d, want 123", *result.CertificateID.Value)
	}
}

func TestFlattenAPIRequestConfigurationIncludesCertificateID(t *testing.T) {
	flattened := flattenConfigurationData(&sc2.Configuration{
		Name:          "Health",
		RequestMethod: "GET",
		URL:           "https://api.example.com/health",
		CertificateID: sc2.NewNullableInt(123),
	})

	block := flattened[0].(map[string]interface{})
	if got := block["certificate_id"]; got != 123 {
		t.Fatalf("certificate_id = %#v, want 123", got)
	}
}

func TestAPISetupConcealLifecycle(t *testing.T) {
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
		name, choice     string
		importRemoteTrue bool
	}{
		{name: "omitted"}, {name: "explicit false", choice: "false"}, {name: "explicit true", choice: "true"}, {name: "omitted replaces remote true", importRemoteTrue: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			const address = "synthetics_create_api_check_v2.check"
			const attr = "test.0.requests.0.setup.0.conceal_value"
			var mu sync.Mutex
			exists := test.importRemoteTrue
			writes := 0
			var wireChoices []string
			check := map[string]interface{}{"id": 42, "name": "original", "active": true, "deviceId": 1, "frequency": 5, "locationIds": []string{"aws-us-east-1"}, "schedulingStrategy": "round_robin", "automaticRetries": 0, "requests": []interface{}{map[string]interface{}{"configuration": map[string]interface{}{"name": "request", "url": "https://example.com", "requestMethod": "GET"}, "setup": []interface{}{map[string]interface{}{"name": "save", "type": "save", "value": "sample", "variable": "saved", "concealValue": true}}, "validations": []interface{}{}}}}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				if r.URL.Path == "/v2/synthetics/devices" && r.Method == http.MethodGet {
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"devices": []interface{}{map[string]interface{}{"id": 1, "name": "Desktop"}}})
					return
				}
				const collection = "/v2/synthetics/v2/tests/api"
				if r.Method == http.MethodPost {
					if r.URL.Path != collection || exists {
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
						Test map[string]interface{} `json:"test"`
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						http.Error(w, "invalid body", http.StatusBadRequest)
						return
					}
					requests := body.Test["requests"].([]interface{})
					setup := requests[0].(map[string]interface{})["setup"].([]interface{})[0].(map[string]interface{})
					value, present := setup["concealValue"]
					choice := ""
					if present {
						choice = fmt.Sprint(value)
					}
					wireChoices = append(wireChoices, choice)
					// The API replaces the requests array on update.
					check = body.Test
					check["id"] = 42
					exists = true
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
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"test": check})
			}))
			defer server.Close()
			config := func(name, choice string) string {
				option := ""
				if choice != "" {
					option = "conceal_value = " + choice
				}
				return fmt.Sprintf(`
provider "synthetics" {
 apikey = "fixture-token"
 realm = "local"
 apiurl = %q
}
resource "synthetics_create_api_check_v2" "check" {
 test {
  name = %q
  active = true
  device_id = 1
  frequency = 5
  location_ids = ["aws-us-east-1"]
  scheduling_strategy = "round_robin"
  requests {
   configuration {
    name = "request"
    request_method = "GET"
    url = "https://example.com"
   }
   setup {
    name = "save"
    type = "save"
    value = "sample"
    variable = "saved"
    %s
   }
  }
 }
}
data "synthetics_api_v2_check" "saved" {
 depends_on = [synthetics_create_api_check_v2.check]
 test { id = tonumber(synthetics_create_api_check_v2.check.id) }
}
`, server.URL, name, option)
			}
			checks := func(want string) resource.TestCheckFunc {
				return resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "id", "42"), resource.TestCheckResourceAttr(address, attr, want),
					resource.TestCheckResourceAttr("data.synthetics_api_v2_check.saved", attr, want),
				)
			}
			want := test.choice
			if want == "" {
				want = "false"
			}
			initial := config("original", test.choice)
			var steps []resource.TestStep
			expectedWires := []string{}
			if test.importRemoteTrue {
				steps = append(steps, resource.TestStep{Config: initial, ResourceName: address, ImportState: true, ImportStateId: "42", ImportStatePersist: true})
			} else {
				steps = append(steps, resource.TestStep{Config: initial, Check: checks(want)}, resource.TestStep{Config: initial, PlanOnly: true})
				expectedWires = append(expectedWires, test.choice)
			}
			renamed := config("renamed", test.choice)
			steps = append(steps, resource.TestStep{Config: renamed, Check: checks(want)}, resource.TestStep{Config: renamed, PlanOnly: true})
			expectedWires = append(expectedWires, test.choice)
			finalConfig := renamed
			if test.choice != "" {
				next := "true"
				if test.choice == "true" {
					next = "false"
				}
				finalConfig = config("renamed", next)
				steps = append(steps, resource.TestStep{Config: finalConfig, Check: checks(next)}, resource.TestStep{Config: finalConfig, PlanOnly: true})
				expectedWires = append(expectedWires, next)
			}
			steps = append(steps, resource.TestStep{ResourceName: address, ImportState: true, ImportStateVerify: true}, resource.TestStep{Config: finalConfig, PlanOnly: true})
			resource.UnitTest(t, resource.TestCase{ProviderFactories: map[string]func() (*schema.Provider, error){"synthetics": func() (*schema.Provider, error) { return Provider(), nil }}, Steps: steps})
			mu.Lock()
			defer mu.Unlock()
			if fmt.Sprint(wireChoices) != fmt.Sprint(expectedWires) || writes != len(expectedWires) {
				t.Errorf("wire choices=%q in %d writes; want %q", wireChoices, writes, expectedWires)
			}
		})
	}
}
