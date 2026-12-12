// lrm: 6.10 23.3.2
// expect: pass
// An undeclared name in a port connection is an implicit 1-bit net.
module leaf (input logic a, output logic b);
  assign b = a;
endmodule
module m;
  logic x;
  leaf u (.a(x), .b(implicit_net));
endmodule
