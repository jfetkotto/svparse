
module m(input logic[8:0] p);
endmodule

module top;
  logic [2:4][6:1] a;
  m marr [2] (a);
endmodule
