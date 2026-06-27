package remote_test

import (
	"bytes"
	"strings"
	"testing"

	"tvm/internal/actions/testutil"
	"tvm/internal/actions/remote"
	"tvm/internal/dependencies"
)

func TestListRemotePrintsProviderVersions(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.RemoteProvider{})

	var stdout, stderr bytes.Buffer
	code := remote.ListRemote(ctx, []string{"fake@1"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("ListRemote exit code = %d, stderr = %q", code, stderr.String())
	}
	want := "fake@1:\n  1.2.0 (current)\n  1.1.0\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestListRemoteRejectsMissingSpec(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := remote.ListRemote(ctx, nil, &stdout, &stderr)
	if code == 0 {
		t.Fatal("ListRemote succeeded without spec")
	}
	if !strings.Contains(stderr.String(), "usage: tvm ls-remote") {
		t.Fatalf("stderr = %q, want usage", stderr.String())
	}
}

func TestListRemoteRejectsUnsupportedTool(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := remote.ListRemote(ctx, []string{"unknown@1"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("ListRemote succeeded for unsupported tool")
	}
	if !strings.Contains(stderr.String(), `unsupported tool "unknown"`) {
		t.Fatalf("stderr = %q, want unsupported tool", stderr.String())
	}
}

func TestListRemoteRejectsProviderWithoutRemoteSupport(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.InstallProvider{})

	var stdout, stderr bytes.Buffer
	code := remote.ListRemote(ctx, []string{"fake@1"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("ListRemote succeeded without remote support")
	}
	if !strings.Contains(stderr.String(), "does not support remote version listing") {
		t.Fatalf("stderr = %q, want remote support error", stderr.String())
	}
}

func TestListRemoteReportsProviderError(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.FailingRemoteProvider{})

	var stdout, stderr bytes.Buffer
	code := remote.ListRemote(ctx, []string{"fake@1"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("ListRemote succeeded despite provider error")
	}
	if !strings.Contains(stderr.String(), "remote failed") {
		t.Fatalf("stderr = %q, want provider error", stderr.String())
	}
}
