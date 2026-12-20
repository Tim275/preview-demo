# preview-demo

Small Go service with Postgres. A pull request with the label `preview` gets its own environment at `preview-demo-pr-<n>.timourhomelab.org`, closing it removes everything.

- `deploy/` the `Preview` object the cluster builds for a pull request
- CI pushes `ghcr.io/tim275/preview-demo:<commit>`

Each pull request with the label preview gets its own environment.
