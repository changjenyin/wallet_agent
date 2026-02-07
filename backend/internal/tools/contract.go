package tools

// Contract tools (deploy_contract, call_contract) will be implemented in Phase 5.
//
// These tools will:
// 1. deploy_contract: Deploy a compiled Solidity contract to Sepolia
//    - Takes compiled bytecode as input
//    - Signs and sends the deployment transaction
//    - Returns the deployed contract address
//
// 2. call_contract: Read data from a deployed contract
//    - Takes contract address and function signature as input
//    - Encodes the function call using the ABI
//    - Returns the decoded result
//
// For the MVP, we focus on wallet and transaction tools first.
// See docs/DESIGN.md Phase 5 for the implementation plan.
