// lrm: 33.4.1.5 33.4.1
// expect: pass
// A liblist clause gives the libraries searched in order; it may be empty.
module top; sub u (); sub v (); endmodule
module sub #(parameter int P = 1) (); endmodule
config cfg;
  design top;
  default liblist lib1 work;
  instance top.u liblist work;
  instance top.v liblist;
endconfig
