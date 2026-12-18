// lrm: 6.7.1
// expect: error
// kind: semantic
// error-line: 6
// The net port's type is the one the instance gives.
module sub #(parameter type T = logic) (input wire T [1:0] p);
endmodule
module top;
  sub #(.T(bit)) u (.p());
endmodule
