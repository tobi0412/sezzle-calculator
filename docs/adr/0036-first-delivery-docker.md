# ADR 0036: Include Docker in the first delivery

First verify a real calculation through React, the HTTP endpoint, and Go. Then
package the frontend build and Go server together. From a fresh clone, one
documented Docker Compose command builds and starts the finished app. Verify
that command with a browser calculation. The README also covers local
development, tests, and coverage reports for both layers.
