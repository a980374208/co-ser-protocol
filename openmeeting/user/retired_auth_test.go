package user

import (
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// A field number is scoped to its enclosing message. Reserve the entire
// fully-qualified name, including all former numbers, even for empty replies.
func TestRetiredAuthNames(t *testing.T) {
	retired := map[protoreflect.Name]string{
		"userLoginReq": "1-8", "userLoginResp": "1-3",
		"getUserTokenReq": "1", "getUserTokenResp": "1",
		"updateUserPasswordReq": "1-2", "updateUserPasswordResp": "",
		"ClearUserTokenReq": "1", "ClearUserTokenResp": "",
		"logoutReq": "1", "logoutResp": "",
	}
	for name, fields := range retired {
		full := protoreflect.FullName("openmeeting.user").Append(name)
		if _, err := protoregistry.GlobalFiles.FindDescriptorByName(full); err != protoregistry.NotFound {
			t.Errorf("reused retired message %s (former fields %s)", full, fields)
		}
	}
	methods := File_openmeeting_user_user_proto.Services().ByName("user").Methods()
	for _, name := range []protoreflect.Name{"userLogin", "getUserToken", "updateUserPassword", "ClearUserToken", "userLogout"} {
		if methods.ByName(name) != nil {
			t.Errorf("reintroduced retired method %s", name)
		}
	}
}
