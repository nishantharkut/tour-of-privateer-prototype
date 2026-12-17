# Generate the project

`generate-plugin` downloads a template with Git and fills in your catalog. Run it in the folder that has `tour-sample.yaml`.

```sh tour:run timeout=120s requires=network
# tour:hide
export PATH="$HOME/.privateer/bin:$PATH"
# tour:show
pvtr generate-plugin --source-path tour-sample.yaml --service-name TourPlugin \
    --organization my-github-org --output-dir plugin/
ls plugin/data/catalogs
```

```text tour:expect
catalog_tour_sample_1_0_0.yaml
```

Open `plugin/evaluation_plans/evaluation_plans.go`. Both of your requirements are there, and each one runs a step called `NotImplemented`. Those are the two gaps to fill.

Don't run the generator again on a project you have edited. It can overwrite your work.

Next, [write a check](03-write-assessment.md).
