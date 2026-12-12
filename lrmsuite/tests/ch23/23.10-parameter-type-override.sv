// lrm: 23.10.2
// expect: pass
module sub #(parameter type T = int, parameter T V = 1) (); endmodule
module top;
  sub #(.T(logic [3:0]), .V(4'hF)) u ();
endmodule
