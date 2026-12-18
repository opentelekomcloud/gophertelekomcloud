package fleets

// ClusterGroup is the response body of GET /v1/clustergroups/{id}.
type ClusterGroup struct {
	Kind       string             `json:"kind"`
	APIVersion string             `json:"apiVersion"`
	Metadata   ObjectMeta         `json:"metadata"`
	Spec       ClusterGroupSpec   `json:"spec"`
	Status     ClusterGroupStatus `json:"status"`
}

type ObjectMeta struct {
	UID               string               `json:"uid"`
	Name              string               `json:"name"`
	GenerateName      string               `json:"generateName"`
	Namespace         string               `json:"namespace"`
	Labels            map[string]string    `json:"labels"`
	Annotations       map[string]string    `json:"annotations"`
	CreationTimestamp string               `json:"creationTimestamp"`
	UpdateTimestamp   string               `json:"updateTimestamp"`
	ResourceVersion   string               `json:"resourceVersion"`
	Generation        int                  `json:"generation"`
	ManagedFields     []ManagedFieldsEntry `json:"managedFields"`
	OwnerReferences   []OwnerReference     `json:"ownerReferences"`
}

type ManagedFieldsEntry struct {
	Manager    string                 `json:"manager"`
	Operation  string                 `json:"operation"`
	APIVersion string                 `json:"apiVersion"`
	Time       string                 `json:"time"`
	FieldsType string                 `json:"fieldsType"`
	FieldsV1   map[string]interface{} `json:"fieldsV1"`
}

type OwnerReference struct {
	APIVersion         string `json:"apiVersion"`
	Kind               string `json:"kind"`
	Name               string `json:"name"`
	UID                string `json:"uid"`
	Controller         bool   `json:"controller"`
	BlockOwnerDeletion bool   `json:"blockOwnerDeletion"`
}

type ClusterGroupSpec struct {
	RuleNamespaces                []string          `json:"ruleNamespaces"`
	FederationID                  string            `json:"federationId"`
	Description                   string            `json:"description"`
	DNSSuffix                     []string          `json:"dnsSuffix"`
	FederationExpirationTimestamp string            `json:"federationExpirationTimestamp"`
	PolicyID                      string            `json:"policyId"`
	FederationVersion             string            `json:"federationVersion"`
	ConnectGatewayEndpoints       []ConnectEndpoint `json:"connectGatewayEndpoints"`
}

type ConnectEndpoint struct {
	Type   string `json:"type"`
	Name   string `json:"name"`
	ID     string `json:"id"`
	Region string `json:"region"`
}

type ClusterGroupStatus struct {
	Conditions []ClusterGroupCondition `json:"conditions"`
}

type ClusterGroupCondition struct {
	Type               string `json:"type"`
	Status             string `json:"status"`
	Reason             string `json:"reason"`
	Message            string `json:"message"`
	LastTransitionTime string `json:"lastTransitionTime"`
}

// Job is the response body of GET /v1/clustergroups/{id}/federations/progress.
type Job struct {
	Kind       string     `json:"kind"`
	APIVersion string     `json:"apiVersion"`
	Metadata   ObjectMeta `json:"metadata"`
	Spec       JobSpec    `json:"spec"`
	Status     JobStatus  `json:"status"`
}

type JobSpec struct {
	Type          string            `json:"type"`
	FederationUID string            `json:"federationUID"`
	ResourceID    string            `json:"resourceID"`
	ResourceName  string            `json:"resourceName"`
	ExtendParam   map[string]string `json:"extendParam"`
	SubJobs       []Job             `json:"subJobs"`
}

type JobStatus struct {
	Phase          string `json:"phase"`
	Reason         string `json:"reason"`
	CompletionTime string `json:"completionTime"`
	StartTime      string `json:"startTime"`
}

// KubeConfig is the response body of federation kubeconfig endpoints.
type KubeConfig struct {
	Kind           string          `json:"kind"`
	APIVersion     string          `json:"apiVersion"`
	Clusters       []NamedCluster  `json:"clusters"`
	Users          []NamedAuthInfo `json:"users"`
	Contexts       []NamedContext  `json:"contexts"`
	CurrentContext string          `json:"current-context"`
}

type NamedCluster struct {
	Name    string      `json:"name"`
	Cluster ClusterCert `json:"cluster"`
}

type ClusterCert struct {
	Server                   string `json:"server"`
	CertificateAuthorityData string `json:"certificate-authority-data"`
	InsecureSkipTLSVerify    bool   `json:"insecure-skip-tls-verify"`
}

type NamedAuthInfo struct {
	Name string   `json:"name"`
	User AuthInfo `json:"user"`
}

type AuthInfo struct {
	ClientCertificateData string `json:"client-certificate-data"`
	ClientKeyData         string `json:"client-key-data"`
	Token                 string `json:"token"`
}

type NamedContext struct {
	Name    string  `json:"name"`
	Context Context `json:"context"`
}

type Context struct {
	Cluster string `json:"cluster"`
	User    string `json:"user"`
}
