package subnetworkinterfaces

type AllowedAddressPair struct {
	IPAddress  string `json:"ip_address,omitempty"`
	MACAddress string `json:"mac_address,omitempty"`
}

type Tag struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Response struct {
	RequestID           string              `json:"request_id"`
	SubNetworkInterface SubNetworkInterface `json:"sub_network_interface"`
}

type SubNetworkInterface struct {
	ID                  string               `json:"id"`
	VirSubnetID         string               `json:"virsubnet_id"`
	PrivateIPAddress    string               `json:"private_ip_address"`
	IPv6IPAddress       string               `json:"ipv6_ip_address"`
	MACAddress          string               `json:"mac_address"`
	ParentDeviceID      string               `json:"parent_device_id"`
	ParentID            string               `json:"parent_id"`
	Description         string               `json:"description"`
	VPCID               string               `json:"vpc_id"`
	VLANID              int                  `json:"vlan_id"`
	SecurityGroups      []string             `json:"security_groups"`
	Tags                []Tag                `json:"tags"`
	ProjectID           string               `json:"project_id"`
	CreatedAt           string               `json:"created_at"`
	UpdatedAt           string               `json:"updated_at"`
	AllowedAddressPairs []AllowedAddressPair `json:"allowed_address_pairs"`
	State               string               `json:"state"`
	InstanceID          string               `json:"instance_id"`
	InstanceType        string               `json:"instance_type"`
	Scope               string               `json:"scope"`
	SecurityEnabled     bool                 `json:"security_enabled"`
}
