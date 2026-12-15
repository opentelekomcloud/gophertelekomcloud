package recyclebin

import (
	"encoding/json"

	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

type Volume struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Status      string       `json:"status"`
	Attachments []Attachment `json:"attachments"`
	// The reviewed OTC table uses a string, but its example uses a boolean.
	Multiattach         json.RawMessage            `json:"multiattach"`
	Size                int                        `json:"size"`
	Metadata            map[string]json.RawMessage `json:"metadata"`
	Bootable            string                     `json:"bootable"`
	Tags                map[string]string          `json:"tags"`
	AvailabilityZone    string                     `json:"availability_zone"`
	CreatedAt           string                     `json:"created_at"`
	ServiceType         string                     `json:"service_type"`
	UpdatedAt           string                     `json:"updated_at"`
	VolumeType          string                     `json:"volume_type"`
	EnterpriseProjectID string                     `json:"enterprise_project_id"`
	PlanDeleteAt        string                     `json:"plan_delete_at"`
	PreDeletedAt        string                     `json:"pre_deleted_at"`
	// The reviewed OTC table uses a string, but its example uses an object.
	VolumeImageMetadata json.RawMessage `json:"volume_image_metadata"`
	WWN                 string          `json:"wwn"`
}

type Attachment struct {
	AttachedAt   string `json:"attached_at"`
	AttachmentID string `json:"attachment_id"`
	Device       string `json:"device"`
	HostName     string `json:"host_name"`
	ID           string `json:"id"`
	ServerID     string `json:"server_id"`
	VolumeID     string `json:"volume_id"`
}

func Get(client *golangsdk.ServiceClient, volumeID string) (*Volume, error) {
	raw, err := client.Get(client.ServiceURL("recycle-bin-volumes", volumeID), nil, nil)
	if err != nil {
		return nil, err
	}
	var res Volume
	err = extract.IntoStructPtr(raw.Body, &res, "volume")
	return &res, err
}
