package agency

import (
	"encoding/json"
	"strconv"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/identity/v3/roles"
	"github.com/opentelekomcloud/gophertelekomcloud/pagination"
)

type Agency struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	DomainID            string `json:"domain_id"`
	DelegatedDomainID   string `json:"trust_domain_id"`
	DelegatedDomainName string `json:"trust_domain_name"`
	Description         string `json:"description"`
	Duration            string `json:"duration"`
	ExpireTime          string `json:"expire_time"`
	CreateTime          string `json:"create_time"`
}

// UnmarshalJSON normalizes the polymorphic `duration` field: the API returns
// either a string ("FOREVER", "ONEDAY") or a number of hours (24, 72, ...).
// Hours are converted to days as a string; 24 maps to "ONEDAY".
func (a *Agency) UnmarshalJSON(b []byte) error {
	type tmp Agency
	var s struct {
		tmp
		Duration json.RawMessage `json:"duration"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	*a = Agency(s.tmp)

	a.Duration = ""
	if len(s.Duration) == 0 || string(s.Duration) == "null" {
		return nil
	}

	var str string
	if err := json.Unmarshal(s.Duration, &str); err == nil {
		if hours, err := strconv.Atoi(str); err == nil {
			a.Duration = hoursToDuration(hours)
		} else {
			a.Duration = str
		}
		return nil
	}

	var hours int
	if err := json.Unmarshal(s.Duration, &hours); err == nil {
		a.Duration = hoursToDuration(hours)
	}
	return nil
}

// hoursToDuration maps a number of hours to the API's duration naming:
// 24 becomes "ONEDAY", any other value becomes the number of days as a
// string (n/24).
func hoursToDuration(hours int) string {
	if hours == 24 {
		return "ONEDAY"
	}
	return strconv.Itoa(hours / 24)
}

type commonResult struct {
	golangsdk.Result
}

func (r commonResult) Extract() (*Agency, error) {
	var s struct {
		Agency *Agency `json:"agency"`
	}
	err := r.ExtractInto(&s)
	return s.Agency, err
}

type GetResult struct {
	commonResult
}

type CreateResult struct {
	commonResult
}

type UpdateResult struct {
	commonResult
}

type ErrResult struct {
	golangsdk.ErrResult
}

type ListRolesResult struct {
	golangsdk.Result
}

func (r ListRolesResult) ExtractRoles() ([]roles.Role, error) {
	var s struct {
		Roles []roles.Role `json:"roles"`
	}
	err := r.ExtractInto(&s)
	return s.Roles, err
}

type AgenciesPage struct {
	pagination.SinglePageBase
}

func ExtractAgencies(p pagination.Page) ([]Agency, error) {
	var agencies []Agency
	err := p.(AgenciesPage).ExtractIntoSlicePtr(&agencies, "agencies")
	if err != nil {
		return nil, err
	}
	return agencies, nil
}

func (p AgenciesPage) IsEmpty() (bool, error) {
	agencies, err := ExtractAgencies(p)
	return len(agencies) > 0, err
}
