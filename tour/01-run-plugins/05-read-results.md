# Read one result

Every run leaves a YAML file with the reason behind each result. Start with one control, `OSPS-AC-01`, which is about multi-factor authentication.

```sh tour:run requires=network
ls results/my-repo
grep -B 5 -A 3 'entry-id: OSPS-AC-01$' results/my-repo/my-repo.yaml
```

```text tour:expect
my-repo.log
my-repo.yaml
entry-id: OSPS-AC-01
```

Open `results/my-repo/my-repo.yaml` and search for that ID. `result` is the verdict and `message` is the evidence for it. `assessment-logs` goes one level deeper and lists each step the plugin ran.

The folder is named after the target in your config, so if you renamed `my-repo`, look there.

The scan did not judge every requirement. [The next page](06-change-applicability.md) shows why.
