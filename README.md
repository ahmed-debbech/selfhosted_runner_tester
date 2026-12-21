# hello-example

A tiny Go web server, a Dockerfile and a GitHub Actions workflow, used to test
the [runners_on_demand](https://github.com/ahmed-debbech/runners_on_demand) setup in the parent folder.

on every push to `master`, the workflow runs on a self-hosted runner and:

1. runs `go vet` and `go test`, and builds the Docker image `hello:<commit sha>`
2. replaces the running `hello` container with the new one, on port **8081**
3. checks that `http://localhost:8081/` answers
4. removes older `hello` images

The container runs on the slave machine that ran the job. The master picks that
machine from `ci-master.json`, so it's always the same one for this repo.

## Prerequisites on the slave machine

- Docker, with the slave's user (`ci`) in the `docker` group
- Port 8081 free

Nothing else: Go comes from the `golang` image during `docker build`, and the
final check uses the `curlimages/curl` image.

The job has no `container:` on purpose: it builds and deploys with the host's
Docker, which a `container:` job can't reach without extra setup. Jobs that
don't need Docker should use `container:` with `options: --user 1001` (see the
parent README).

## Try it!

1. Create an empty repo on GitHub, for example `my-org/hello-example`, then push this folder:
   ```bash
   git add -A && git commit -m "hello example"
   git remote add origin git@github.com:my-org/hello-example.git
   git push -u origin master
   ```
2. On the GitHub repo, add the webhook (Worker URL, `application/json`, your
   secret, push events), as described in the parent README.
3. Make sure the slave's GitHub token can access this repo, and add the repo to
   `slaves` in `ci-master.json` (or rely on the `"*"` fallback).
4. Push a change and open `http://<slave-ip>:8081/`:
   ```
   hello from abc1234
   ```

## Run locally

```bash
docker build --build-arg VERSION=local -t hello .
docker run --rm -p 8081:8080 hello
curl localhost:8081    # hello from local
```
