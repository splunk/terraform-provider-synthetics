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

package syntheticsclientv2

import (
	"encoding/json"
	"time"
)

// Common and shared struct models used for more complex requests
type NullableString struct {
	Value *string
}

func NewNullableString(value string) *NullableString {
	return &NullableString{Value: &value}
}

func NewNullString() *NullableString {
	return &NullableString{}
}

func (n NullableString) MarshalJSON() ([]byte, error) {
	if n.Value == nil {
		return []byte("null"), nil
	}

	return json.Marshal(*n.Value)
}

func (n *NullableString) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		n.Value = nil
		return nil
	}

	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	n.Value = &value
	return nil
}

type NullableInt struct {
	Value *int
}

func NewNullableInt(value int) *NullableInt {
	return &NullableInt{Value: &value}
}

func NewNullInt() *NullableInt {
	return &NullableInt{}
}

func (n NullableInt) MarshalJSON() ([]byte, error) {
	if n.Value == nil {
		return []byte("null"), nil
	}

	return json.Marshal(*n.Value)
}

func (n *NullableInt) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		n.Value = nil
		return nil
	}

	var value int
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	n.Value = &value
	return nil
}

type Networkconnection struct {
	Description       string `json:"description,omitempty"`
	Downloadbandwidth int    `json:"downloadBandwidth,omitempty"`
	Latency           int    `json:"latency,omitempty"`
	Packetloss        int    `json:"packetLoss,omitempty"`
	Uploadbandwidth   int    `json:"uploadBandwidth,omitempty"`
}

type Advancedsettings struct {
	Authentication            *Authentication  `json:"authentication"`
	Cookiesv2                 []Cookiesv2      `json:"cookies"`
	BrowserHeaders            []BrowserHeaders `json:"headers"`
	HostOverrides             []HostOverrides  `json:"hostOverrides"`
	UserAgent                 *string          `json:"userAgent"`
	CollectInteractiveMetrics bool             `json:"collectInteractiveMetrics"`
	Verifycertificates        bool             `json:"verifyCertificates"`
	ChromeFlags               []ChromeFlag     `json:"chromeFlags"`
	ExcludedFiles             []ExcludedFile   `json:"excludedFiles"`
	CertificateIDs            []int            `json:"certificateIds,omitempty"`
}

type ChromeFlag struct {
	Name  string  `json:"name"`
	Value *string `json:"value,omitempty"`
}

type ChromeFlagOption struct {
	Name         string `json:"name"`
	Label        string `json:"label"`
	Description  string `json:"description"`
	AcceptsValue bool   `json:"acceptsValue"`
}

type ChromeFlagsResponse struct {
	ChromeFlags []ChromeFlagOption `json:"chromeFlags"`
}

type ExcludedFileTypesResponse struct {
	ExcludedFileTypes []string `json:"excludedFileTypes"`
}

type Authentication struct {
	Password string `json:"password,omitempty"`
	Username string `json:"username,omitempty"`
}

type Cookiesv2 struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Domain string `json:"domain,omitempty"`
	Path   string `json:"path,omitempty"`
}

type BrowserHeaders struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Domain string `json:"domain,omitempty"`
}

type HostOverrides struct {
	Source         string `json:"source"`
	Target         string `json:"target"`
	KeepHostHeader bool   `json:"keepHostHeader"`
}

type ExcludedFile struct {
	Type  string `json:"type"`
	Regex string `json:"regex,omitempty"`
}

type Transactions struct {
	Name    string    `json:"name"`
	StepsV2 []StepsV2 `json:"steps"`
}

type BusinessTransactions struct {
	Name    string    `json:"name"`
	StepsV2 []StepsV2 `json:"steps"`
}

// Selector is a v2 browser step element locator (type + value).
type Selector struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type StepsV2 struct {
	Name                     string     `json:"name"`
	Type                     string     `json:"type"`
	URL                      string     `json:"url,omitempty"`
	Action                   string     `json:"action,omitempty"`
	WaitForNav               bool       `json:"waitForNav"`
	WaitForNavTimeout        int        `json:"waitForNavTimeout,omitempty"`
	WaitForNavTimeoutDefault bool       `json:"waitForNavTimeoutDefault,omitempty"`
	MaxWaitTime              int        `json:"maxWaitTime,omitempty"`
	MaxWaitTimeDefault       bool       `json:"maxWaitTimeDefault,omitempty"`
	Selectors                []Selector `json:"selectors,omitempty"`
	OptionSelectorType       string     `json:"optionSelectorType,omitempty"`
	OptionSelector           string     `json:"optionSelector,omitempty"`
	VariableName             string     `json:"variableName,omitempty"`
	Value                    string     `json:"value,omitempty"`
	Options                  Options    `json:"options,omitempty"`
	Duration                 int        `json:"duration,omitempty"`
}

type Options struct {
	URL string `json:"url,omitempty"`
}

type Device struct {
	ID                int    `json:"id,omitempty"`
	Label             string `json:"label,omitempty"`
	UserAgent         string `json:"userAgent,omitempty"`
	Networkconnection `json:"networkConnection,omitempty"`
	Viewportheight    int `json:"viewportHeight"`
	Viewportwidth     int `json:"viewportWidth"`
}

type Requests struct {
	Configuration `json:"configuration,omitempty"`
	Setup         []Setup       `json:"setup"`
	Validations   []Validations `json:"validations"`
}

type Configuration struct {
	Body          string `json:"body"`
	Headers       `json:"headers"`
	Name          string       `json:"name"`
	RequestMethod string       `json:"requestMethod,omitempty"`
	URL           string       `json:"url,omitempty"`
	CertificateID *NullableInt `json:"certificateId,omitempty"`
}

type Headers map[string]interface{}

type Setup struct {
	ConcealValue *bool  `json:"concealValue,omitempty"`
	Extractor    string `json:"extractor,omitempty"`
	Name         string `json:"name,omitempty"`
	Source       string `json:"source,omitempty"`
	Type         string `json:"type,omitempty"`
	Variable     string `json:"variable,omitempty"`
	Code         string `json:"code,omitempty"`
	Value        string `json:"value,omitempty"`
}

type Validations struct {
	Actual     string `json:"actual,omitempty"`
	Comparator string `json:"comparator,omitempty"`
	Expected   string `json:"expected,omitempty"`
	Extractor  string `json:"extractor,omitempty"`
	Name       string `json:"name,omitempty"`
	Source     string `json:"source,omitempty"`
	Type       string `json:"type,omitempty"`
	Variable   string `json:"variable,omitempty"`
	Code       string `json:"code,omitempty"`
	Value      string `json:"value,omitempty"`
}

type Tests []struct {
	Active             bool               `json:"active"`
	Createdat          time.Time          `json:"createdAt"`
	Frequency          int                `json:"frequency"`
	ID                 int                `json:"id"`
	Locationids        []string           `json:"locationIds"`
	Name               string             `json:"name"`
	Schedulingstrategy string             `json:"schedulingStrategy"`
	Type               string             `json:"type"`
	Updatedat          time.Time          `json:"updatedAt"`
	Customproperties   []CustomProperties `json:"customProperties"`
	Lastrunstatus      string             `json:"lastRunStatus"`
	Lastrunat          time.Time          `json:"lastRunAt"`
	Automaticretries   int                `json:"automaticRetries"`
	Createdby          string             `json:"createdBy"`
	Updatedby          string             `json:"updatedBy"`
}

type GetChecksV2Options struct {
	TestType           string             `json:"testType"`
	PerPage            int                `json:"perPage"`
	Page               int                `json:"page"`
	Search             string             `json:"search"`
	OrderBy            string             `json:"orderBy"`
	Active             *bool              `json:"active"`
	CustomProperties   []CustomProperties `json:"customProperties"`
	Frequencies        []int              `json:"frequencies"`
	LastRunStatus      []string           `json:"lastRunStatus"`
	LocationIds        []string           `json:"locationIds"`
	SchedulingStrategy string             `json:"schedulingStrategy"`
	TestTypes          []string           `json:"testTypes"`
}

type GetDowntimeConfigurationsV2Options struct {
	PerPage int      `json:"perPage"`
	Page    int      `json:"page"`
	Search  string   `json:"search"`
	OrderBy string   `json:"orderBy"`
	Rule    []string `json:"rule"`
	Status  []string `json:"status"`
}

type Errors []struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

type HttpHeaders struct {
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
}

type Variable struct {
	Createdat   time.Time `json:"createdAt,omitempty"`
	Description string    `json:"description,omitempty"`
	ID          int       `json:"id,omitempty"`
	Name        string    `json:"name"`
	Secret      bool      `json:"secret"`
	Updatedat   time.Time `json:"updatedAt,omitempty"`
	Value       string    `json:"value"`
}

type TotpVariable struct {
	CreatedAt   time.Time `json:"createdAt"`
	CreatedBy   string    `json:"createdBy"`
	Description string    `json:"description"`
	Digits      int       `json:"digits"`
	HmacDigest  string    `json:"hmacDigest"`
	ID          int       `json:"id"`
	Interval    int       `json:"interval"`
	Name        string    `json:"name"`
	Secret      string    `json:"secret"`
	UpdatedAt   time.Time `json:"updatedAt"`
	UpdatedBy   string    `json:"updatedBy"`
}

type TotpVariableInput struct {
	Description string `json:"description"`
	Digits      int    `json:"digits"`
	HmacDigest  string `json:"hmacDigest"`
	Interval    int    `json:"interval"`
	Name        string `json:"name"`
	Secret      string `json:"secret"`
}

type TotpVariableUpdateInput struct {
	Description *string `json:"description,omitempty"`
	Digits      *int    `json:"digits,omitempty"`
	HmacDigest  *string `json:"hmacDigest,omitempty"`
	Interval    *int    `json:"interval,omitempty"`
	Secret      *string `json:"secret,omitempty"`
}

type DowntimeConfiguration struct {
	Createdat      time.Time   `json:"createdAt,omitempty"`
	Description    string      `json:"description,omitempty"`
	ID             int         `json:"id,omitempty"`
	Name           string      `json:"name"`
	Updatedat      time.Time   `json:"updatedAt,omitempty"`
	Rule           string      `json:"rule"`
	Starttime      time.Time   `json:"startTime"`
	Endtime        time.Time   `json:"endTime"`
	Status         string      `json:"status,omitempty"`
	Testsupdatedat time.Time   `json:"testsUpdatedAt,omitempty"`
	Testcount      int         `json:"testCount,omitempty"`
	Testids        []int       `json:"testIds,omitempty"`
	Recurrence     *Recurrence `json:"recurrence"`
	Timezone       *string     `json:"timezone,omitempty"`
}

type DeleteCheck struct {
	Result  string `json:"result"`
	Message string `json:"message"`
	Errors  Errors `json:"errors"`
}

type Location struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Default bool   `json:"default"`
	Type    string `json:"type,omitempty"`
	Country string `json:"country,omitempty"`
}

type Meta struct {
	ActiveTestIds []int `json:"activeTestIds"`
	PausedTestIds []int `json:"pausedTestIds"`
}

type DevicesV2Response struct {
	Devices []Device `json:"devices"`
}

type DowntimeConfigurationV2Response struct {
	DowntimeConfiguration `json:"downtimeConfiguration"`
}

type DowntimeConfigurationV2Input struct {
	DowntimeConfiguration `json:"downtimeConfiguration"`
}

type DowntimeConfigurationsV2Response struct {
	Page                   int                     `json:"nextPageLink"`
	Pagelimt               int                     `json:"perPage"`
	Totalcount             int                     `json:"totalCount"`
	Downtimeconfigurations []DowntimeConfiguration `json:"downtimeConfigurations"`
}

type VariableV2Response struct {
	Variable `json:"variable"`
}

type VariableV2Input struct {
	Variable `json:"variable"`
}

type VariablesV2Response struct {
	Variable []Variable `json:"variables"`
}

type TotpVariableV2Input struct {
	Totp TotpVariableInput `json:"totp"`
}

type TotpVariableV2UpdateInput struct {
	Totp TotpVariableUpdateInput `json:"totp"`
}

type TotpVariableV2Response struct {
	Totp TotpVariable `json:"totp"`
}

type TotpVariablesV2Response struct {
	Totps []TotpVariable `json:"totps"`
}

type LocationsV2Response struct {
	Location           []Location `json:"locations"`
	DefaultLocationIds []string   `json:"defaultLocationIds"`
}

type LocationV2Response struct {
	Location `json:"location"`
	Meta     `json:"meta"`
}

type LocationV2Input struct {
	Location `json:"location"`
}

type ChecksV2Response struct {
	Nextpagelink int `json:"nextPageLink"`
	Perpage      int `json:"perPage"`
	Tests        `json:"tests"`
	Totalcount   int `json:"totalCount"`
}

type CaCertificate struct {
	ID            int       `json:"id,omitempty"`
	Name          string    `json:"name"`
	Description   string    `json:"description,omitempty"`
	Content       string    `json:"content,omitempty"`
	FileExtension string    `json:"fileExtension,omitempty"`
	Filename      string    `json:"filename,omitempty"`
	ExpiresAt     time.Time `json:"expiresAt,omitempty"`
	CreatedAt     time.Time `json:"createdAt,omitempty"`
	CreatedBy     string    `json:"createdBy,omitempty"`
	UpdatedAt     time.Time `json:"updatedAt,omitempty"`
	UpdatedBy     string    `json:"updatedBy,omitempty"`
}

type CaCertificateInput struct {
	Name          string `json:"name,omitempty"`
	Description   string `json:"description,omitempty"`
	Content       string `json:"content,omitempty"`
	FileExtension string `json:"fileExtension,omitempty"`
	Filename      string `json:"filename,omitempty"`
}

type CaCertificateUpdateInput struct {
	Description   *string `json:"description,omitempty"`
	Content       *string `json:"content,omitempty"`
	FileExtension *string `json:"fileExtension,omitempty"`
	Filename      *string `json:"filename,omitempty"`
}

type CaCertificateV2Input struct {
	CaCert CaCertificateInput `json:"cacert"`
}

type CaCertificateV2UpdateInput struct {
	CaCert CaCertificateUpdateInput `json:"cacert"`
}

type CaCertificateV2Response struct {
	CaCert CaCertificate `json:"cacert"`
}

type CaCertificatesV2Response struct {
	CaCerts []CaCertificate `json:"cacerts"`
}

type ClientCertificateKey struct {
	ID            int       `json:"id,omitempty"`
	Content       string    `json:"content,omitempty"`
	Filename      string    `json:"filename,omitempty"`
	FileExtension string    `json:"fileExtension,omitempty"`
	CreatedAt     time.Time `json:"createdAt,omitempty"`
	CreatedBy     string    `json:"createdBy,omitempty"`
	UpdatedAt     time.Time `json:"updatedAt,omitempty"`
	UpdatedBy     string    `json:"updatedBy,omitempty"`
}

type ClientCertificatePrivateKey struct {
	ID            int       `json:"id,omitempty"`
	Content       string    `json:"content,omitempty"`
	Filename      string    `json:"filename,omitempty"`
	FileExtension string    `json:"fileExtension,omitempty"`
	Password      string    `json:"password,omitempty"`
	CreatedAt     time.Time `json:"createdAt,omitempty"`
	CreatedBy     string    `json:"createdBy,omitempty"`
	UpdatedAt     time.Time `json:"updatedAt,omitempty"`
	UpdatedBy     string    `json:"updatedBy,omitempty"`
}

type ClientCertificateKeyInput struct {
	Content       string `json:"content"`
	Filename      string `json:"filename"`
	FileExtension string `json:"fileExtension"`
}

type ClientCertificatePrivateKeyInput struct {
	Content       string `json:"content"`
	Filename      string `json:"filename"`
	FileExtension string `json:"fileExtension"`
	Password      string `json:"password,omitempty"`
}

type ClientCertificate struct {
	ID          int                         `json:"id,omitempty"`
	Name        string                      `json:"name,omitempty"`
	Description string                      `json:"description,omitempty"`
	Domain      string                      `json:"domain,omitempty"`
	ExpiresAt   time.Time                   `json:"expiresAt,omitempty"`
	CreatedAt   time.Time                   `json:"createdAt,omitempty"`
	CreatedBy   string                      `json:"createdBy,omitempty"`
	UpdatedAt   time.Time                   `json:"updatedAt,omitempty"`
	UpdatedBy   string                      `json:"updatedBy,omitempty"`
	PublicKey   ClientCertificateKey        `json:"publicKey,omitempty"`
	PrivateKey  ClientCertificatePrivateKey `json:"privateKey,omitempty"`
}

type ClientCertificateInput struct {
	Name        string                           `json:"name"`
	Description string                           `json:"description,omitempty"`
	Domain      string                           `json:"domain"`
	PublicKey   ClientCertificateKeyInput        `json:"publicKey"`
	PrivateKey  ClientCertificatePrivateKeyInput `json:"privateKey"`
}

type ClientCertificateUpdateInput struct {
	Description *string                           `json:"description,omitempty"`
	Domain      *string                           `json:"domain,omitempty"`
	PublicKey   *ClientCertificateKeyInput        `json:"publicKey,omitempty"`
	PrivateKey  *ClientCertificatePrivateKeyInput `json:"privateKey,omitempty"`
}

type ClientCertificateV2Input struct {
	Certificate ClientCertificateInput `json:"certificate"`
}

type ClientCertificateV2UpdateInput struct {
	Certificate ClientCertificateUpdateInput `json:"certificate"`
}

type ClientCertificateV2Response struct {
	Certificate ClientCertificate `json:"certificate"`
}

type ClientCertificatesV2Response struct {
	Certificates []ClientCertificate `json:"certificates"`
}

type SslCheckV2Response struct {
	Test struct {
		ID                            int                `json:"id,omitempty"`
		Name                          string             `json:"name,omitempty"`
		Active                        bool               `json:"active"`
		Frequency                     int                `json:"frequency,omitempty"`
		SchedulingStrategy            string             `json:"schedulingStrategy,omitempty"`
		CreatedAt                     time.Time          `json:"createdAt,omitempty"`
		UpdatedAt                     time.Time          `json:"updatedAt,omitempty"`
		LocationIds                   []string           `json:"locationIds,omitempty"`
		Type                          string             `json:"type,omitempty"`
		Host                          string             `json:"host,omitempty"`
		Port                          int                `json:"port,omitempty"`
		ServerName                    *string            `json:"serverName,omitempty"`
		AllowSelfSigned               bool               `json:"allowSelfSigned"`
		AllowUntrustedRoot            bool               `json:"allowUntrustedRoot"`
		CaCertificateID               *int               `json:"caCertificateId"`
		Validations                   []Validations      `json:"validations"`
		Customproperties              []CustomProperties `json:"customProperties"`
		Lastrunstatus                 string             `json:"lastRunStatus"`
		Lastrunat                     time.Time          `json:"lastRunAt"`
		LastRunCoreMetricsPublishedAt time.Time          `json:"lastRunCoreMetricsPublishedAt"`
		LastRunLocationId             string             `json:"lastRunLocationId"`
		LastRunId                     string             `json:"lastRunId"`
		Automaticretries              int                `json:"automaticRetries"`
		Createdby                     string             `json:"createdBy"`
		Updatedby                     string             `json:"updatedBy"`
	} `json:"test"`
}

type SslCheckV2Input struct {
	Test struct {
		Name               string             `json:"name"`
		LocationIds        []string           `json:"locationIds"`
		Frequency          int                `json:"frequency"`
		SchedulingStrategy string             `json:"schedulingStrategy"`
		Active             bool               `json:"active"`
		Customproperties   []CustomProperties `json:"customProperties"`
		Automaticretries   int                `json:"automaticRetries"`
		Host               string             `json:"host"`
		Port               int                `json:"port"`
		ServerName         *string            `json:"serverName"`
		AllowSelfSigned    bool               `json:"allowSelfSigned"`
		AllowUntrustedRoot bool               `json:"allowUntrustedRoot"`
		CaCertificateID    *int               `json:"caCertificateId"`
		Validations        []Validations      `json:"validations"`
	} `json:"test"`
}

type SslCheckV2UpdateInput struct {
	Test struct {
		Name               *string             `json:"name,omitempty"`
		LocationIds        *[]string           `json:"locationIds,omitempty"`
		Frequency          *int                `json:"frequency,omitempty"`
		SchedulingStrategy *string             `json:"schedulingStrategy,omitempty"`
		Active             *bool               `json:"active,omitempty"`
		Customproperties   *[]CustomProperties `json:"customProperties,omitempty"`
		Automaticretries   *int                `json:"automaticRetries,omitempty"`
		Host               *string             `json:"host,omitempty"`
		Port               *int                `json:"port,omitempty"`
		ServerName         *NullableString     `json:"serverName,omitempty"`
		AllowSelfSigned    *bool               `json:"allowSelfSigned,omitempty"`
		AllowUntrustedRoot *bool               `json:"allowUntrustedRoot,omitempty"`
		CaCertificateID    *NullableInt        `json:"caCertificateId,omitempty"`
		Validations        *[]Validations      `json:"validations,omitempty"`
	} `json:"test"`
}

type PortCheckV2Response struct {
	Test struct {
		ID                 int                `json:"id"`
		Name               string             `json:"name"`
		Active             bool               `json:"active"`
		Frequency          int                `json:"frequency"`
		SchedulingStrategy string             `json:"schedulingStrategy"`
		CreatedAt          time.Time          `json:"createdAt"`
		UpdatedAt          time.Time          `json:"updatedAt"`
		LocationIds        []string           `json:"locationIds"`
		Type               string             `json:"type"`
		Protocol           string             `json:"protocol"`
		Host               string             `json:"host"`
		Port               int                `json:"port"`
		Customproperties   []CustomProperties `json:"customProperties"`
		Lastrunstatus      string             `json:"lastRunStatus"`
		Lastrunat          time.Time          `json:"lastRunAt"`
		Automaticretries   int                `json:"automaticRetries"`
		Createdby          string             `json:"createdBy"`
		Updatedby          string             `json:"updatedBy"`
	} `json:"test"`
}

type PortCheckV2Input struct {
	Test struct {
		Name               string             `json:"name"`
		Type               string             `json:"type"`
		URL                string             `json:"url"`
		Port               int                `json:"port"`
		Protocol           string             `json:"protocol"`
		Host               string             `json:"host"`
		LocationIds        []string           `json:"locationIds"`
		Frequency          int                `json:"frequency"`
		SchedulingStrategy string             `json:"schedulingStrategy"`
		Active             bool               `json:"active"`
		Customproperties   []CustomProperties `json:"customProperties"`
		Automaticretries   int                `json:"automaticRetries"`
	} `json:"test"`
}

type HttpCheckV2Response struct {
	Test struct {
		ID                      int                `json:"id"`
		Name                    string             `json:"name"`
		Active                  bool               `json:"active"`
		Frequency               int                `json:"frequency"`
		SchedulingStrategy      string             `json:"schedulingStrategy"`
		CreatedAt               time.Time          `json:"createdAt,omitempty"`
		UpdatedAt               time.Time          `json:"updatedAt,omitempty"`
		LocationIds             []string           `json:"locationIds"`
		Type                    string             `json:"type"`
		URL                     string             `json:"url"`
		RequestMethod           string             `json:"requestMethod"`
		Body                    string             `json:"body,omitempty"`
		Authentication          *Authentication    `json:"authentication"`
		UserAgent               *string            `json:"userAgent"`
		Verifycertificates      bool               `json:"verifyCertificates"`
		CertificateID           *NullableInt       `json:"certificateId,omitempty"`
		HttpHeaders             []HttpHeaders      `json:"headers,omitempty"`
		Validations             []Validations      `json:"validations"`
		Customproperties        []CustomProperties `json:"customProperties"`
		Lastrunstatus           string             `json:"lastRunStatus"`
		Lastrunat               time.Time          `json:"lastRunAt"`
		Automaticretries        int                `json:"automaticRetries"`
		CaptureHeadersAndBodies *bool              `json:"captureHeadersAndBodies,omitempty"`
		Port                    int                `json:"port"`
		Createdby               string             `json:"createdBy"`
		Updatedby               string             `json:"updatedBy"`
	} `json:"test"`
}

type HttpCheckV2Input struct {
	Test struct {
		Name                    string             `json:"name"`
		Type                    string             `json:"type"`
		URL                     string             `json:"url"`
		LocationIds             []string           `json:"locationIds"`
		Frequency               int                `json:"frequency"`
		SchedulingStrategy      string             `json:"schedulingStrategy"`
		Active                  bool               `json:"active"`
		RequestMethod           string             `json:"requestMethod"`
		Body                    string             `json:"body,omitempty"`
		Authentication          *Authentication    `json:"authentication"`
		UserAgent               *string            `json:"userAgent"`
		Verifycertificates      bool               `json:"verifyCertificates"`
		CertificateID           *NullableInt       `json:"certificateId,omitempty"`
		HttpHeaders             *[]HttpHeaders     `json:"headers,omitempty"`
		Validations             []Validations      `json:"validations"`
		Customproperties        []CustomProperties `json:"customProperties"`
		Automaticretries        int                `json:"automaticRetries"`
		CaptureHeadersAndBodies *bool              `json:"captureHeadersAndBodies,omitempty"`
		Port                    int                `json:"port"`
	} `json:"test"`
}

type HttpCheckV2ResponseWithNullablePort struct {
	Test struct {
		ID                      int                `json:"id"`
		Name                    string             `json:"name"`
		Active                  bool               `json:"active"`
		Frequency               int                `json:"frequency"`
		SchedulingStrategy      string             `json:"schedulingStrategy"`
		CreatedAt               time.Time          `json:"createdAt,omitempty"`
		UpdatedAt               time.Time          `json:"updatedAt,omitempty"`
		LocationIds             []string           `json:"locationIds"`
		Type                    string             `json:"type"`
		URL                     string             `json:"url"`
		RequestMethod           string             `json:"requestMethod"`
		Body                    string             `json:"body,omitempty"`
		Authentication          *Authentication    `json:"authentication"`
		UserAgent               *string            `json:"userAgent"`
		Verifycertificates      bool               `json:"verifyCertificates"`
		CertificateID           *NullableInt       `json:"certificateId,omitempty"`
		HttpHeaders             []HttpHeaders      `json:"headers,omitempty"`
		Validations             []Validations      `json:"validations"`
		Customproperties        []CustomProperties `json:"customProperties"`
		Lastrunstatus           string             `json:"lastRunStatus"`
		Lastrunat               time.Time          `json:"lastRunAt"`
		Automaticretries        int                `json:"automaticRetries"`
		CaptureHeadersAndBodies *bool              `json:"captureHeadersAndBodies,omitempty"`
		Port                    NullableInt        `json:"port"`
		Createdby               string             `json:"createdBy"`
		Updatedby               string             `json:"updatedBy"`
	} `json:"test"`
}

type HttpCheckV2InputWithNullablePort struct {
	Test struct {
		Name                    string             `json:"name"`
		Type                    string             `json:"type"`
		URL                     string             `json:"url"`
		LocationIds             []string           `json:"locationIds"`
		Frequency               int                `json:"frequency"`
		SchedulingStrategy      string             `json:"schedulingStrategy"`
		Active                  bool               `json:"active"`
		RequestMethod           string             `json:"requestMethod"`
		Body                    string             `json:"body,omitempty"`
		Authentication          *Authentication    `json:"authentication"`
		UserAgent               *string            `json:"userAgent"`
		Verifycertificates      bool               `json:"verifyCertificates"`
		CertificateID           *NullableInt       `json:"certificateId,omitempty"`
		HttpHeaders             *[]HttpHeaders     `json:"headers,omitempty"`
		Validations             []Validations      `json:"validations"`
		Customproperties        []CustomProperties `json:"customProperties"`
		Automaticretries        int                `json:"automaticRetries"`
		CaptureHeadersAndBodies *bool              `json:"captureHeadersAndBodies,omitempty"`
		Port                    NullableInt        `json:"port"`
	} `json:"test"`
}

type ApiCheckV2Input struct {
	Test struct {
		Active             bool               `json:"active"`
		Deviceid           int                `json:"deviceId"`
		Frequency          int                `json:"frequency"`
		Locationids        []string           `json:"locationIds"`
		Name               string             `json:"name"`
		Requests           []Requests         `json:"requests"`
		Schedulingstrategy string             `json:"schedulingStrategy"`
		Customproperties   []CustomProperties `json:"customProperties"`
		Automaticretries   int                `json:"automaticRetries"`
	} `json:"test"`
}

type ApiCheckV2Response struct {
	Test struct {
		Active             bool               `json:"active"`
		Createdat          time.Time          `json:"createdAt"`
		Deviceid           int                `json:"deviceId,omitempty"`
		Frequency          int                `json:"frequency,omitempty"`
		ID                 int                `json:"id,omitempty"`
		Locationids        []string           `json:"locationIds,omitempty"`
		Name               string             `json:"name,omitempty"`
		Requests           []Requests         `json:"requests,omitempty"`
		Schedulingstrategy string             `json:"schedulingStrategy,omitempty"`
		Type               string             `json:"type,omitempty"`
		Updatedat          time.Time          `json:"updatedAt,omitempty"`
		Customproperties   []CustomProperties `json:"customProperties"`
		Lastrunstatus      string             `json:"lastRunStatus"`
		Lastrunat          time.Time          `json:"lastRunAt"`
		Automaticretries   int                `json:"automaticRetries"`
		Createdby          string             `json:"createdBy"`
		Updatedby          string             `json:"updatedBy"`
	}
}

type BrowserCheckV2Input struct {
	Test struct {
		Name               string         `json:"name"`
		Transactions       []Transactions `json:"transactions"`
		Urlprotocol        string         `json:"urlProtocol"`
		Starturl           string         `json:"startUrl"`
		LocationIds        []string       `json:"locationIds"`
		DeviceID           int            `json:"deviceId"`
		Frequency          int            `json:"frequency"`
		Schedulingstrategy string         `json:"schedulingStrategy"`
		Active             bool           `json:"active"`
		Advancedsettings   `json:"advancedSettings,omitempty"`
		Customproperties   []CustomProperties `json:"customProperties"`
		Automaticretries   int                `json:"automaticRetries"`
	} `json:"test"`
}

func (b BrowserCheckV2Input) MarshalJSON() ([]byte, error) {
	type advancedSettingsJSON struct {
		Advancedsettings
		CertificateIDs *[]int `json:"certificateIds,omitempty"`
	}

	type browserCheckV2InputTestJSON struct {
		Name               string               `json:"name"`
		Transactions       []Transactions       `json:"transactions"`
		Urlprotocol        string               `json:"urlProtocol"`
		Starturl           string               `json:"startUrl"`
		LocationIds        []string             `json:"locationIds"`
		DeviceID           int                  `json:"deviceId"`
		Frequency          int                  `json:"frequency"`
		Schedulingstrategy string               `json:"schedulingStrategy"`
		Active             bool                 `json:"active"`
		Advancedsettings   advancedSettingsJSON `json:"advancedSettings,omitempty"`
		Customproperties   []CustomProperties   `json:"customProperties"`
		Automaticretries   int                  `json:"automaticRetries"`
	}

	advancedSettings := advancedSettingsJSON{Advancedsettings: b.Test.Advancedsettings}
	if b.Test.CertificateIDs != nil {
		advancedSettings.CertificateIDs = &b.Test.CertificateIDs
	}

	return json.Marshal(struct {
		Test browserCheckV2InputTestJSON `json:"test"`
	}{
		Test: browserCheckV2InputTestJSON{
			Name:               b.Test.Name,
			Transactions:       b.Test.Transactions,
			Urlprotocol:        b.Test.Urlprotocol,
			Starturl:           b.Test.Starturl,
			LocationIds:        b.Test.LocationIds,
			DeviceID:           b.Test.DeviceID,
			Frequency:          b.Test.Frequency,
			Schedulingstrategy: b.Test.Schedulingstrategy,
			Active:             b.Test.Active,
			Advancedsettings:   advancedSettings,
			Customproperties:   b.Test.Customproperties,
			Automaticretries:   b.Test.Automaticretries,
		},
	})
}

type BrowserCheckV2Response struct {
	Test BrowserCheckV2ResponseTest `json:"test"`
}

type BrowserCheckV2ResponseTest struct {
	Active             bool `json:"active"`
	Advancedsettings   `json:"advancedSettings"`
	Createdat          time.Time          `json:"createdAt"`
	Deviceid           int                `json:"deviceId"`
	Frequency          int                `json:"frequency"`
	ID                 int                `json:"id"`
	Locationids        []string           `json:"locationIds"`
	Name               string             `json:"name"`
	Schedulingstrategy string             `json:"schedulingStrategy"`
	Transactions       []Transactions     `json:"transactions"`
	Type               string             `json:"type"`
	Updatedat          time.Time          `json:"updatedAt"`
	Customproperties   []CustomProperties `json:"customProperties"`
	Lastrunstatus      string             `json:"lastRunStatus"`
	Lastrunat          time.Time          `json:"lastRunAt"`
	Automaticretries   int                `json:"automaticRetries"`
	Createdby          string             `json:"createdBy"`
	Updatedby          string             `json:"updatedBy"`
}

type CustomProperties struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Recurrence struct {
	Repeats Repeats `json:"repeats"`
	End     *End    `json:"end"`
}

type Repeats struct {
	Type  string  `json:"type"`
	Value *int    `json:"value,omitempty"`
	Unit  *string `json:"unit,omitempty"`
}

type End struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}
