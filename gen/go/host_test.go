package gen_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	hostv1 "github.com/bugnet-sh/bugnet-proto/gen/go/bugnet/host/v1"
	"github.com/bugnet-sh/bugnet-proto/gen/go/bugnet/host/v1/hostv1connect"
)

func TestHostFieldNumbers(t *testing.T) {
	checkWire(t, "bugnet.host.v1", map[string]wire{
		"VM.id":                              {1, "string"},
		"VM.state":                           {2, "VMState"},
		"VM.labels":                          {3, "map<string, string>"},
		"VM.size":                            {4, "string"},
		"VM.image_version":                   {5, "string"},
		"VM.created_at":                      {6, "google.protobuf.Timestamp"},
		"VM.expires_at":                      {7, "google.protobuf.Timestamp"},
		"VM.end_reason":                      {8, "string"},
		"VM.ended_at":                        {9, "google.protobuf.Timestamp"},
		"VM.last_ping":                       {10, "google.protobuf.Timestamp"},
		"EgressAllow.hosts":                  {1, "repeated string"},
		"EgressAllow.proxy":                  {2, "repeated string"},
		"CreateVMRequest.key":                {1, "string"},
		"CreateVMRequest.deployment":         {2, "string"},
		"CreateVMRequest.size":               {3, "string"},
		"CreateVMRequest.labels":             {4, "map<string, string>"},
		"CreateVMRequest.lifetime":           {5, "google.protobuf.Duration"},
		"CreateVMRequest.image_version":      {6, "string"},
		"CreateVMRequest.egress":             {7, "EgressAllow"},
		"CreateVMResponse.vm":                {1, "VM"},
		"WaitVMRequest.id":                   {1, "string"},
		"WaitVMResponse.vm":                  {1, "VM"},
		"GetVMRequest.id":                    {1, "string"},
		"GetVMResponse.vm":                   {1, "VM"},
		"ListVMsRequest.selector":            {1, "map<string, string>"},
		"ListVMsRequest.page_token":          {2, "string"},
		"ListVMsRequest.page_size":           {3, "uint32"},
		"ListVMsResponse.vms":                {1, "repeated VM"},
		"ListVMsResponse.next_page_token":    {2, "string"},
		"DestroyVMRequest.id":                {1, "string"},
		"SetLifetimeRequest.id":              {1, "string"},
		"SetLifetimeRequest.until":           {2, "google.protobuf.Timestamp"},
		"OpenGateRequest.id":                 {1, "string"},
		"OpenGateRequest.port":               {2, "uint32"},
		"OpenGateResponse.route_token":       {1, "string"},
		"ExecRequest.id":                     {1, "string"},
		"ExecRequest.argv":                   {2, "repeated string"},
		"ExecRequest.cwd":                    {3, "string"},
		"ExecRequest.env":                    {4, "map<string, string>"},
		"ExecResponse.stdout":                {1, "bytes"},
		"ExecResponse.exit_code":             {2, "int32"},
		"ReadFileRequest.id":                 {1, "string"},
		"ReadFileRequest.path":               {2, "string"},
		"ReadFileRequest.offset":             {3, "uint64"},
		"ReadFileRequest.length":             {4, "uint32"},
		"ReadFileResponse.data":              {1, "bytes"},
		"ReadFileResponse.eof":               {2, "bool"},
		"WriteFileRequest.id":                {1, "string"},
		"WriteFileRequest.path":              {2, "string"},
		"WriteFileRequest.data":              {3, "bytes"},
		"WriteFileRequest.mode":              {4, "uint32"},
		"FileEntry.path":                     {1, "string"},
		"FileEntry.size":                     {2, "uint64"},
		"FileEntry.is_dir":                   {3, "bool"},
		"FileEntry.regular":                  {4, "bool"},
		"FileEntry.mode":                     {5, "uint32"},
		"FileEntry.modified":                 {6, "google.protobuf.Timestamp"},
		"ListFilesRequest.id":                {1, "string"},
		"ListFilesRequest.path":              {2, "string"},
		"ListFilesRequest.depth":             {3, "uint32"},
		"ListFilesRequest.limit":             {4, "uint32"},
		"ListFilesResponse.entries":          {1, "repeated FileEntry"},
		"ListFilesResponse.truncated":        {2, "bool"},
		"StatFileRequest.id":                 {1, "string"},
		"StatFileRequest.path":               {2, "string"},
		"StatFileResponse.entry":             {1, "FileEntry"},
		"OpenReaderRequest.id":               {1, "string"},
		"OpenReaderRequest.path":             {2, "string"},
		"OpenReaderRequest.offset":           {3, "uint64"},
		"OpenReaderResponse.entry":           {1, "FileEntry"},
		"OpenReaderResponse.data":            {2, "bytes"},
		"WriterHeader.id":                    {1, "string"},
		"WriterHeader.path":                  {2, "string"},
		"WriterHeader.size":                  {3, "uint64"},
		"WriterHeader.mode":                  {4, "uint32"},
		"WriterHeader.sha256":                {5, "bytes"},
		"Commit.sha256":                      {1, "bytes"},
		"OpenWriterRequest.header":           {1, "WriterHeader"},
		"OpenWriterRequest.chunk":            {2, "bytes"},
		"OpenWriterRequest.commit":           {3, "Commit"},
		"OpenWriterResponse.entry":           {1, "FileEntry"},
		"HostRequest.image_version":          {1, "string"},
		"SizeState.name":                     {1, "string"},
		"SizeState.template_ready":           {2, "bool"},
		"SizeState.admits":                   {3, "bool"},
		"HostResponse.now":                   {1, "google.protobuf.Timestamp"},
		"HostResponse.max_vms":               {2, "uint32"},
		"HostResponse.active":                {3, "uint32"},
		"HostResponse.cordoned":              {4, "bool"},
		"HostResponse.cordon_reason":         {5, "string"},
		"HostResponse.drain_by":              {6, "google.protobuf.Timestamp"},
		"HostResponse.budget_mib":            {7, "int64"},
		"HostResponse.used_mib":              {8, "int64"},
		"HostResponse.mem_available_mib":     {9, "int64"},
		"HostResponse.cpu_some_avg10":        {10, "double"},
		"HostResponse.sizes":                 {11, "repeated SizeState"},
		"HostResponse.problems":              {12, "repeated string"},
		"HostResponse.boot_id":               {13, "string"},
		"HostResponse.version":               {14, "string"},
		"PutGateCertificateRequest.cert_pem": {1, "bytes"},
		"PutGateCertificateRequest.key_pem":  {2, "bytes"},
		"Refusal.code":                       {1, "RefusalCode"},
	})
	for msg, n := range map[proto.Message]int{
		&hostv1.VM{}: 10, &hostv1.EgressAllow{}: 2, &hostv1.CreateVMRequest{}: 7,
		&hostv1.CreateVMResponse{}: 1, &hostv1.WaitVMRequest{}: 1, &hostv1.WaitVMResponse{}: 1,
		&hostv1.GetVMRequest{}: 1, &hostv1.GetVMResponse{}: 1, &hostv1.ListVMsRequest{}: 3,
		&hostv1.ListVMsResponse{}: 2, &hostv1.DestroyVMRequest{}: 1,
		&hostv1.DestroyVMResponse{}: 0, &hostv1.SetLifetimeRequest{}: 2,
		&hostv1.SetLifetimeResponse{}: 0, &hostv1.OpenGateRequest{}: 2,
		&hostv1.OpenGateResponse{}: 1, &hostv1.ExecRequest{}: 4, &hostv1.ExecResponse{}: 2,
		&hostv1.ReadFileRequest{}: 4, &hostv1.ReadFileResponse{}: 2,
		&hostv1.WriteFileRequest{}: 4, &hostv1.WriteFileResponse{}: 0, &hostv1.FileEntry{}: 6,
		&hostv1.ListFilesRequest{}: 4, &hostv1.ListFilesResponse{}: 2,
		&hostv1.StatFileRequest{}: 2, &hostv1.StatFileResponse{}: 1,
		&hostv1.OpenReaderRequest{}: 3, &hostv1.OpenReaderResponse{}: 2,
		&hostv1.WriterHeader{}: 5, &hostv1.Commit{}: 1, &hostv1.OpenWriterRequest{}: 3,
		&hostv1.OpenWriterResponse{}: 1, &hostv1.HostRequest{}: 1, &hostv1.SizeState{}: 3,
		&hostv1.HostResponse{}: 14, &hostv1.PutGateCertificateRequest{}: 2,
		&hostv1.PutGateCertificateResponse{}: 0, &hostv1.Refusal{}: 1,
	} {
		if md := msg.ProtoReflect().Descriptor(); md.Fields().Len() != n {
			t.Errorf("%s has %d fields, want %d", md.Name(), md.Fields().Len(), n)
		}
	}
}

func TestHostOneofsHoldTheirFields(t *testing.T) {
	for msg, want := range map[proto.Message][]protoreflect.Name{
		&hostv1.ExecResponse{}:       {"stdout", "exit_code"},
		&hostv1.OpenReaderResponse{}: {"entry", "data"},
		&hostv1.OpenWriterRequest{}:  {"header", "chunk", "commit"},
	} {
		md := msg.ProtoReflect().Descriptor()
		eq(t, md.Oneofs().Len(), 1)
		fields := md.Oneofs().Get(0).Fields()
		var got []protoreflect.Name
		for i := range fields.Len() {
			got = append(got, fields.Get(i).Name())
		}
		eq(t, got, want)
	}
}

func TestHostEnumValues(t *testing.T) {
	for value, want := range map[hostv1.VMState]string{
		0: "VM_STATE_UNSPECIFIED", 1: "VM_STATE_CREATING", 2: "VM_STATE_RUNNING",
		3: "VM_STATE_DEGRADED", 4: "VM_STATE_GONE",
	} {
		eq(t, value.String(), want)
	}
	eq(t, hostv1.VMState_VM_STATE_GONE.Descriptor().Values().Len(), 5)
	for value, want := range map[hostv1.RefusalCode]string{
		0: "REFUSAL_CODE_UNSPECIFIED", 1: "REFUSAL_CODE_NO_ROOM", 2: "REFUSAL_CODE_CORDONED",
		3: "REFUSAL_CODE_TEMPLATE_MISSING", 4: "REFUSAL_CODE_NOT_FOUND",
		5: "REFUSAL_CODE_INVALID", 6: "REFUSAL_CODE_NO_SPACE",
		7: "REFUSAL_CODE_DEPLOYMENT_QUOTA", 8: "REFUSAL_CODE_CREATE_FAILED",
	} {
		eq(t, value.String(), want)
	}
	eq(t, hostv1.RefusalCode_REFUSAL_CODE_CREATE_FAILED.Descriptor().Values().Len(), 9)
}

func TestHostMessagesRoundTrip(t *testing.T) {
	at := timestamppb.New(time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC))
	entry := &hostv1.FileEntry{
		Path: "/root/out.bin", Size: 3 << 20, Regular: true, Mode: 0o644, Modified: at,
	}
	vm := &hostv1.VM{
		Id: "vm-0123456789abcdef0123", State: hostv1.VMState_VM_STATE_GONE,
		Labels: map[string]string{"bugnet_deployment": "main", "bugnet_placement": "p-1"},
		Size:   "2x2", ImageVersion: "2026.12.1", CreatedAt: at, ExpiresAt: at,
		EndReason: "guest_exit", EndedAt: at, LastPing: at,
	}
	sum := make([]byte, 32)
	sum[0], sum[31] = 0xff, 0x01
	msgs := []proto.Message{
		&hostv1.CreateVMRequest{
			Key: "create-key-fixture", Deployment: "main", Size: "2x2",
			Labels:   map[string]string{"bugnet_deployment": "main"},
			Lifetime: durationpb.New(10 * time.Minute), ImageVersion: "2026.12.1",
			Egress: &hostv1.EgressAllow{
				Hosts: []string{"pypi.org", "egress.bugnet.sh"}, Proxy: []string{"203.0.113.9"},
			},
		},
		&hostv1.CreateVMResponse{Vm: vm},
		&hostv1.WaitVMResponse{Vm: vm},
		&hostv1.GetVMResponse{Vm: vm},
		&hostv1.ListVMsRequest{
			Selector: map[string]string{"bugnet_deployment": "main"}, PageToken: "p2",
			PageSize: 100,
		},
		&hostv1.ListVMsResponse{Vms: []*hostv1.VM{vm}, NextPageToken: "p3"},
		&hostv1.DestroyVMRequest{Id: vm.Id},
		&hostv1.SetLifetimeRequest{Id: vm.Id, Until: at},
		&hostv1.OpenGateRequest{Id: vm.Id, Port: 29417},
		&hostv1.OpenGateResponse{RouteToken: "route-token-fixture"},
		&hostv1.ExecRequest{
			Id: vm.Id, Argv: []string{"sh", "-c", "printf a"}, Cwd: "/root",
			Env: map[string]string{"A": "1"},
		},
		&hostv1.ExecResponse{Frame: &hostv1.ExecResponse_Stdout{Stdout: []byte{0, 0xff, 'a'}}},
		&hostv1.ExecResponse{Frame: &hostv1.ExecResponse_ExitCode{ExitCode: 0}},
		&hostv1.ExecResponse{Frame: &hostv1.ExecResponse_ExitCode{ExitCode: -9}},
		&hostv1.ReadFileRequest{Id: vm.Id, Path: "/root/a", Offset: 1 << 40, Length: 1 << 20},
		&hostv1.ReadFileResponse{Data: []byte("89"), Eof: true},
		&hostv1.WriteFileRequest{Id: vm.Id, Path: "/root/a/b", Data: []byte("x"), Mode: 0o755},
		&hostv1.ListFilesRequest{Id: vm.Id, Path: "/root", Depth: 2, Limit: 1000},
		&hostv1.ListFilesResponse{Entries: []*hostv1.FileEntry{entry}, Truncated: true},
		&hostv1.StatFileRequest{Id: vm.Id, Path: "/root/link"},
		&hostv1.StatFileResponse{Entry: entry},
		&hostv1.OpenReaderRequest{Id: vm.Id, Path: entry.Path, Offset: 7},
		&hostv1.OpenReaderResponse{Frame: &hostv1.OpenReaderResponse_Entry{Entry: entry}},
		&hostv1.OpenReaderResponse{Frame: &hostv1.OpenReaderResponse_Data{Data: []byte("abc")}},
		&hostv1.OpenWriterRequest{Frame: &hostv1.OpenWriterRequest_Header{
			Header: &hostv1.WriterHeader{
				Id: vm.Id, Path: entry.Path, Size: 3 << 20, Mode: 0o644, Sha256: sum,
			},
		}},
		&hostv1.OpenWriterRequest{
			Frame: &hostv1.OpenWriterRequest_Chunk{Chunk: make([]byte, 256<<10)},
		},
		&hostv1.OpenWriterRequest{Frame: &hostv1.OpenWriterRequest_Commit{
			Commit: &hostv1.Commit{Sha256: sum},
		}},
		&hostv1.OpenWriterResponse{Entry: entry},
		&hostv1.HostRequest{ImageVersion: "2026.12.1"},
		&hostv1.HostResponse{
			Now: at, MaxVms: 512, Active: 3, Cordoned: true, CordonReason: "patch window",
			DrainBy: at, BudgetMib: 12630, UsedMib: 410, MemAvailableMib: 9800,
			CpuSomeAvg10: 12.5, Sizes: []*hostv1.SizeState{
				{Name: "2x2", TemplateReady: true, Admits: true},
				{Name: "4x12", TemplateReady: false, Admits: false},
			},
			Problems: []string{"template missing 4x12"},
			BootId:   "0f9c3a52-6a3e-4c55-8f0e-2d6c1f1a7b11", Version: "20261204-1200-abcdef0",
		},
		&hostv1.PutGateCertificateRequest{
			CertPem: []byte("-----BEGIN CERTIFICATE-----\n"),
			KeyPem:  []byte("-----BEGIN PRIVATE KEY-----\n"),
		},
		&hostv1.Refusal{Code: hostv1.RefusalCode_REFUSAL_CODE_DEPLOYMENT_QUOTA},
		&hostv1.Refusal{Code: hostv1.RefusalCode_REFUSAL_CODE_CREATE_FAILED},
	}
	for _, in := range msgs {
		if out := roundTrip(t, in); !proto.Equal(in, out) {
			t.Fatalf("round trip mismatch: %v != %v", in, out)
		}
	}
}

func TestHostExitCodeZeroKeepsItsPresence(t *testing.T) {
	out := roundTrip(t, &hostv1.ExecResponse{Frame: &hostv1.ExecResponse_ExitCode{ExitCode: 0}})
	if _, ok := out.GetFrame().(*hostv1.ExecResponse_ExitCode); !ok {
		t.Fatalf("exit code 0 came back as %T", out.GetFrame())
	}
}

func TestHostProceduresAndFile(t *testing.T) {
	d, err := protoregistry.GlobalFiles.FindDescriptorByName("bugnet.host.v1.HostService")
	if err != nil {
		t.Fatal(err)
	}
	svc := d.(protoreflect.ServiceDescriptor)
	eq(t, svc.ParentFile().Path(), "bugnet/host/v1/host.proto")
	eq(t, svc.Methods().Len(), 16)
	// Each call's client and server streaming, in that order
	for name, kind := range map[protoreflect.Name][2]bool{
		"CreateVM": {}, "WaitVM": {}, "GetVM": {}, "ListVMs": {}, "DestroyVM": {},
		"SetLifetime": {}, "OpenGate": {}, "Exec": {false, true}, "ReadFile": {},
		"WriteFile": {}, "ListFiles": {}, "StatFile": {}, "OpenReader": {false, true},
		"OpenWriter": {true, false}, "Host": {}, "PutGateCertificate": {},
	} {
		m := svc.Methods().ByName(name)
		if m == nil {
			t.Fatalf("HostService has no %s", name)
		}
		eq(t, [2]bool{m.IsStreamingClient(), m.IsStreamingServer()}, kind)
	}
	imports := svc.ParentFile().Imports()
	var paths []string
	for i := range imports.Len() {
		paths = append(paths, imports.Get(i).Path())
	}
	eq(t, paths, []string{"google/protobuf/duration.proto", "google/protobuf/timestamp.proto"})
	eq(t, hostv1connect.HostServiceCreateVMProcedure, "/bugnet.host.v1.HostService/CreateVM")
	eq(t, hostv1connect.HostServiceExecProcedure, "/bugnet.host.v1.HostService/Exec")
	eq(t, hostv1connect.HostServiceOpenWriterProcedure, "/bugnet.host.v1.HostService/OpenWriter")
	eq(t, hostv1connect.HostServicePutGateCertificateProcedure,
		"/bugnet.host.v1.HostService/PutGateCertificate")
}

// fakeHost refuses CreateVM by size and runs Exec as binary stdout then exit 0
type fakeHost struct {
	hostv1connect.UnimplementedHostServiceHandler
}

// CreateVM refuses 2x2 as no_room and every other size as a create that ended create_failed
func (fakeHost) CreateVM(
	_ context.Context, req *connect.Request[hostv1.CreateVMRequest],
) (*connect.Response[hostv1.CreateVMResponse], error) {
	code, rc := connect.CodeInternal, hostv1.RefusalCode_REFUSAL_CODE_CREATE_FAILED
	if req.Msg.GetSize() == "2x2" {
		code, rc = connect.CodeResourceExhausted, hostv1.RefusalCode_REFUSAL_CODE_NO_ROOM
	}
	detail, err := connect.NewErrorDetail(&hostv1.Refusal{Code: rc})
	if err != nil {
		return nil, err
	}
	refusal := connect.NewError(code, errors.New(rc.String()))
	refusal.AddDetail(detail)
	return nil, refusal
}

func (fakeHost) Exec(
	_ context.Context, _ *connect.Request[hostv1.ExecRequest],
	s *connect.ServerStream[hostv1.ExecResponse],
) error {
	out := &hostv1.ExecResponse{Frame: &hostv1.ExecResponse_Stdout{Stdout: []byte{0, 0xff}}}
	if err := s.Send(out); err != nil {
		return err
	}
	return s.Send(&hostv1.ExecResponse{Frame: &hostv1.ExecResponse_ExitCode{ExitCode: 0}})
}

// fakeHostClient serves fakeHost on a loopback server for the test's life
func fakeHostClient(t *testing.T) hostv1connect.HostServiceClient {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(hostv1connect.NewHostServiceHandler(fakeHost{}))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return hostv1connect.NewHostServiceClient(srv.Client(), srv.URL)
}

func TestHostRefusalTravelsAsErrorDetail(t *testing.T) {
	client := fakeHostClient(t)
	for _, tc := range []struct {
		size string
		code connect.Code
		want hostv1.RefusalCode
	}{
		{"2x2", connect.CodeResourceExhausted, hostv1.RefusalCode_REFUSAL_CODE_NO_ROOM},
		{"4x12", connect.CodeInternal, hostv1.RefusalCode_REFUSAL_CODE_CREATE_FAILED},
	} {
		_, err := client.CreateVM(
			context.Background(), connect.NewRequest(&hostv1.CreateVMRequest{Size: tc.size}))
		var ce *connect.Error
		if !errors.As(err, &ce) {
			t.Fatalf("%s got %v, want a connect error", tc.size, err)
		}
		eq(t, ce.Code(), tc.code)
		var codes []hostv1.RefusalCode
		for _, d := range ce.Details() {
			v, err := d.Value()
			if err != nil {
				t.Fatal(err)
			}
			if r, ok := v.(*hostv1.Refusal); ok {
				codes = append(codes, r.GetCode())
			}
		}
		eq(t, codes, []hostv1.RefusalCode{tc.want})
	}
}

func TestHostExecStreamsStdoutThenExit(t *testing.T) {
	stream, err := fakeHostClient(t).Exec(
		context.Background(), connect.NewRequest(&hostv1.ExecRequest{Argv: []string{"true"}}))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stream.Close() }()
	var stdout []byte
	var exits []int32
	for stream.Receive() {
		switch f := stream.Msg().GetFrame().(type) {
		case *hostv1.ExecResponse_Stdout:
			stdout = append(stdout, f.Stdout...)
		case *hostv1.ExecResponse_ExitCode:
			exits = append(exits, f.ExitCode)
		}
	}
	if err := stream.Err(); err != nil {
		t.Fatal(err)
	}
	eq(t, stdout, []byte{0, 0xff})
	eq(t, exits, []int32{0})
}
