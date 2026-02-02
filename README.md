# Real-Time Quiz Backend

## How to Run

1.  **Prerequisites**: Golang installed.
2.  **Run Server**:
    ```bash
    go run cmd/app/main.go
    ```
    Server runs on `:8080`.

## API Usage

### 1. Create a Quiz
**POST** `http://localhost:8080/quiz`
**Body** (Optional):
```json
{
    "join_duration": 30,
    "question_duration": 15
}
```

### 2. Join Quiz (Step 1: HTTP)
**POST** `http://localhost:8080/quiz/{quiz_id}/join`
**Body**:
```json
{
    "user_name": "MyName"
}
```
**Response**:
```json
{
    "user_id": "uuid",
    "user_name": "MyName"
}
```

### 3. Connect WebSocket (Step 2)
**Connect to**: `ws://localhost:8080/ws?quizID={quiz_id}&userID={user_id}`

### 4. Submit Answer
**Send JSON via WebSocket**:
```json
{
    "type": "answer",
    "payload": {
        "answer": "B"
    }
}
```
*Note*: `answer` should be the Option Key (e.g., "A", "B", "C", "D").

### 4. Events Received
- `join`: When a user joins.
- `score_update`: When a user submits an answer.
- `leaderboard_update`: Real-time leaderboard updates.
