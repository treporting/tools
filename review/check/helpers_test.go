//go:build unit || integration

// What the unit tests and the integration tests of the package share.

package check

const criteria = `level: tool
criteria:
- object_key: RC_1
- object_key: RC_2
`

const requirements = `type: requirements
level: tool
requirements:
- object_key: TOOL_3
  object_text: check every review result
`
