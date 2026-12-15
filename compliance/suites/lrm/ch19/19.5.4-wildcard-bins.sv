// lrm: 19.5.4
// expect: pass
module m (input logic [3:0] v);
  covergroup cg;
    coverpoint v {
      wildcard bins w1 = {4'b1???};
      wildcard bins w2 = {4'b0x1z};
      wildcard bins w3 = (4'b1??? => 4'b0???);
      wildcard illegal_bins w4 = {4'b11??};
      wildcard ignore_bins w5 = {4'b00??};
    }
  endgroup
endmodule
