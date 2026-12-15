package object

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/clients"
	"github.com/opentelekomcloud/gophertelekomcloud/acceptance/tools"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/obs"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
)

const sseContent = "server-side encryption test content"

func TestObsSseKmsLifecycle(t *testing.T) {
	client, bucket := newSseBucket(t)

	// without a key ID OBS uses the default KMS key of the region
	put := putSseObject(t, client, bucket, tools.RandomString("sse-default-key-", 5),
		obs.SseKmsHeader{Encryption: obs.DEFAULT_SSE_KMS_ENCRYPTION_OBS})
	kms, ok := put.SseHeader.(obs.SseKmsHeader)
	th.AssertEquals(t, true, ok)
	th.AssertEquals(t, obs.DEFAULT_SSE_KMS_ENCRYPTION_OBS, kms.Encryption)
	th.AssertNotEquals(t, "", kms.Key)

	// the same key, now passed explicitly in x-obs-server-side-encryption-kms-key-id
	sseLifecycle(t, client, bucket, kms, kms)
}

func TestObsSseObsLifecycle(t *testing.T) {
	client, bucket := newSseBucket(t)
	sseLifecycle(t, client, bucket, obs.SseObsHeader{}, obs.SseObsHeader{})
}

func TestObsSseCLifecycle(t *testing.T) {
	client, bucket := newSseBucket(t)

	key := make([]byte, 32)
	_, err := rand.Read(key)
	th.AssertNoErr(t, err)
	sse := obs.SseCHeader{Key: base64.StdEncoding.EncodeToString(key)}

	// OBS never returns the key itself, only the algorithm and the key MD5
	sseLifecycle(t, client, bucket, sse, obs.SseCHeader{Encryption: obs.DEFAULT_SSE_C_ENCRYPTION, KeyMD5: sse.GetKeyMD5()})
}

// sseLifecycle covers every operation that accepts SSE headers: put, head, get, copy and
// a multipart upload with an uploaded and a copied part. want is the SSE header expected in responses.
func sseLifecycle(t *testing.T, client *obs.ObsClient, bucket string, sse, want obs.ISseHeader) {
	key := tools.RandomString("sse-object-", 5)
	put := putSseObject(t, client, bucket, key, sse)
	th.AssertEquals(t, want, put.SseHeader)

	meta, err := client.GetObjectMetadata(&obs.GetObjectMetadataInput{Bucket: bucket, Key: key, SseHeader: sse})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, want, meta.SseHeader)

	get, err := client.GetObject(&obs.GetObjectInput{
		GetObjectMetadataInput: obs.GetObjectMetadataInput{Bucket: bucket, Key: key, SseHeader: sse},
	})
	th.AssertNoErr(t, err)
	body, err := io.ReadAll(get.Body)
	_ = get.Body.Close()
	th.AssertNoErr(t, err)
	th.AssertEquals(t, sseContent, string(body))
	th.AssertEquals(t, want, get.SseHeader)

	copyKey := key + "-copy"
	copied, err := client.CopyObject(&obs.CopyObjectInput{
		ObjectOperationInput: obs.ObjectOperationInput{Bucket: bucket, Key: copyKey, SseHeader: sse},
		CopySourceBucket:     bucket,
		CopySourceKey:        key,
		SourceSseHeader:      sse,
	})
	th.AssertNoErr(t, err)
	deleteOnCleanup(t, client, bucket, copyKey)
	th.AssertEquals(t, want, copied.SseHeader)

	multipartKey := key + "-multipart"
	initiated, err := client.InitiateMultipartUpload(&obs.InitiateMultipartUploadInput{
		ObjectOperationInput: obs.ObjectOperationInput{Bucket: bucket, Key: multipartKey, SseHeader: sse},
	})
	th.AssertNoErr(t, err)
	t.Cleanup(func() {
		// leftover upload on a failed run; fails harmlessly once the upload is completed
		_, _ = client.AbortMultipartUpload(&obs.AbortMultipartUploadInput{
			Bucket: bucket, Key: multipartKey, UploadId: initiated.UploadId,
		})
	})
	th.AssertEquals(t, want, initiated.SseHeader)

	// every part except the last one must be at least 5 MiB
	firstPart := strings.Repeat("a", 5*1024*1024)
	uploaded, err := client.UploadPart(&obs.UploadPartInput{
		Bucket:     bucket,
		Key:        multipartKey,
		UploadId:   initiated.UploadId,
		PartNumber: 1,
		Body:       strings.NewReader(firstPart),
		SseHeader:  sse,
	})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, want, uploaded.SseHeader)

	copiedPart, err := client.CopyPart(&obs.CopyPartInput{
		Bucket:           bucket,
		Key:              multipartKey,
		UploadId:         initiated.UploadId,
		PartNumber:       2,
		CopySourceBucket: bucket,
		CopySourceKey:    key,
		SseHeader:        sse,
		SourceSseHeader:  sse,
	})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, want, copiedPart.SseHeader)

	completed, err := client.CompleteMultipartUpload(&obs.CompleteMultipartUploadInput{
		Bucket:   bucket,
		Key:      multipartKey,
		UploadId: initiated.UploadId,
		Parts: []obs.Part{
			{PartNumber: 1, ETag: uploaded.ETag},
			{PartNumber: 2, ETag: copiedPart.ETag},
		},
	})
	th.AssertNoErr(t, err)
	deleteOnCleanup(t, client, bucket, multipartKey)
	// the request carries no SSE-C key, so OBS returns only the algorithm without the key MD5;
	// the type check tells SSE-C and SSE-OBS apart, both report AES256
	th.AssertEquals(t, fmt.Sprintf("%T", want), fmt.Sprintf("%T", completed.SseHeader))
	th.AssertEquals(t, want.GetEncryption(), completed.SseHeader.GetEncryption())

	multipartMeta, err := client.GetObjectMetadata(&obs.GetObjectMetadataInput{Bucket: bucket, Key: multipartKey, SseHeader: sse})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, want, multipartMeta.SseHeader)
	th.AssertEquals(t, int64(len(firstPart)+len(sseContent)), multipartMeta.ContentLength)
}

func newSseBucket(t *testing.T) (*obs.ObsClient, string) {
	client, err := clients.NewOBSClient()
	th.AssertNoErr(t, err)

	bucket := strings.ToLower(tools.RandomString("obs-sdk-sse-", 5))
	_, err = client.CreateBucket(&obs.CreateBucketInput{Bucket: bucket})
	th.AssertNoErr(t, err)
	t.Cleanup(func() {
		_, err := client.DeleteBucket(bucket)
		th.AssertNoErr(t, err)
	})
	return client, bucket
}

func putSseObject(t *testing.T, client *obs.ObsClient, bucket, key string, sse obs.ISseHeader) *obs.PutObjectOutput {
	put, err := client.PutObject(&obs.PutObjectInput{
		PutObjectBasicInput: obs.PutObjectBasicInput{
			ObjectOperationInput: obs.ObjectOperationInput{Bucket: bucket, Key: key, SseHeader: sse},
		},
		Body: strings.NewReader(sseContent),
	})
	th.AssertNoErr(t, err)
	deleteOnCleanup(t, client, bucket, key)
	return put
}

func deleteOnCleanup(t *testing.T, client *obs.ObsClient, bucket, key string) {
	t.Cleanup(func() {
		_, err := client.DeleteObject(&obs.DeleteObjectInput{Bucket: bucket, Key: key})
		th.AssertNoErr(t, err)
	})
}
