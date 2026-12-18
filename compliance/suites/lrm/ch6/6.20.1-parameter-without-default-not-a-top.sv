// lrm: 6.20.1 23.3
// expect: pass
// A design element with a parameter that has no default is not instantiated
// implicitly as a top: every instantiation shall override the parameter.
module lib #(parameter int W, parameter type T) (input T d);
  logic [W-1:0] x;
endmodule
interface bus #(parameter int W);
  logic [W-1:0] data;
endinterface
module top;
  lib #(.W(4), .T(int)) u (.d(0));
  bus #(8) b ();
endmodule
