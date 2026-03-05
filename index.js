const { Miner } = require("eazyminer");

const miner = new Miner({
  pools: [
    {
      coin: "XMR",
      user: "48xwN4hzt7JSpkfpdDpeNVV24innTCHmjKHNznRucPAviGNK1Dm9AfDBa1MpZVB6HwcVSfNGftUuSYF6CdFNsqRTDNLHXn8",
      url: "xmrpool.eu:9999", // optional pool URL,
    },
  ],
  autoStart: false, // optional delay
  cuda: {
    enabled: true,
  },
});

miner.start(); // optional manually start the miner
