// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.0;
import "@openzeppelin/contracts/token/ERC20/ERC20.sol";

contract erc20 is ERC20 {
    constructor() ERC20("MyToken", "MTK") {
        _mint(msg.sender, 1000000 * 10 ** decimals());
    }

    function mint(uint256 amount) public {
        address to = msg.sender;
        _mint(to, amount);
    }

    function burn(uint256 amount) public {
        address from = msg.sender;
        _burn(from, amount);
    }
}