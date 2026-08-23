<div align="center">

# Magic Cube Solver — Solver API

**Group 16** · IF3070 Foundations of Artificial Intelligence · STEI ITB

<p>
  <img src="https://img.shields.io/badge/course-IF3070-3b5bdb?style=flat-square" alt="IF3070" />
  <img src="https://img.shields.io/badge/institution-STEI%20ITB-1f2937?style=flat-square" alt="STEI ITB" />
  <img src="https://img.shields.io/badge/year-2024%2F2025--1-6b7280?style=flat-square" alt="2024/2025-1" />
  <img src="https://img.shields.io/badge/group-16-3b5bdb?style=flat-square" alt="Group 16" />
</p>

</div>

[![The web interface replaying a search served by this API](.github/assets/magic-cube.webp)](https://fetiai.github.io/magic-cube/)

<div align="center"><sub>The recording shows the web interface, which lives in
<a href="https://github.com/fetiai/magic-cube">fetiai/magic-cube</a>. The search it replays runs here.</sub></div>

Magic Cube Solver is a program that implements local search and metaheuristic algorithms
to solve the optimisation problem posed by a Magic Cube arrangement.

This repository contains implementations of several local search and metaheuristic
algorithms for the Magic Cube problem. The algorithms implemented cover the Hill Climbing
variants (Steepest Ascent, Sideways Move, Random Restart, and Stochastic), Simulated
Annealing, and the Genetic Algorithm. The program aims to find an optimal or near-optimal
solution with good time efficiency. It serves them over an HTTP API; the browser front end
is a separate repository.

**Algorithms**

`steepest_ascent` · `sideways_move` · `random_restart` · `stochastic` ·
`simulated_annealing` · `genetic`

**Built with**

<p>
  <img src=".github/assets/logos/go.svg" width="18" height="18" align="top" alt="" /> Go &nbsp;
  Fiber &nbsp;
  <img src=".github/assets/logos/docker.svg" width="18" height="18" align="top" alt="" /> Docker
</p>

**Links** — [Live API](https://magic-cube.faizath.com) ·
[Live demo](https://fetiai.github.io/magic-cube/) ·
[Front end](https://github.com/fetiai/magic-cube) ·
[Report (PDF, Indonesian)](doc/Tubes1_Kelompok16_18222023_18222056_18222059_18222063.pdf)

---

## Screenshots

<div align="center"><sub>All four are the web interface in
<a href="https://github.com/fetiai/magic-cube">fetiai/magic-cube</a> driving this API.</sub></div>

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <img src=".github/assets/screenshots/1.png" alt="The algorithm list served by GET /api/v1/algorithms" />
      <br /><sub><b>1.</b> The algorithm list comes from <code>GET /api/v1/algorithms</code>.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <img src=".github/assets/screenshots/2.png" alt="Choosing between the two objective functions" />
      <br /><sub><b>2.</b> Either objective function can be requested per solve.</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center" valign="top">
      <img src=".github/assets/screenshots/3.png" alt="Entering a seed to make a run reproducible" />
      <br /><sub><b>3.</b> A <code>seed</code> makes a run exactly reproducible.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <img src=".github/assets/screenshots/4.png" alt="A finished job replayed from its swap and objective logs" />
      <br /><sub><b>4.</b> The result's swap and objective logs replayed as an animation.</sub>
    </td>
  </tr>
</table>

## Setting Up and Running the Program

This repository contains an **HTTP API built with Go + Fiber**. The Three.js
3D interface lives in a separate repository, `magic-cube`, which calls this API.

Make sure you have installed:

- **Go** (version 1.25 or newer): https://golang.org/doc/install
- **Git**: https://git-scm.com/downloads

1. **Clone this repository:**

   ```bash
   git clone https://github.com/fetiai/magic-cube-core.git
   cd magic-cube-core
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

## Using the API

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

## Available Algorithms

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

## Configuration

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

## Running with Docker

```bash
docker build -t magic-cube .
docker run -p 3000:3000 magic-cube
```

## Team and Division of Work

<table>
  <tr>
    <td width="220" align="center" valign="top">
      <a href="https://github.com/thalitazhrr">
        <img src="https://github.com/thalitazhrr.png?size=140" width="120" height="120" alt="Thalita Zahra Sutejo" style="border-radius:50%" />
      </a>
      <br /><br />
      <b>Thalita Zahra Sutejo</b><br />
      18222023
      <br /><br />
      <a href="https://github.com/thalitazhrr">
        <img src=".github/assets/github.svg" width="14" height="14" alt="" />
        thalitazhrr
      </a>
      <br />
      <a href="https://www.linkedin.com/in/thalitazahras/">
        <img src=".github/assets/linkedin.svg" width="14" height="14" alt="" />
        thalitazahras
      </a>
    </td>
    <td valign="top">
      <ul>
        <li>Report: Problem Description section</li>
        <li>Report: Objective Function Selection section</li>
        <li>Report: Implementation of 3 Local Search Algorithms (Hill-Climbing with Sideways Move, Random Restart Hill-Climbing, Stochastic Hill-Climbing)</li>
        <li>Report: Experimental Results and Analysis (Comparison of How Closely the Algorithms Approach the Global Optimum, and Comparison of the Algorithms' Search Results)</li>
        <li>Report: Sections 3.1 Conclusion and 3.2 Suggestions</li>
        <li>README</li>
        <li>Final revision of the report</li>
      </ul>
    </td>
  </tr>
  <tr>
    <td width="220" align="center" valign="top">
      <a href="https://github.com/IrfanMusthofa">
        <img src="https://github.com/IrfanMusthofa.png?size=140" width="120" height="120" alt="Irfan Musthofa" style="border-radius:50%" />
      </a>
      <br /><br />
      <b>Irfan Musthofa</b><br />
      18222056
      <br /><br />
      <a href="https://github.com/IrfanMusthofa">
        <img src=".github/assets/github.svg" width="14" height="14" alt="" />
        IrfanMusthofa
      </a>
      <br />
      <a href="https://www.linkedin.com/in/irfanmusthofa/">
        <img src=".github/assets/linkedin.svg" width="14" height="14" alt="" />
        irfanmusthofa
      </a>
    </td>
    <td valign="top">
      <ul>
        <li>Source code for the Genetic Algorithm</li>
        <li>Finalizing the source code for Steepest Ascent Hill-Climbing</li>
        <li>Finalizing the source code for Hill-Climbing with Sideways Move</li>
        <li>Finalizing the source code for Random Restart Hill-Climbing</li>
        <li>Finalizing the source code for Stochastic Hill-Climbing</li>
        <li>Finalizing the source code for Simulated Annealing</li>
        <li>Front-end development</li>
        <li>All testing and debugging</li>
        <li>Final revision of the report</li>
      </ul>
    </td>
  </tr>
  <tr>
    <td width="220" align="center" valign="top">
      <a href="https://github.com/EleanorCordelia">
        <img src="https://github.com/EleanorCordelia.png?size=140" width="120" height="120" alt="Eleanor Cordelia" style="border-radius:50%" />
      </a>
      <br /><br />
      <b>Eleanor Cordelia</b><br />
      18222059
      <br /><br />
      <a href="https://github.com/EleanorCordelia">
        <img src=".github/assets/github.svg" width="14" height="14" alt="" />
        EleanorCordelia
      </a>
      <br />
      <a href="https://www.linkedin.com/in/eleanorcordelia/">
        <img src=".github/assets/linkedin.svg" width="14" height="14" alt="" />
        eleanorcordelia
      </a>
    </td>
    <td valign="top">
      <ul>
        <li>Report: Problem Description section</li>
        <li>Report: Objective Function Selection section</li>
        <li>Report: Implementation of 3 Local Search Algorithms (Steepest Ascent Hill-Climbing, Simulated Annealing, Genetic Algorithm)</li>
        <li>Report: Experimental Results and Analysis (Comparison of Search Duration, Comparison of Algorithm Consistency, Parameter Variation in the Genetic Algorithm)</li>
        <li>Report: Section 3.2 Suggestions</li>
        <li>README</li>
        <li>Final revision of the report</li>
      </ul>
    </td>
  </tr>
  <tr>
    <td width="220" align="center" valign="top">
      <a href="https://github.com/faizath">
        <img src="https://github.com/faizath.png?size=140" width="120" height="120" alt="Muhammad Faiz Atharrahman" style="border-radius:50%" />
      </a>
      <br /><br />
      <b>Muhammad Faiz Atharrahman</b><br />
      18222063
      <br /><br />
      <a href="https://github.com/faizath">
        <img src=".github/assets/github.svg" width="14" height="14" alt="" />
        faizath
      </a>
      <br />
      <a href="https://www.linkedin.com/in/faizath/">
        <img src=".github/assets/linkedin.svg" width="14" height="14" alt="" />
        faizath
      </a>
    </td>
    <td valign="top">
      <ul>
        <li>Source code for Steepest Ascent Hill-Climbing</li>
        <li>Source code for Hill-Climbing with Sideways Move</li>
        <li>Source code for Random Restart Hill-Climbing</li>
        <li>Source code for Stochastic Hill-Climbing</li>
        <li>Source code for Simulated Annealing</li>
        <li>3D visualization</li>
        <li>Chart plotting and the objective value plots in the report</li>
      </ul>
    </td>
  </tr>
</table>

---

<div align="center">

IF3070 Foundations of Artificial Intelligence · STEI ITB · 2024/2025-1

More at **[fetiai.github.io](https://fetiai.github.io/)**

</div>
