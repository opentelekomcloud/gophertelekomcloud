package testing

const (
	fleetID   = "bffbb35b-7949-11ee-886c-0255ac100037"
	clusterID = "49077339-f1cd-11ec-a2be-0255ac1001c2"
)

const createRequest = `
{
  "metadata": {
    "name": "group02281605"
  },
  "spec": {
    "clusterIds": ["514c1a3c-8ec7-11ec-b384-0255ac100189"],
    "description": "test fleet"
  }
}`

const createResponse = `
{
  "uid": "bffbb35b-7949-11ee-886c-0255ac100037"
}`

const getResponse = `
{
  "kind": "ClusterGroup",
  "apiVersion": "v1",
  "metadata": {
    "name": "cluster-test",
    "uid": "bffbb35b-7949-11ee-886c-0255ac100037",
    "creationTimestamp": "2023-11-02 06:33:35.558128 +0000 UTC"
  },
  "spec": {
    "federationId": "e2f27cc6-82b5-11ee-84e3-0255ac100032",
    "federationVersion": "v1.7.0",
    "description": "test fleet",
    "dnsSuffix": ["www.oidc.com"]
  },
  "status": {
    "conditions": [
      {
        "type": "Federation",
        "status": "Unavailable",
        "reason": "FederationUnavailable"
      }
    ]
  }
}`

const listResponse = `
{
  "items": [
    {
      "kind": "ClusterGroup",
      "apiVersion": "v1",
      "metadata": {
        "name": "cluster-test",
        "uid": "bffbb35b-7949-11ee-886c-0255ac100037"
      },
      "spec": {
        "federationId": "e2f27cc6-82b5-11ee-84e3-0255ac100032"
      },
      "status": {}
    }
  ],
  "total": 1
}`

const updateRequest = `
{
  "description": "new description"
}`

const addClusterRequest = `
{
  "clusterGroupID": "bffbb35b-7949-11ee-886c-0255ac100037"
}`

const addClustersRequest = `
{
  "clusterIds": ["49077339-f1cd-11ec-a2be-0255ac1001c2"]
}`

const federationProgressResponse = `
{
  "kind": "Job",
  "apiVersion": "v3",
  "metadata": {
    "uid": "70b5a14f-2fa4-11ee-bf07-0255ac1000b9"
  },
  "spec": {
    "type": "CreateFederationContainer",
    "federationUID": "70acf480-2fa4-11ee-ad1d-0255ac1001c4",
    "subJobs": [
      {
        "kind": "Job",
        "apiVersion": "v3",
        "spec": {
          "type": "CreateNetworkResource",
          "extendParam": {
            "JobExtendParamKeyElbID": "69694819-67dc-44ac-ab6e-9b18087c5c4c"
          }
        },
        "status": {
          "phase": "Success"
        }
      }
    ]
  },
  "status": {
    "phase": "Success"
  }
}`

const createFederationCertRequest = `
{
  "projectID": "08d44be1ef00d22e2f6fc0061f54a2f1",
  "vpcID": "11c9fe72-5a90-4295-bcfe-774726fb9066",
  "subnetID": "0de91d89-1e06-4e24-b371-35d5d3d3779b",
  "duration": 30
}`

const createFederationConnectionRequest = `
{
  "projectID": "08d44be1ef00d22e2f6fc0061f54a2f1",
  "vpcID": "11c9fe72-5a90-4295-bcfe-774726fb9066",
  "subnetID": "0de91d89-1e06-4e24-b371-35d5d3d3779b"
}`

const createFederationConnectionResponse = `
{
  "id": "b8c9c1dc-b10f-4644-bc5f-e557efa63782"
}`

const downloadFederationKubeconfigRequest = `
{
  "duration": 30
}`

const kubeconfigResponse = `
{
  "kind": "Config",
  "apiVersion": "v1",
  "clusters": [
    {
      "name": "cluster-demo",
      "cluster": {
        "server": "https://192.168.1.10:5443",
        "certificate-authority-data": "Y2EtZGF0YQ=="
      }
    }
  ],
  "users": [
    {
      "name": "user",
      "user": {
        "client-certificate-data": "Y2VydA==",
        "client-key-data": "a2V5"
      }
    }
  ],
  "contexts": [
    {
      "name": "demo",
      "context": {
        "cluster": "cluster-demo",
        "user": "user"
      }
    }
  ],
  "current-context": "demo"
}`
