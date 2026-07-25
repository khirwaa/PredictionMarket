# Postgres RDS SQL

-- 1. Users Table (Maps Web2 Social Logins to Web3 Wallets)
CREATE TABLE users (
user_id UUID PRIMARY KEY DEFAULT,
wallet_address VARCHAR(42) UNIQUE NOT NULL, -- EVM public key
email VARCHAR(255) UNIQUE,
created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 2. Markets Table (Tracks the event conditions and oracle parameters)
CREATE TABLE markets (
market_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
condition_id VARCHAR(66) UNIQUE NOT NULL, -- Cryptographic hash from Gnosis contract
title TEXT NOT NULL,
description TEXT,
oracle_address VARCHAR(42) NOT NULL,
ends_at TIMESTAMP WITH TIME ZONE NOT NULL,
status VARCHAR(20) DEFAULT 'ACTIVE' -- ACTIVE, DISPUTED, RESOLVED
);

-- 3. Historical Trades Table (For UI account history charts)
CREATE TABLE trades (
trade_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
market_id UUID REFERENCES markets(market_id),
buyer_id UUID REFERENCES users(user_id),
seller_id UUID REFERENCES users(user_id),
outcome_type VARCHAR(5) NOT NULL, -- 'YES' or 'NO'
shares_amount NUMERIC(36, 18) NOT NULL, -- High precision for ERC-1155 tokens
price_per_share NUMERIC(4, 2) NOT NULL, -- e.g., 0.60
tx_hash VARCHAR(66), -- On-chain settlement transaction hash
created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_trades_market ON trades(market_id);

# Test Redis Elastic Cache

Connect to Your Private Redis ClusterGo to your terminal window where you ran your Terraform script and look at the redis_endpoint output value.

It will look something like this:://amazonaws.comIn your CloudShell VPC terminal, execute the connection command on default port 6379

redis-cli -h ://amazonaws.com -p 6379

Your command prompt will change to show the endpoint address, meaning you are successfully inside the Redis engine
matching-engine-book...:6379

Insert and Query Sample Sorted Set (ZSET) Entries
Now you can test the exact mathematical sorting logic required for your prediction market order book by passing mock JSON data strings directly to the engine.

1. Add Multiple Buy Bids (Sign-Flipped Scores)Let's simulate three different users placing bids to buy "YES" shares at different prices: $0.55, $0.65, and $0.60.
   Remember to pass them as negative scores so the highest price sorts to the top.
   Paste these commands one by one into the prompt

ZADD market:101:bids -0.55 "{\"user_id\":\"usr_low\",\"shares\":10}"
ZADD market:101:bids -0.65 "{\"user_id\":\"usr_high\",\"shares\":50}"
ZADD market:101:bids -0.60 "{\"user_id\":\"usr_mid\",\"shares\":20}"

Use code with caution.(Redis will respond with (integer) 1 for each successful entry). 2. Query the Book to Verify the Sorting OrderTo confirm that Redis automatically sorted your data structure so that the highest buying price ($0.65) is at the very top, read the Sorted Set from index 0 to 2
ZRANGE market:101:bids 0 2 WITHSCORES

Host for Redis Cache
matching-engine-book.ohlvey.0001.use1.cache.amazonaws.com

# Microservice

Step 1: Initialize the Project DependenciesCreate a new directory for your microservice on your machine and initialize the project

go mod init matching-engine-service

# Download the official Redis v9 client and native HTTP router packages

Run and Test LocallyTo test the microservice locally on your machine before compiling it into a Docker container and deploying it to AWS ECS Fargate, set up a mock execution payload:Launch a local instance of Redis using docker on your system:

docker run -d -p 6379:6379 redis

Run your Go application service loop:
go run main.go

Open a separate terminal or use an application like Postman or curl to fire a sample bid transaction straight into your API endpoint:

curl -X POST http://localhost:8080/api/v1/bids \
 -H "Content-Type: application/json" \
 -d '{
"market_id": "101",
"user_id": "usr_wallet_0x71C",
"price": 0.65,
"shares": 150,
"signature": "0x89abcdef123456789..."
}'

# Serverless Engine

# 1. Create the secure container repository registry in your AWS account

aws ecr create-repository --repository-name prediction-matching-engine --region us-east-1

# 2. Log your local Docker engine into your private AWS ECR registry

# Replace 308436492087 with your exact AWS Account ID

$pass = aws ecr get-login-password --region us-east-1
docker login --username AWS --password $pass <AWS account #>.dkr.ecr.<region>.amazonaws.com

# 3. Build your Go container locally

docker build -t prediction-matching-engine .

# 4. Tag your image to match your official AWS registry destination address

docker tag prediction-matching-engine:latest 308436492087.dkr.ecr.us-east-1.amazonaws.com/prediction-matching-engine:latest

# 5. Push the image up to the cloud repository

docker push 308436492087.dkr.ecr.us-east-1.amazonaws.com/prediction-matching-engine:latest
