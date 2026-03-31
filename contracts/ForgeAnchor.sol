// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

/// @title ForgeAnchor
/// @notice 将验收证据哈希锚定到链上，不可篡改，任何人可审计。
/// @dev 只用 event 不用 storage，gas 最低。部署后弃权，Forge 自己也改不了。
contract ForgeAnchor {

    event Anchored(bytes32 indexed hash, uint256 timestamp);

    function anchor(bytes32 hash) external {
        emit Anchored(hash, block.timestamp);
    }
}
