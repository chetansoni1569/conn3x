# Ansible conversion coverage

## Role calls

`import_role` accepts `public: true`, which matches Ansible's default.
`public: false` remains for review because it changes how role variables are
exposed. `include_role` still leaves `public` for review.

`include_role` accepts `apply` only as a mapping with exactly one key,
`become`. Its value uses the same plain true/false forms as task-level
`become`; Jinja expressions and other values remain for review. If both
task-level `become` and `apply.become` are set, they must agree. Other `apply`
keys, including `tags` and `environment`, remain for review and the reason
names the unsupported key. Non-mapping or empty `apply` values also remain for
review.
