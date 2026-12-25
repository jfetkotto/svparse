// lrm: 26.3 6.20.1
// expect: pass
// The W of the class is not yet visible in its own value, which names the W
// of the module.
module m;
  localparam int W = 3;
  class C;
    localparam int W = W + 1;
  endclass
  logic [W - 1 : 0] x;
  if ($bits(x) != 3) $error("W is 3 in the module");
endmodule
