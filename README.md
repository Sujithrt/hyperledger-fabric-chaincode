# Hyperledger Fabric Chaincode Project

## Overview
This project implements a simple asset lifecycle on a Hyperledger Fabric network using Go chaincode.

## Tech Stack
- Go
- Hyperledger Fabric
- Docker

## Setup
1. Start the Fabric network using docker-compose:
   ```bash
   docker-compose -f network/docker-compose.yaml up -d
   ```
2. Package, install, approve, and commit the chaincode using the commands in `network/ChaincodeCommands.txt`.

## Usage
- Create an asset:
  ```bash
  peer chaincode invoke -o localhost:7050 --channelID mychannel -n asset -c '{"Args":["CreateAsset","asset1","Alice","100"]}'
  ```

- Query an asset:
  ```bash
  peer chaincode query --channelID mychannel -n asset -c '{"Args":["QueryAsset","asset1"]}'
  ```
