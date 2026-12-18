package fleets

import (
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/build"
	"github.com/opentelekomcloud/gophertelekomcloud/internal/extract"
)

// DownloadFederationKubeconfigOpts specifies the certificate validity period in days.
type DownloadFederationKubeconfigOpts struct {
	Duration int `json:"duration" required:"true"`
}

// DownloadFederationKubeconfig downloads the federation kubeconfig.
func DownloadFederationKubeconfig(client *golangsdk.ServiceClient, id string, opts DownloadFederationKubeconfigOpts) (*KubeConfig, error) {
	b, err := build.RequestBody(opts, "")
	if err != nil {
		return nil, err
	}

	raw, err := client.Post(client.ServiceURL("clustergroups", id, "kubeconfig"), b, nil, &golangsdk.RequestOpts{
		OkCodes: []int{201},
	})
	if err != nil {
		return nil, err
	}

	var res KubeConfig
	return &res, extract.Into(raw.Body, &res)
}
