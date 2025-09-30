package main

import (
    "fmt"
    "encoding/json"
    "github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type SmartContract struct {
    contractapi.Contract
}

type Asset struct {
    ID    string `json:"id"`
    Owner string `json:"owner"`
    Value string `json:"value"`
}

func (s *SmartContract) CreateAsset(ctx contractapi.TransactionContextInterface, id string, owner string, value string) error {
    asset := Asset{ID: id, Owner: owner, Value: value}
    assetJSON, err := json.Marshal(asset)
    if err != nil {
        return err
    }
    return ctx.GetStub().PutState(id, assetJSON)
}

func (s *SmartContract) TransferAsset(ctx contractapi.TransactionContextInterface, id string, newOwner string) error {
    assetJSON, err := ctx.GetStub().GetState(id)
    if err != nil {
        return err
    }
    if assetJSON == nil {
        return fmt.Errorf("asset %s does not exist", id)
    }

    var asset Asset
    _ = json.Unmarshal(assetJSON, &asset)
    asset.Owner = newOwner
    updatedAsset, _ := json.Marshal(asset)
    return ctx.GetStub().PutState(id, updatedAsset)
}

func (s *SmartContract) QueryAsset(ctx contractapi.TransactionContextInterface, id string) (*Asset, error) {
    assetJSON, err := ctx.GetStub().GetState(id)
    if err != nil {
        return nil, err
    }
    if assetJSON == nil {
        return nil, fmt.Errorf("asset %s does not exist", id)
    }

    var asset Asset
    _ = json.Unmarshal(assetJSON, &asset)
    return &asset, nil
}

func main() {
    chaincode, err := contractapi.NewChaincode(new(SmartContract))
    if err != nil {
        panic("Error creating chaincode: " + err.Error())
    }
    if err := chaincode.Start(); err != nil {
        panic("Error starting chaincode: " + err.Error())
    }
}
