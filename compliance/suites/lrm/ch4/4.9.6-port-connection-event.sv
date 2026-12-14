// lrm: 4.9.6
// expect: pass
// A port connection acts as a continuous assignment from the connected
// expression to the port, or from the port to the connected net.
module sub (input logic p, output logic q); assign q = p; endmodule
module m;
  logic a;
  wire w;
  sub u (.p(a), .q(w));
endmodule
