# Agent Score API

ERC-8004 agent security scoring with x402 micropayments.

## Price
$0.005 USDC per score

## API

### POST /api/score
Get agent security score

**Request:**
```json
{"agent_id": "0x..."}
```

**Response:**
```json
{
  "data": {
    "agent_id": "0x...",
    "security_score": 45,
    "reputation_tier": "Silver",
    "has_security_stack": true,
    "registration_days": 30,
    "factors": ["Base reputation score", "Valid agent identifier (+10)"]
  }
}
```

## Tiers
- Bronze: 0-49
- Silver: 50-74  
- Gold: 75-89
- Platinum: 90-100
