// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

/// @title SimpleStorage
/// @notice A minimal smart contract for learning purposes.
/// @dev Stores a single uint256 value and emits an event when changed.
contract SimpleStorage {
    uint256 private value;

    /// @notice Emitted when the stored value is updated.
    /// @param newValue The new value that was stored.
    event ValueChanged(uint256 newValue);

    /// @notice Store a new value.
    /// @param _value The value to store.
    function store(uint256 _value) public {
        value = _value;
        emit ValueChanged(_value);
    }

    /// @notice Retrieve the stored value.
    /// @return The currently stored value.
    function retrieve() public view returns (uint256) {
        return value;
    }
}
