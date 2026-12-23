//go:build unit || integration

// What the unit tests and the integration tests of the package share.

package export

const documentsYAML = `schema: schemas/documents.schema.json
type: documents
documents:
- name: README.md
  type: document
  object_version: '9.1.1'
  object_hash: 'f2685eb'
  status: approved
  verification_method: [review]
- name: requirements/tool-requirements.md
  type: explanation
  level: tool
  object_version: '16.1.1'
  object_hash: '1234567'
  status: review
  verification_method: [review]
`
