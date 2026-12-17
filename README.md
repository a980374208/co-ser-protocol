# protocol

```shell
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

More to read [regenerate-grpc-code](https://grpc.io/docs/languages/go/quickstart/#regenerate-grpc-code).

- Run `mage` to gen rpc_caller.

## [Generate Protocol Buffers with Mage](./mage-README.md)

## OpenMeeting protocol evolution

- Add fields with fresh numbers. Never change the type or meaning of an existing field number.
- When deleting a field, mark its number and name as `reserved`. Never renumber enum values.
- Negotiate new optional capabilities before using them. Reject unsupported required capabilities before taking action.
- For action enums, check presence and allow only supported values before dispatch. The generated getter alone cannot distinguish omission from zero.

`EndMeetingReq.endType` and `KickOffMeetingData.reasonCode` use explicit presence at field 3. Zero still means cancellation or duplicate login. Older proto3 writers omit zero, so an old binary request cannot prove intent. Reject missing or unknown actions. JSON writers must send the number explicitly, including zero.

Upgrade meeting RPC validators before API writers. Deploy readers that check presence before relying on explicit zero. Rebuild Go consumers with the matching module revision and use `.Enum()` when assigning an action. Older readers still interpret missing fields as zero.
