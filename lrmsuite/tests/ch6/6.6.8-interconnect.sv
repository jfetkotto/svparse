// lrm: 6.6.8
// expect: pass
// A generic interconnect net carries no data type and joins ports.
module leaf (input logic a, output wire b);
  assign b = a;
endmodule
module m;
  logic x, y;
  interconnect w;
  interconnect [3:0] wv;
  leaf u (.a(x), .b(w));
endmodule
