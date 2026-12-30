package objects

import (
	"testing"
	"time"
)

// The expected link is what botocore makes of the same request.
func TestLink(t *testing.T) {
	b := Bucket{
		Endpoint: "https://s3.amazonaws.com", Name: "examplebucket", Region: "us-east-1",
		KeyID: "AKIAIOSFODNN7EXAMPLE", SecretKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
	}
	const want = "https://s3.amazonaws.com/examplebucket/test.txt?X-Amz-Algorithm=AWS4-HMAC-SHA256" +
		"&X-Amz-Credential=AKIAIOSFODNN7EXAMPLE%2F20130524%2Fus-east-1%2Fs3%2Faws4_request&X-Amz-Date=20130524T000000Z" +
		"&X-Amz-Expires=86400&X-Amz-SignedHeaders=host&X-Amz-Signature=733255ef022bec3f2a8701cd61d4b371f3f28c9f193a1f02279211d48d5193d7"
	if link := b.Link("test.txt", 24*time.Hour, time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)); link != want {
		t.Errorf("got  %s\nwant %s", link, want)
	}
}
