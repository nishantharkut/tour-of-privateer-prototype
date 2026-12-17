# Write a catalog

A plugin checks a target against a list of requirements, called a catalog. This one has two, and both are about a local config file, so you don't need a token. Save this as `tour-sample.yaml`.

```sh tour:run
cat > tour-sample.yaml <<'YAML'
metadata:
  id: tour-sample
  type: ControlCatalog
  gemara-version: 1.0.0
  version: 1.0.0
  author:
    id: tour-author
    name: Tour Author
    type: Human
  description: A two requirement catalog for learning to build a plugin.
title: Tour sample catalog
controls:
  - id: TOUR-01
    group: DOC
    title: |
      Say who owns the project
    objective: |
      Make sure a visitor can tell who to contact about the project.
    state: Active
    assessment-requirements:
      - id: TOUR-01.01
        applicability:
          - maturity-1
        state: Active
        text: |
          The configuration MUST name an owner for the project.
        recommendation: |
          Set the owner variable in the target's vars.
  - id: TOUR-02
    group: DOC
    title: |
      Name the repository
    objective: |
      Make sure the target points at one repository.
    state: Active
    assessment-requirements:
      - id: TOUR-02.01
        applicability:
          - maturity-1
        state: Active
        text: |
          The configuration MUST name one repository.
        recommendation: |
          Set the repo variable in the target's vars.
YAML
# tour:hide
grep -E 'type: ControlCatalog|id: TOUR-0[12]\.01' tour-sample.yaml
```

```text tour:expect
type: ControlCatalog
id: TOUR-01.01
id: TOUR-02.01
```

I left the `type` fields out the first time. `generate-plugin` didn't complain and exited `0`. The plugin built from it then refused to start, with exit code `3` and `invalid ArtifactType` or `invalid EntityType`.

Now [turn the catalog into a Go project](02-generate-scaffold.md).
