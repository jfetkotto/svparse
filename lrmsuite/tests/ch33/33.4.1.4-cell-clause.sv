// lrm: 33.4.1.4 33.4.1
// expect: pass
// A cell clause binds every instance of a cell to a library or a cell.
module top; sub u (); sub v (); endmodule
module sub #(parameter int P = 1) (); endmodule
config cfg;
  design top;
  cell sub use work.sub;
  cell sub liblist work;
endconfig
