// lrm: 33.4.3 33.4
// expect: pass
// A use clause may set parameters, by name, and a localparam of the
// configuration may give their values.
module top; sub u (); sub v (); endmodule
module sub #(parameter int P = 1) (); endmodule
config cfg;
  localparam int W = 4;
  design top;
  instance top.u use #(.P(W));
  instance top.v use #(.P());
endconfig
