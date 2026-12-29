# preview-demo

Small Go service with Postgres. A pull request with the label `preview` gets its own environment at `visits-pr-<n>.timourhomelab.org` (VPN only), closing it removes everything.

- `deploy/` the `Preview` object the cluster builds for a pull request
- CI pushes `ghcr.io/tim275/preview-demo:<commit>`
