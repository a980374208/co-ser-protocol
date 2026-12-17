package meeting

import (
	"encoding/json"
	"fmt"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/dynamicpb"
)

// Rebuild the old implicit-presence schema without registering a second copy
// of the same messages in the global registry.
func implicitMeetingSchema(t *testing.T) protoreflect.FileDescriptor {
	t.Helper()
	file := protodesc.ToFileDescriptorProto(File_openmeeting_meeting_meeting_proto)
	for _, m := range file.MessageType {
		if m.GetName() != "EndMeetingReq" && m.GetName() != "KickOffMeetingData" {
			continue
		}
		for _, f := range m.Field {
			if f.GetNumber() != 3 {
				continue
			}
			if !f.GetProto3Optional() || f.OneofIndex == nil {
				t.Fatal("missing optional enum")
			}
			index := int(f.GetOneofIndex())
			m.OneofDecl = append(m.OneofDecl[:index], m.OneofDecl[index+1:]...)
			f.OneofIndex, f.Proto3Optional = nil, nil
			for _, other := range m.Field {
				if other.OneofIndex != nil && int(other.GetOneofIndex()) > index {
					(*other.OneofIndex)--
				}
			}
		}
	}
	old, err := protodesc.NewFile(file, protoregistry.GlobalFiles)
	if err != nil {
		t.Fatal(err)
	}
	return old
}

func TestMeetingActionPresence(t *testing.T) {
	old := implicitMeetingSchema(t)
	for _, tc := range []struct {
		msg   proto.Message
		key   protoreflect.Name
		names []string
	}{
		{&EndMeetingReq{}, "endType", []string{"CancelType", "EndType"}},
		{&KickOffMeetingData{}, "reasonCode", []string{"DuplicatedLogin", "Offline", "Logout"}},
	} {
		mt := tc.msg.ProtoReflect().Type()
		md := mt.Descriptor()
		field := md.Fields().ByName(tc.key)
		if field.Number() != 3 || !field.HasPresence() {
			t.Fatalf("changed contract %s", tc.key)
		}
		for i, name := range tc.names {
			if got := field.Enum().Values().ByNumber(protoreflect.EnumNumber(i)); got == nil || string(got.Name()) != name {
				t.Fatalf("%s number %d changed", tc.key, i)
			}
		}
		legacy := old.Messages().ByName(md.Name())
		lf := legacy.Fields().ByNumber(3)
		for _, num := range []int{-1, 0, 1, 2, 99} {
			t.Run(fmt.Sprintf("%s/%d", tc.key, num), func(t *testing.T) {
				// -1 is the absent test case; 99 is an unrecognised wire value.
				value := protoreflect.ValueOfEnum(protoreflect.EnumNumber(num))
				current := mt.New()
				prior := dynamicpb.NewMessage(legacy)
				if num >= 0 {
					current.Set(field, value)
					prior.Set(lf, value)
				}
				check := func(m protoreflect.Message, f protoreflect.FieldDescriptor, present bool) {
					t.Helper()
					if m.Has(f) != present || (present && m.Get(f).Enum() != value.Enum()) {
						t.Fatalf("%s presence=%v value=%v want presence=%v value=%v", f.FullName(), m.Has(f), m.Get(f), present, num)
					}
				}
				for _, codec := range []struct {
					name      string
					marshal   func(proto.Message) ([]byte, error)
					unmarshal func([]byte, proto.Message) error
				}{{"binary", proto.Marshal, proto.Unmarshal}, {"protojson", protojson.Marshal, protojson.Unmarshal}} {
					t.Run(codec.name, func(t *testing.T) {
						transfer := func(from, to protoreflect.Message) {
							t.Helper()
							b, err := codec.marshal(from.Interface())
							if err != nil {
								t.Fatal(err)
							}
							if err = codec.unmarshal(b, to.Interface()); err != nil {
								t.Fatal(err)
							}
						}
						fresh := mt.New()
						transfer(current, fresh)
						check(fresh, field, num >= 0)
						transfer(prior, fresh)
						// Implicit writers omit zero. Never infer cancellation or duplicate login.
						check(fresh, field, num > 0)
						reader := dynamicpb.NewMessage(legacy)
						transfer(current, reader)
						check(reader, lf, num > 0)
						if num <= 0 && reader.Get(lf).Enum() != 0 {
							t.Fatal("legacy default changed")
						}
					})
				}
				b, err := json.Marshal(current.Interface())
				if err != nil {
					t.Fatal(err)
				}
				var fields map[string]json.RawMessage
				if err := json.Unmarshal(b, &fields); err != nil {
					t.Fatal(err)
				}
				if _, exists := fields[string(tc.key)]; exists != (num >= 0) {
					t.Fatalf("unexpected JSON presence: %s", b)
				}
				decoded := mt.New()
				if err = json.Unmarshal(b, decoded.Interface()); err != nil {
					t.Fatal(err)
				}
				check(decoded, field, num >= 0)
				if num == 0 {
					// Numeric JSON can explicitly carry zero even from an old HTTP client.
					for _, raw := range []string{"null", "0"} {
						input := []byte(fmt.Sprintf("{%q:%s}", tc.key, raw))
						for _, decode := range []func([]byte, proto.Message) error{protojson.Unmarshal, func(b []byte, m proto.Message) error { return json.Unmarshal(b, m) }} {
							fresh := mt.New()
							if err := decode(input, fresh.Interface()); err != nil {
								t.Fatal(err)
							}
							check(fresh, field, raw == "0")
						}
					}
				}
			})
		}
	}
}
