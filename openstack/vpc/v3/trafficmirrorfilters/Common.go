package trafficmirrorfilters

type TrafficMirrorFilter struct {
	ID           string                    `json:"id"`
	ProjectID    string                    `json:"project_id"`
	Name         string                    `json:"name"`
	Description  string                    `json:"description"`
	Type         string                    `json:"type"`
	IngressRules []TrafficMirrorFilterRule `json:"ingress_rules"`
	EgressRules  []TrafficMirrorFilterRule `json:"egress_rules"`
	CreatedAt    string                    `json:"created_at"`
	UpdatedAt    string                    `json:"updated_at"`
}

type TrafficMirrorFilterRule struct {
	ID                    string  `json:"id"`
	ProjectID             string  `json:"project_id"`
	Description           string  `json:"description"`
	TrafficMirrorFilterID string  `json:"traffic_mirror_filter_id"`
	Direction             string  `json:"direction"`
	SourceCIDRBlock       string  `json:"source_cidr_block"`
	DestinationCIDRBlock  string  `json:"destination_cidr_block"`
	SourcePortRange       *string `json:"source_port_range"`
	DestinationPortRange  *string `json:"destination_port_range"`
	EtherType             string  `json:"ethertype"`
	Protocol              string  `json:"protocol"`
	Action                string  `json:"action"`
	Priority              int     `json:"priority"`
	CreatedAt             string  `json:"created_at"`
	UpdatedAt             string  `json:"updated_at"`
}
