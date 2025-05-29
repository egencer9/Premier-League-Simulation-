# League Simulator API Documentation

This API simulates a football league with four teams (Manchester United, Liverpool, Chelsea, Arsenal). It provides endpoints for managing matches, viewing standings, and calculating end-of-season probabilities using Monte Carlo simulation.

## Base URL
```
http://localhost:8080
```

## Endpoints

### Teams

#### GET /teams
Retrieves all teams in the league with their strength factors.

**Response Example:**
```json
[
  {
    "id": 1,
    "name": "Manchester United",
    "strength": 85
  },
  {
    "id": 2,
    "name": "Liverpool",
    "strength": 84
  }
]
```

### Matches

#### GET /matches/week/:week
Retrieves all matches for a specific week.

**Parameters:**
- `week` (path parameter): Week number (1-6)

**Response Example:**
```json
[
  {
    "id": 1,
    "week": 1,
    "home_team_id": 1,
    "away_team_id": 2,
    "home_goals": 2,
    "away_goals": 1,
    "played": true
  }
]
```

#### POST /play/week/:week
Simulates all matches for a specific week.

**Parameters:**
- `week` (path parameter): Week number (1-6)

**Response Example:**
```json
{
  "message": "Week played successfully"
}
```

#### POST /play/all
Simulates all remaining matches in the league (weeks 1-6).

**Response Example:**
```json
{
  "message": "All matches played successfully"
}
```

#### PUT /matches/:id
Edits the result of a specific match.

**Parameters:**
- `id` (path parameter): Match ID
- Request body:
```json
{
  "home_goals": 2,
  "away_goals": 1
}
```

**Response Example:**
```json
{
  "message": "Match result updated successfully"
}
```

### Standings

#### GET /standings/week/:week
Retrieves the league standings for a specific week.

**Parameters:**
- `week` (path parameter): Week number (1-6)

**Response Example:**
```json
[
  {
    "team_id": 1,
    "week": 4,
    "played": 3,
    "wins": 2,
    "draws": 1,
    "losses": 0,
    "goals_for": 7,
    "goals_against": 3,
    "points": 7,
    "goal_difference": 4
  }
]
```

### Estimations (Monte Carlo Simulation)

#### POST /calculate-estimations
Runs Monte Carlo simulation (1000 iterations) to estimate final league positions.
This endpoint should be called after at least 4 weeks of matches have been played.

**Response Example:**
```json
{
  "message": "Estimations calculated successfully"
}
```

#### GET /estimations
Retrieves the probability estimates for each team's final position.

**Response Example:**
```json
[
  {
    "team_id": 1,
    "position": 1,
    "probability": 45.2
  },
  {
    "team_id": 1,
    "position": 2,
    "probability": 30.5
  }
]
```

## Usage Examples

### Simulating a Complete Season

1. Start with week 1:
```bash
curl -X POST "http://localhost:8080/play/week/1"
```

2. Check standings after week 1:
```bash
curl "http://localhost:8080/standings/week/1"
```

3. Continue with subsequent weeks:
```bash
curl -X POST "http://localhost:8080/play/week/2"
curl -X POST "http://localhost:8080/play/week/3"
curl -X POST "http://localhost:8080/play/week/4"
```

4. After week 4, calculate position probabilities:
```bash
curl -X POST "http://localhost:8080/calculate-estimations"
```

5. View the probabilities:
```bash
curl "http://localhost:8080/estimations"
```

### Editing Match Results

If you need to modify a specific match result:
```bash
curl -X PUT "http://localhost:8080/matches/1" \
     -H "Content-Type: application/json" \
     -d '{"home_goals": 3, "away_goals": 2}'
```

## Technical Details

- The league consists of 4 teams
- Each team plays against every other team twice (home and away)
- Total of 6 weeks of matches
- Points system:
  - Win: 3 points
  - Draw: 1 point
  - Loss: 0 points
- Standings are ordered by:
  1. Points
  2. Goal difference
  3. Goals scored

## Monte Carlo Simulation

The estimation feature uses Monte Carlo simulation with 1000 iterations to calculate probabilities for each team's final position. The simulation:

1. Takes current standings as the starting point
2. Simulates all remaining matches
3. Considers team strengths in match simulations
4. Calculates final positions for each iteration
5. Converts the results into probabilities

The simulation requires at least 4 weeks of played matches to provide meaningful predictions. 