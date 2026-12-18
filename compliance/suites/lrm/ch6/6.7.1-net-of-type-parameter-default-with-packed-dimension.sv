// lrm: 6.7.1
// expect: error
// kind: semantic
// error-line: 7
// The default "T [1:0]" is a type with a packed dimension; with T = bit it is not a valid net type.
module sub #(parameter type T = logic, parameter type U = T [1:0]);
  wire U a;
endmodule
module top;
  sub #(.T(bit)) u ();
endmodule
