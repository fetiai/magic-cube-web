# Magic Cube Solver

## _by Group 16_

_Magic Cube Solver is a program that implements local search and metaheuristic algorithms to solve the optimisation problem posed by a Magic Cube arrangement._
_This repository contains implementations of several local search and metaheuristic algorithms for the Magic Cube problem. The algorithms implemented cover the Hill Climbing variants (Steepest Ascent, Sideways Move, Random Restart, and Stochastic), Simulated Annealing, and the Genetic Algorithm. The program aims to find an optimal or near-optimal solution with good time efficiency._

## Team Members

1. Thalita Zahra Sutejo - **18222023**
2. Irfan Musthofa - **18222056**
3. Eleanor Cordelia - **18222059**
4. Muhammad Faiz Atharrahman - **18222063**

## Table of Contents

- **Setting Up and Running the Program**
- **Division of Work**

### Setting Up and Running the Program

This repository contains an **HTTP API built with Go + Fiber**. The Three.js
3D interface lives in a separate repository, `magic-cube`, which calls this API.

Make sure you have installed:

- **Go** (version 1.25 or newer): https://golang.org/doc/install
- **Git**: https://git-scm.com/downloads

1. **Clone this repository:**

   ```bash
   git clone https://github.com/fetiai/magic-cube.git
   cd magic-cube
   ```

2. **Run the server:**

   ```bash
   go run ./cmd/server
   ```

   The server runs at `http://127.0.0.1:3000`.

3. **Run the tests:**

   ```bash
   go test ./...
   go vet ./...
   ```

### Using the API

Searches run as background *jobs* rather than as a single request held open
until it finishes. Steepest ascent evaluates up to 7750 neighbours per step,
and simulated annealing with a `cooling_rate` close to 1 runs tens of
thousands of iterations, so holding an HTTP connection open for that long is
not practical.

1. **Submit a job** — returns a `job_id` immediately:

   ```bash
   curl -X POST http://127.0.0.1:3000/api/v1/solve \
     -H 'Content-Type: application/json' \
     -d '{
           "algorithm": "simulated_annealing",
           "objective_function": "violated_magic_sum_count",
           "seed": 42,
           "parameters": { "initial_temperature": 10000, "cooling_rate": 0.9999 }
         }'
   ```

2. **Poll its status:**

   ```bash
   curl http://127.0.0.1:3000/api/v1/jobs/<job_id>
   ```

3. **Fetch the result** once the status becomes `succeeded`:

   ```bash
   curl 'http://127.0.0.1:3000/api/v1/jobs/<job_id>/result?max_points=0'
   ```

4. **Cancel** a job that is still running:

   ```bash
   curl -X DELETE http://127.0.0.1:3000/api/v1/jobs/<job_id>
   ```

The list of algorithms, along with their parameters and default values, can be
read straight from the server:

```bash
curl http://127.0.0.1:3000/api/v1/algorithms
```

### Available Algorithms

| Name on the API | Parameters | Defaults |
|---|---|---|
| `steepest_ascent` | — | — |
| `sideways_move` | `max_sideways` | 10 |
| `random_restart` | `max_restart` | 10 |
| `stochastic` | `max_iteration` | 10000 |
| `simulated_annealing` | `initial_temperature`, `cooling_rate` | 10000, 0.9999 |
| `genetic` | `population`, `iteration` | 25, 10 |

Supplying a `seed` makes a search exactly repeatable. If `seed` is omitted, the
server picks one and reports it in the result, so the search remains
reproducible either way.

`genetic` differs from the other five algorithms: it generates its own
population, so it does not accept an `initial_state`, and because it is a
population method it produces no sequence of swaps to animate (`swap_logs` is
`null`).

### Configuration

Every setting is read from an environment variable. An invalid value stops the
server at startup rather than being silently replaced with the default.

| Variable | Default | Description |
|---|---|---|
| `MAGIC_CUBE_PORT` | `3000` | Server port |
| `MAGIC_CUBE_WORKERS` | number of cores − 1 | Searches running concurrently |
| `MAGIC_CUBE_QUEUE_SIZE` | `64` | Queue limit |
| `MAGIC_CUBE_JOB_TIMEOUT` | `10m` | Time limit for a single search |
| `MAGIC_CUBE_JOB_TTL` | `1h` | How long a result is kept |
| `MAGIC_CUBE_MAX_JOBS` | `1000` | Limit on stored jobs |
| `MAGIC_CUBE_CORS_ORIGINS` | `https://fetiai.github.io, http://127.0.0.1:8000, http://localhost:8000` | Allowed origins |
| `MAGIC_CUBE_RATE_LIMIT` | `60` | Submissions per minute per IP |
| `MAGIC_CUBE_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `MAGIC_CUBE_LOG_FORMAT` | `json` | `json` or `text` |

Operational endpoints: `/livez`, `/readyz`, `/startupz`, and `/metrics`.

### Running with Docker

```bash
docker build -t magic-cube .
docker run -p 3000:3000 magic-cube
```

## Division of Work

1. Thalita Zahra Sutejo - **18222023**

- Wrote the Problem Description section of the report
- Wrote the Objective Function Selection section of the report
- Wrote the report section explaining the implementation of 3 Local Search algorithms (Hill-Climbing with Sideways Move, Random Restart Hill-Climbing, Stochastic Hill-Climbing)
- Wrote the Experimental Results and Analysis section of the report (the analysis comparing how closely the algorithms approach the global optimum, and the analysis comparing their search results)
- Wrote section 3.1 Conclusion and section 3.2 Recommendations
- Wrote the README
- Finalised the project report

2. Irfan Musthofa - **18222056**

- Wrote the Genetic Algorithm source code
- Finalised the Steepest Ascent Hill-Climbing source code
- Finalised the Hill-Climbing with Sideways Move source code
- Finalised the Random Restart Hill-Climbing source code
- Finalised the Stochastic Hill-Climbing source code
- Finalised the Simulated Annealing source code
- Built the front end
- Carried out all testing and debugging
- Finalised the project report

3. Eleanor Cordelia - **18222059**

- Wrote the Problem Description section of the report
- Wrote the Objective Function Selection section of the report
- Wrote the report section explaining the implementation of 3 Local Search algorithms (Steepest Ascent Hill-Climbing, Simulated Annealing, Genetic Algorithm)
- Wrote the Experimental Results and Analysis section of the report (the analysis comparing search duration across algorithms, the analysis comparing algorithm consistency, and the analysis of parameter variation in the Genetic Algorithm)
- Wrote section 3.2 Recommendations
- Wrote the README
- Finalised the project report

4. Muhammad Faiz Atharrahman - **18222063**

- Wrote the Steepest Ascent Hill-Climbing source code
- Wrote the Hill-Climbing with Sideways Move source code
- Wrote the Random Restart Hill-Climbing source code
- Wrote the Stochastic Hill-Climbing source code
- Wrote the Simulated Annealing source code
- Built the 3D visualisation
- Produced the graph plots and filled in the Objective Value plots in the report
