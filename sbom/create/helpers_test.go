//go:build unit || integration

// What the unit tests and the integration tests of the package share.

package create

const lock = `{
  "name": "viewer-trace",
  "lockfileVersion": 3,
  "packages": {
    "": {"name": "viewer-trace", "version": "0.1.0", "license": "Apache-2.0"},
    "node_modules/react": {"version": "18.3.1", "license": "MIT"},
    "node_modules/@babel/runtime": {"version": "7.29.10", "license": "MIT"},
    "node_modules/a/node_modules/b": {"version": "2.0.0", "license": "ISC"},
    "node_modules/eslint": {"version": "9.0.0", "license": "MIT", "dev": true},
    "node_modules/old": {"version": "1.0.0", "license": {"type": "MIT"}},
    "node_modules/words": {"version": "1.0.0", "license": "SEE LICENSE IN LICENSE.txt"}
  }
}`

const documentsYAML = `# Every Markdown file.
schema: schemas/documents.schema.json
type: documents
documents:
- name: README.md
  type: document
  object_version: '3.1.1'
  object_hash: 'f2685eb'
  status: approved
  verification_method: [review]
`

const (
	mitText    = "Permission is hereby granted, free of charge, to any person obtaining a copy"
	apacheText = "Apache License\n                           Version 2.0, January 2004"
	bsd3Text   = "Redistribution and use in source and binary forms, with or without\nmodification, are permitted ...\n   * Neither the name of Google Inc. nor the names of its contributors"
	bsd2Text   = "Redistribution and use in source and binary forms, with or without modification, are permitted"
)
