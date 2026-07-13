package main

import _ "embed"

// reward.png (赞赏码) is embedded into the binary and served at /reward.png,
// shown in a dismissible modal on page load.
//
//go:embed reward.png
var rewardPNG []byte
